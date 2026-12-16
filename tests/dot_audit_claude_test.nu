use std/assert
use std/testing *
use dot_audit.nu [audit-checkout run-audit]

const DOTFILES = path self | path dirname | path dirname

@before-each
def setup [] {
    let home = mktemp -d -t claude-audit.XXXXXX
    {home: $home, script: (audit-checkout $home claude)}
}

@after-each
def teardown [] {
    rm -rf $in.home
}

def _compare_setup [ctx: record, repo: string, live: string, config: string = '{}', claude?: string] {
    $"($config)\n" | save -f $"($ctx.home)/repo/config/agents/claude/config.jsonc"
    if $claude != null { $"($claude)\n" | save -f $"($ctx.home)/.claude.json" }
    $"($repo)\n" | save -f $"($ctx.home)/repo/config/agents/claude/settings.jsonc"
    $"($live)\n" | save -f $"($ctx.home)/.claude/settings.json"
}

def _compare [ctx: record]: nothing -> record {
    let r = run-audit $ctx.home $ctx.script
    {status: $r.exit_code, output: ($r.stdout | str trim --right --char "\n")}
}

def _section [output: string, name: string, block: int = 1]: nothing -> string {
    $output | lines
        | split list -r '^# ' --split before | get $block
        | split list -r '^## ' --split before | where {|section| ($section | get 0?) == $"## ($name)" }
        | first | skip 1 | where {|line| $line not-in ['' '(none)'] }
        | str join "\n"
}

@test
def "dot-audit claude hides malformed JSONC details and prints no partial report" [] {
    let c = $in
    _compare_setup $c '{}' '{}' '{"env":{"MY_API_KEY":"sk-leak\q"}}'
    let r = _compare $c
    assert equal $r.status 1 $r.output
    assert equal $r.output "audit: dot merge claude --dry-run failed; run it directly for details"
}

# Use the same fixture as the Go merge test.
@test
def "dot-audit claude reports merge changes and flags live data loss" [] {
    let c = $in
    let fixture = $"($DOTFILES)/internal/merge/testdata/claude-merge"
    _compare_setup $c (open --raw $"($fixture)/settings.jsonc") (open --raw $"($fixture)/live.json")
    let r = _compare $c
    assert equal $r.status 0 $r.output
    assert ($r.output | str starts-with '# settings.jsonc → ~/.claude/settings.json')
    assert equal ((_section $r.output 'Unapplied') | lines | sort) [
        'added live=undefined merged={"y":[1,2]}'
        'allow live=["a","b"] merged=["a"]'
        'empty live={} merged="x"'
        'gone live=1 merged=undefined'
        'keep live=["a","b"] merged=["a","b","c"]'
        'nul live=null merged={"x":1}'
        'num live=1 merged=2'
        'obj live=[1] merged={"x":1}'
        'theme live="light" merged="dark"'
    ]
    assert equal ((_section $r.output 'Merge risks') | lines) [
        'allow live=["a","b"] merged=["a"]'
        'gone live=1 merged=undefined'
        'obj live=[1] merged={"x":1}'
    ]
}

@test
def "dot-audit claude reports both files and filters live drift" [] {
    let c = $in
    let repo = '{
        // Enabled plugins.
        "enabledPlugins": {"a@m": true},
    }'
    let live = '{"enabledPlugins":{"a@m":true,"old@m":true},"hooks":{"x":1}}'
    _compare_setup $c $repo $live '{"copyOnSelect":false,"someList":["keep"]}' '{"copyOnSelect":true,"numStartups":7,"someNewSetting":"x","someList":["keep","drop"]}'
    let r = _compare $c
    assert equal $r.status 0 $r.output
    assert equal (_section $r.output 'Unapplied') ""
    assert equal (_section $r.output 'Live drift') 'enabledPlugins.old@m live=true'
    assert str contains $r.output '# config.jsonc → ~/.claude.json'
    assert equal (_section $r.output 'Unapplied' 2) "copyOnSelect live=true merged=false\nsomeList live=[\"keep\",\"drop\"] merged=[\"keep\"]"
    assert equal (_section $r.output 'Merge risks') ""
    assert equal (_section $r.output 'Merge risks' 2) 'someList live=["keep","drop"] merged=["keep"]'
    assert equal (_section $r.output 'Live drift' 2) 'someNewSetting live="x"'
}

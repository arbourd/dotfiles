# Run with tests/run.

use std/assert
use std/testing *
use settings_audit.nu [audit-checkout run-audit]

const DOTFILES = (path self | path dirname | path dirname)

@before-each
def setup [] {
    let home = mktemp -d -t claude-audit.XXXXXX
    {home: $home, script: (audit-checkout $home claude)}
}

@after-each
def teardown [] {
    rm -rf $in.home
}

# Write repo and live settings in the scratch home.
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
def "claude-settings-audit compare.nu fails without a partial report on malformed JSONC" [] {
    let c = $in
    _compare_setup $c '{}' '{}' '{"env":{"MY_API_KEY":"sk-leak\q"}}'
    let r = _compare $c
    assert equal $r.status 1
    assert equal $r.output "compare.nu: dot merge claude --dry-run failed; run it directly for details"
    assert not ($r.output | str contains 'sk-leak')
}

# Use the same fixture as the Go merge test.
@test
def "claude-settings-audit compare.nu predicts the real merge and flags only merges that lose live data" [] {
    let c = $in
    let fixture = $"($DOTFILES)/internal/merge/testdata/claude-merge"
    _compare_setup $c (open --raw $"($fixture)/settings.jsonc") (open --raw $"($fixture)/live.json")
    let r = _compare $c
    assert equal $r.status 0
    assert ($r.output | str starts-with '# settings.jsonc → ~/.claude/settings.json')
    let changes = _section $r.output 'Unapplied' | lines | parse '{key} live={before} merged={after}'

    let before = open $"($fixture)/live.json"
    let after = open $"($fixture)/merged.json"
    let changed = $before | columns | append ($after | columns) | uniq
        | where {|key| ($before | get -o $key) != ($after | get -o $key) }
    assert equal ($changes.key | sort) ($changed | sort)
    for change in $changes {
        let expected = if $change.key in $after {
            $after | get $change.key | to json -r
        } else { 'undefined' }
        assert equal $change.after $expected
    }
    # a scalar overwrite, an emptied value, a live null and an array that only adds entries lose nothing
    assert equal (_section $r.output 'Merge risks') "allow live=[\"a\",\"b\"] merged=[\"a\"]\ngone live=1 merged=undefined\nobj live=[1] merged={\"x\":1}"
}

@test
def "claude-settings-audit compare.nu reports both files and filters live drift" [] {
    let c = $in
    let repo = '{
        // Enabled plugins.
        "enabledPlugins": {"a@m": true},
    }'
    let live = '{"enabledPlugins":{"a@m":true,"old@m":true},"hooks":{"x":1}}'
    _compare_setup $c $repo $live '{"copyOnSelect":false,"someList":["keep"]}' '{"copyOnSelect":true,"numStartups":7,"someNewSetting":"x","someList":["keep","drop"]}'
    let r = _compare $c
    assert equal $r.status 0
    assert equal (_section $r.output 'Unapplied') ""
    assert equal (_section $r.output 'Live drift') 'enabledPlugins.old@m live=true'
    assert str contains $r.output '# config.jsonc → ~/.claude.json'
    assert equal (_section $r.output 'Unapplied' 2) "copyOnSelect live=true merged=false\nsomeList live=[\"keep\",\"drop\"] merged=[\"keep\"]"
    assert equal (_section $r.output 'Merge risks') ""
    assert equal (_section $r.output 'Merge risks' 2) 'someList live=["keep","drop"] merged=["keep"]'
    assert equal (_section $r.output 'Live drift' 2) 'someNewSetting live="x"'
}

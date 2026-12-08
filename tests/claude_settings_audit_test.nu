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
    $"($config)\n" | save -f $"($ctx.home)/repo/agents/claude/config.jsonc"
    if $claude != null { $"($claude)\n" | save -f $"($ctx.home)/.claude.json" }
    $"($repo)\n" | save -f $"($ctx.home)/repo/agents/claude/settings.jsonc"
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
def "claude-settings-audit compare.nu flags merges that lose live data, and only those" [] {
    let c = $in
    _compare_setup $c r#'{"theme":"dark","allow":["a"],"gone":null,"alreadyGone":null,"obj":{"x":1},"nul":{"x":1},"keep":["a","b","c"]}'# r#'{"theme":"light","allow":["a","b"],"gone":1,"obj":[1],"nul":null,"keep":["a","b"]}'#

    let r = _compare $c
    assert equal $r.status 0
    assert ($r.output | str starts-with '# settings.jsonc → ~/.claude/settings.json')
    # a scalar overwrite, a live null and an array that only adds entries change live but lose nothing
    assert str contains $r.output r#'theme live="light" merged="dark"'#
    assert str contains $r.output r#'nul live=null merged={"x":1}'#
    assert not ($r.output | str contains 'alreadyGone')
    assert str contains (_section $r.output 'Unapplied') 'keep live=["a","b"] merged=["a","b","c"]'
    assert equal (_section $r.output 'Merge risks') "allow live=[\"a\",\"b\"] merged=[\"a\"]\ngone live=1 merged=undefined\nobj live=[1] merged={\"x\":1}"
}

@test
def "claude-settings-audit compare.nu fails without a partial report on malformed JSONC" [] {
    let c = $in
    _compare_setup $c '{}' '{}' '{"broken":'
    let r = _compare $c
    assert equal $r.status 1
    assert equal $r.output "compare.nu: dot merge claude --dry-run failed; run it directly for details"
}

@test
def "claude-settings-audit compare.nu keeps secrets out of parse errors" [] {
    let c = $in
    _compare_setup $c '{}' '{"env":{"MY_API_KEY":"sk-leak\q"}}'
    let r = _compare $c
    assert equal $r.status 1
    assert not ($r.output | str contains 'sk-leak')
}

# Use the same fixture as the Go merge test.
@test
def "claude-settings-audit compare.nu predicts what the real merge writes" [] {
    let c = $in
    let fixture = $"($DOTFILES)/internal/merge/testdata/claude-merge"
    _compare_setup $c (open --raw $"($fixture)/settings.jsonc") (open --raw $"($fixture)/live.json")
    let r = _compare $c
    assert equal $r.status 0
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
    cp -f $"($fixture)/merged.json" $"($c.home)/.claude/settings.json"
    let applied = _compare $c
    assert equal $applied.status 0
    for block in [1 2] {
        assert equal (_section $applied.output 'Unapplied' $block) ""
        assert equal (_section $applied.output 'Merge risks' $block) ""
    }
}

@test
def "claude-settings-audit compare.nu reports both files and filters live drift" [] {
    let c = $in
    let repo = '{
        // Enabled plugins.
        "enabledPlugins": {"a@m": true},
    }'
    let live = '{"enabledPlugins":{"a@m":true,"old@m":true},"hooks":{"x":1}}'
    _compare_setup $c $repo $live '{"copyOnSelect":false}' '{"copyOnSelect":true,"numStartups":7,"someNewSetting":"x"}'
    let r = _compare $c
    assert equal $r.status 0
    assert equal (_section $r.output 'Unapplied') ""
    assert equal (_section $r.output 'Live drift') 'enabledPlugins.old@m live=true'
    assert str contains $r.output '# config.jsonc → ~/.claude.json'
    assert equal (_section $r.output 'Unapplied' 2) 'copyOnSelect live=true merged=false'
    assert equal (_section $r.output 'Live drift' 2) 'someNewSetting live="x"'
}

@test
def "claude-settings-audit compare.nu redacts secrets and keeps other values" [] {
    let c = $in
    _compare_setup $c '{"credentials":{"value":"FAKE_REPO"}}' '{"credentials":{"value":"FAKE_LIVE"},"env":{"NESTED":{"value":"FAKE_ENV"}},"api":{"apiKey":"FAKE_KEY","url":"https://e.x"},"maxTokens":8,"includeCoAuthoredBy":false,"nullable":[null,"abc",null]}'
    let r = _compare $c
    assert equal $r.status 0
    assert not ($r.output | str contains 'FAKE_')
    assert equal (_section $r.output 'Unapplied') 'credentials.value live="<redacted>" merged="<redacted>"'
    assert str contains $r.output 'env live={"NESTED":{"value":"<redacted>"}}'
    assert str contains $r.output 'api live={"apiKey":"<redacted>","url":"https://e.x"}'
    assert str contains $r.output 'maxTokens live=8'
    assert str contains $r.output 'includeCoAuthoredBy live=false'
    assert str contains $r.output 'nullable live=[null,"abc",null]'
}

@test
def "claude-settings-audit compare.nu fails on a missing repo file" [] {
    let r = _compare $in
    assert equal $r.status 1
    assert str contains $r.output 'dry-run failed'
    assert not ($r.output | str contains '## Unapplied')
}

@test
def "claude-settings-audit compare.nu fails on a non-object repo patch" [] {
    let c = $in
    _compare_setup $c '[]' '{}'
    let r = _compare $c
    assert equal $r.status 1
    assert str contains $r.output 'dry-run failed'
    assert not ($r.output | str contains '## Unapplied')
}

@test
def "claude-settings-audit compare.nu fails on a missing comma in live JSON" [] {
    let c = $in
    _compare_setup $c '{}' '{"a":1 "b":2}'
    let r = _compare $c
    assert equal $r.status 1
    assert str contains $r.output 'dry-run failed'
    assert not ($r.output | str contains '## Unapplied')
}

@test
def "claude-settings-audit compare.nu treats blank repo input as an empty object" [] {
    let c = $in
    _compare_setup $c ' ' '{"extra":1}'
    let r = _compare $c
    assert equal $r.status 0
    assert equal (_section $r.output 'Unapplied') ""
    assert equal (_section $r.output 'Live drift') 'extra live=1'
    assert equal (_section $r.output 'Merge risks') ""
}

@test
def "claude-settings-audit compare.nu reports merge risks in the config block" [] {
    let c = $in
    _compare_setup $c '{}' '{}' '{"someList":["keep"]}' '{"someList":["keep","drop"]}'
    let r = _compare $c
    assert equal $r.status 0
    assert equal (_section $r.output 'Merge risks') ""
    assert equal (_section $r.output 'Merge risks' 2) 'someList live=["keep","drop"] merged=["keep"]'
}

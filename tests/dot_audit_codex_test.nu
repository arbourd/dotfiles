use std/assert
use std/testing *
use dot_audit.nu [audit-checkout run-audit]

@before-each
def setup [] {
    let home = mktemp -d -t codex-audit.XXXXXX
    {home: $home, script: (audit-checkout $home codex)}
}

@after-each
def teardown [] {
    rm -rf $in.home
}

def _compare [ctx: record, repo: string, live: string]: nothing -> record {
    $"($repo)\n" | save -f $"($ctx.home)/repo/config/agents/codex/config.toml"
    $"($live)\n" | save -f $"($ctx.home)/.codex/config.toml"
    let r = run-audit $ctx.home $ctx.script
    {status: $r.exit_code, output: ($r.stdout | str trim)}
}

@test
def "dot-audit codex reports unapplied values and live drift, and skips local keys" [] {
    let repo = '[tui]
theme = "dark"
alt = [1]'
    let live = 'model = "m"
[tui]
theme = "light"
alt = [1]
new = true
api_key = "fake-audit-secret"
[projects.x]
trust_level = "trusted"'
    let r = _compare $in $repo $live
    assert equal $r.status 0 $r.output
    let report = $r.output | lines
    assert equal ($report | first 2) [
        '# config.toml → ~/.codex/config.toml'
        $"\(($in.home | path join repo config agents codex config.toml | path expand --strict)\)"
    ]
    assert equal ($report | skip 2) [
        ''
        '## Unapplied'
        'tui.theme live="light" merged="dark"'
        ''
        '## Live drift'
        'tui.api_key live="<redacted>"'
        'tui.new live=true'
        ''
        '## Merge risks'
        '(none)'
    ]
}

@test
def "dot-audit codex flags removed array entries and replaced tables" [] {
    let repo = 'items = ["keep"]
expanded = [1, 2]
section = false'
    let live = 'items = ["keep", "drop"]
expanded = [1]
[section]
enabled = true'
    let r = _compare $in $repo $live
    assert equal $r.status 0 $r.output
    let risks = ($r.output | split row "## Merge risks\n" | last | lines | sort)
    assert equal $risks [
        'items live=["keep","drop"] merged=["keep"]'
        'section live={"enabled":true} merged=false'
    ]
}

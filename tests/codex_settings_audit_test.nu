# Run with tests/run.

use std/assert
use std/testing *
use settings_audit.nu [audit-checkout run-audit]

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
def "codex-settings-audit compare.nu reports unapplied values and live drift, and skips local keys" [] {
    let r = _compare $in "[tui]\ntheme = \"dark\"\nalt = [1]" "model = \"m\"\n[tui]\ntheme = \"light\"\nalt = [1]\nnew = true\napi_key = \"fake-audit-secret\"\n[projects.x]\ntrust_level = \"trusted\""
    assert equal $r.status 0
    assert equal ($r.output | lines) [
        '# Unapplied: in config.toml, not yet in ~/.codex/config.toml'
        'tui.theme ours="dark" live="light"'
        ''
        '# Live drift: set in ~/.codex/config.toml, not in config.toml'
        'tui.api_key live="<redacted>"'
        'tui.new live=true'
    ]
}

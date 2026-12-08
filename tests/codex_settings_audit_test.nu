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
    $"($repo)\n" | save -f $"($ctx.home)/repo/agents/codex/config.toml"
    $"($live)\n" | save -f $"($ctx.home)/.codex/config.toml"
    let r = run-audit $ctx.home $ctx.script
    {status: $r.exit_code, output: ($r.stdout | str trim)}
}

@test
def "codex-settings-audit compare.nu reports unapplied values and live drift, and skips local keys" [] {
    let r = _compare $in "[tui]\ntheme = \"dark\"\nalt = [1]" "model = \"m\"\n[tui]\ntheme = \"light\"\nalt = [1]\nnew = true\n[projects.x]\ntrust_level = \"trusted\""
    assert equal $r.status 0
    assert equal $r.output "# Unapplied: in config.toml, not yet in ~/.codex/config.toml\ntui.theme ours=\"dark\" live=\"light\"\n\n# Live drift: set in ~/.codex/config.toml, not in config.toml\ntui.new live=true"
}

@test
def "codex-settings-audit compare.nu redacts secrets and keeps other values" [] {
    let live = 'preferred_auth_method = "chatgpt"
APIKey = "FAKE_KEY"
tokens = ["FAKE_TOKEN"]
model_auto_compact_token_limit = 123
[mcp_servers.x]
bearer_token_env_var = "TOKEN_VAR"
url = "https://e.x"
[shell_environment_policy.set]
CUSTOM = "FAKE_ENV"
[mcp_servers.x.http_headers]
X-Custom = "FAKE_HEADER"'
    let r = _compare $in '' $live
    assert equal $r.status 0
    assert not ($r.output | str contains 'FAKE_')
    assert str contains $r.output 'APIKey live="<redacted>"'
    assert str contains $r.output 'model_auto_compact_token_limit live=123'
    assert str contains $r.output 'mcp_servers.x.bearer_token_env_var live="TOKEN_VAR"'
    assert str contains $r.output 'mcp_servers.x.url live="https://e.x"'
    assert str contains $r.output 'preferred_auth_method live="chatgpt"'
}

@test
def "codex-settings-audit compare.nu fails with one line on malformed TOML" [] {
    let r = _compare $in '' 'a = ['
    assert equal $r.status 1
    assert ($r.output | str starts-with 'compare.nu: ')
    assert equal ($r.output | lines | length) 1
}

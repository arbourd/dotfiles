use std/assert
use std/testing *
use ../.agents/skills/settings-audit.nu preview

@test
def "settings-audit preview redacts secrets and keeps other values" [] {
    let cases = [
        [key value expected];
        [credentials.value 'FAKE_LIVE' '"<redacted>"']
        [env {NESTED: {value: 'FAKE_ENV'}} '{"NESTED":{"value":"<redacted>"}}']
        [api {apiKey: 'FAKE_KEY', url: 'https://e.x'} '{"apiKey":"<redacted>","url":"https://e.x"}']
        [APIKey 'FAKE_KEY' '"<redacted>"']
        [tokens ['FAKE_TOKEN'] '["<redacted>"]']
        [mcp_servers.x.http_headers {X-Custom: 'FAKE_HEADER'} '{"X-Custom":"<redacted>"}']
        [shell_environment_policy.set {CUSTOM: 'FAKE_ENV'} '{"CUSTOM":"<redacted>"}']
        [mcp_servers.x.bearer_token_env_var 'TOKEN_VAR' '"TOKEN_VAR"']
        [mcp_servers.x.url 'https://e.x' '"https://e.x"']
        [maxTokens 8 '8']
        [model_auto_compact_token_limit 123 '123']
        [includeCoAuthoredBy false 'false']
        [nullable [null 'abc' null] '[null,"abc",null]']
        [preferred_auth_method 'chatgpt' '"chatgpt"']
    ]
    for case in $cases {
        assert equal (preview $case.key $case.value) $case.expected $case.key
    }
}

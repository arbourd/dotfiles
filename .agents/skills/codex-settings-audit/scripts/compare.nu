#!/usr/bin/env nu

# Report changes from the checkout’s dot merge codex preview.

use ../../settings-audit.nu *

const ROOT = path self | path dirname | path join ../../../.. | path expand

# Ignore machine-specific keys and keys that Codex writes itself.
const LOCAL_KEYS = [
    model model_provider model_reasoning_effort model_providers projects notice
    cli_auth_credentials_store mcp_oauth_credentials_store hooks.state
    tui.model_availability_nux tui.screen_reader_detection_done
]

def unapplied [ours: record, live: record, merged: record, prefix: string = '']: nothing -> list<string> {
    $ours | items {|key, value|
        let dotted = $"($prefix)($key)"
        let expected = $merged | get $key
        let has = $key in $live
        let live_value = $live | get -o $key
        if ($value | is-record) and ($live_value | is-record) {
            unapplied $value $live_value $expected $"($dotted)."
        } else if not $has or $expected != $live_value {
            let current = if $has { preview $dotted $live_value } else { 'undefined' }
            [$"($dotted) ours=(preview $dotted $expected) live=($current)"]
        } else { [] }
    } | flatten
}

def drift [live: record, ours: record, prefix: string = '']: nothing -> list<string> {
    $live | items {|key, value|
        let dotted = $"($prefix)($key)"
        if $dotted in $LOCAL_KEYS { return [] }
        let has = $key in $ours
        let repo_value = $ours | get -o $key
        if ($value | is-record) and (not $has or ($repo_value | is-record)) {
            drift $value (if $has { $repo_value } else { {} }) $"($dotted)."
        } else if not $has {
            [$"($dotted) live=(preview $dotted $value)"]
        } else { [] }
    } | flatten
}

def main [] {
    let file = merge-preview $ROOT codex | first

    print '# Unapplied: in config.toml, not yet in ~/.codex/config.toml'
    for line in (unapplied $file.repo $file.live $file.merged) { print $line }

    print "\n# Live drift: set in ~/.codex/config.toml, not in config.toml"
    for line in (drift $file.live $file.repo) { print $line }
}

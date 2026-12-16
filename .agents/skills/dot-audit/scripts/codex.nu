#!/usr/bin/env nu

# Report changes from the checkout’s dot merge codex preview.

use lib.nu *

const ROOT = path self | path dirname | path join ../../../.. | path expand

# Ignore machine-specific keys and keys that Codex writes itself.
const LOCAL_KEYS = [
    model model_provider model_reasoning_effort model_providers projects notice
    cli_auth_credentials_store mcp_oauth_credentials_store hooks.state
    tui.model_availability_nux tui.screen_reader_detection_done
]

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
    let all = changes $file.live $file.merged
    let drift_lines = drift $file.live $file.repo
    let risks = $all | where {|c| loses $c.before $c.after }

    [
        ...(header $file)
        ''
        '## Unapplied'
        ...($all | each {|c| change-line $c } | default -e ['(none)'])
        ''
        '## Live drift'
        ...($drift_lines | default -e ['(none)'])
        ''
        '## Merge risks'
        ...($risks | each {|c| change-line $c } | default -e ['(none)'])
    ] | str join "\n" | print
}

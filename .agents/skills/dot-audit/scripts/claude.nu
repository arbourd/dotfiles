#!/usr/bin/env nu

# Report changes from the checkout’s dot merge claude preview.

const SCRIPTS = path self | path dirname
use lib.nu *

const ROOT = path self | path dirname | path join ../../../.. | path expand

# Returns {key, live} for live entries the repo file lacks.
def drift [live: record, ours: record, prefix: string = '']: nothing -> list<record> {
    $live | items {|key, value|
        let dotted = $"($prefix)($key)"
        if $key not-in $ours {
            [{key: $dotted, live: $value}]
        } else if ($value | is-record) and ($ours | get $key | is-record) {
            drift $value ($ours | get $key) $"($dotted)."
        } else { [] }
    } | flatten
}

def compare [file: record, denylist: record]: nothing -> string {
    let repo_file = $file.repo_path | path basename
    let denied = $denylist | get -o $repo_file
    if not ($denied | is-list) { fail $"claude-denylist.json must list ($repo_file) as an array of keys" }

    let ours = $file.repo
    let live_raw = $file.live
    let live_is_record = $live_raw | is-record
    let live = if $live_is_record { $live_raw } else { {} }
    let merged = $file.merged
    let all = changes $live $merged

    let drift_lines = drift $live $ours | where key not-in $denied | each {|d| $"($d.key) live=(preview $d.key $d.live)" }
    let whole = if not $live_is_record and $live_raw != null {
        [$"\(whole file\) live=(preview '' $live_raw) is not a JSON object; the merge replaces it"]
    } else { [] }
    let risks = $whole | append ($all | where {|c| loses $c.before $c.after } | each {|c| change-line $c })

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
        ...($risks | default -e ['(none)'])
    ] | str join "\n"
}

def main [] {
    let denylist = try {
        open --raw ($SCRIPTS | path join claude-denylist.json) | from json
    } catch {|e| fail $"claude-denylist.json: ($e.msg)" }
    let reports = merge-preview $ROOT claude | each {|file| compare $file $denylist }
    print ($reports | str join "\n\n")
}

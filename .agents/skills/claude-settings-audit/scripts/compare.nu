#!/usr/bin/env nu

# Report changes from the checkout’s dot merge claude preview.

const SCRIPTS = path self | path dirname
use ../../settings-audit.nu *

const ROOT = path self | path dirname | path join ../../../.. | path expand

def is-list []: any -> bool { ($in | describe -d).type == list }

def preview-entry [key: string, entry: record]: nothing -> string {
    if $entry.set { preview $key $entry.v } else { 'undefined' }
}

# Track key presence separately from null.
def lookup [object: record, key: string]: nothing -> record {
    {set: ($key in $object), v: ($object | get -o $key)}
}

# Returns {key, before, after} for each differing leaf.
def changes [before: record, after: record, prefix: string = '']: nothing -> list<record> {
    $before | columns | append ($after | columns) | uniq | each {|key|
        let dotted = $"($prefix)($key)"
        let was = lookup $before $key
        let now = lookup $after $key
        if ($was.v | is-record) and ($now.v | is-record) {
            changes $was.v $now.v $"($dotted)."
        } else if $was != $now {
            [{key: $dotted, before: $was, after: $now}]
        } else { [] }
    } | flatten
}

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

# Missing, null, and empty values hold nothing to lose.
def loses [before: record, after: record]: nothing -> bool {
    let was = $before.v
    if not $before.set or $was == null or $was == [] or $was == {} { return false }
    if not $after.set { return true }
    if ($was | is-list) and ($after.v | is-list) { return ($was | any {|item| $item not-in $after.v }) }
    ($was | is-record) or ($was | is-list)
}

def line [c: record]: nothing -> string {
    let before = preview-entry $c.key $c.before
    let after = preview-entry $c.key $c.after
    $"($c.key) live=($before) merged=($after)"
}

def compare [file: record, denylist: record]: nothing -> string {
    let repo_file = $file.repo_path | path basename
    let denied = $denylist | get -o $repo_file
    if not ($denied | is-list) { fail $"denylist.json must list ($repo_file) as an array of keys" }
    let live_name = $file.live_path | str replace ($env.HOME | path expand --no-symlink) '~'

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
    let risks = $whole | append ($all | where {|c| loses $c.before $c.after } | each {|c| line $c })

    [
        $"# ($repo_file) → ($live_name)"
        $"\(($file.repo_path)\)"
        ''
        '## Unapplied'
        ...($all | each {|c| line $c } | default -e ['(none)'])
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
        open --raw ($SCRIPTS | path join denylist.json) | from json
    } catch {|e| fail $"denylist.json: ($e.msg)" }
    let reports = merge-preview $ROOT claude | each {|file| compare $file $denylist }
    print ($reports | str join "\n\n")
}

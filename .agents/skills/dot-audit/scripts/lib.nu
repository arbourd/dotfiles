export def fail [message: string] {
    print -e $"audit: ($message)"
    exit 1
}

export def merge-preview [root: string, target: string] {
    let result = try {
        with-env {DOT_DIR: $root} {
            cd $root
            ^go run ./cmd/dot merge $target --dry-run | complete
        }
    } catch {|e| fail $e.msg }
    # dot's errors can quote unredacted file contents.
    if $result.exit_code != 0 { fail $"dot merge ($target) --dry-run failed; run it directly for details" }
    try { $result.stdout | from json } catch {|e| fail $e.msg }
}

export def is-record []: any -> bool { ($in | describe -d).type == record }

# Redact strings by key name. Commands, arguments, and URLs can still contain secrets.
const SECRET_WORD = '(?i)(token|secret|password|passwd|key|credential|cookie|auth)s?$|^(authorization|bearer|pat)$'
const SECRET_TABLE = '(^|\.)(env|headers|http_headers|shell_environment_policy\.set)\.'

def is-secret [key: string]: nothing -> bool {
    ($key | split row '.' | any {|part|
        let word = $part | split row -r '[-_]|(?<=[a-z])(?=[A-Z])|(?<=[A-Z])(?=[A-Z][a-z])' | last
        $word =~ $SECRET_WORD
    }) or ($key =~ $SECRET_TABLE)
}

def redact [key: string]: any -> any {
    let value = $in
    match ($value | describe -d).type {
        list => ($value | enumerate | each --keep-empty {|e| $e.item | redact $"($key).($e.index)" })
        record => ($value | columns | reduce -f {} {|child, result|
            $result | insert $child ($value | get $child | redact $"($key).($child)")
        })
        string => (if (is-secret $key) { '<redacted>' } else { $value })
        _ => $value
    }
}

export def preview [key: string, value: any]: nothing -> string {
    let text = $value | redact $key | to json -r
    if ($text | str length -g) > 70 { $"($text | str substring -g 0..<70)…" } else { $text }
}

export def is-list []: any -> bool { ($in | describe -d).type == list }

def preview-entry [key: string, entry: record]: nothing -> string {
    if $entry.set { preview $key $entry.v } else { 'undefined' }
}

# Track key presence separately from null.
def lookup [object: record, key: string]: nothing -> record {
    {set: ($key in $object), v: ($object | get -o $key)}
}

# Returns {key, before, after} for each differing leaf.
export def changes [before: record, after: record, prefix: string = '']: nothing -> list<record> {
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

# Missing, null, and empty values hold nothing to lose.
export def loses [before: record, after: record]: nothing -> bool {
    let was = $before.v
    if not $before.set or $was == null or $was == [] or $was == {} { return false }
    if not $after.set { return true }
    if ($was | is-list) and ($after.v | is-list) { return ($was | any {|item| $item not-in $after.v }) }
    ($was | is-record) or ($was | is-list)
}

# Returns the report header: repo file, live file, and the repo path.
export def header [file: record]: nothing -> list<string> {
    let live_name = $file.live_path | str replace ($env.HOME | path expand --no-symlink) '~'
    [$"# ($file.repo_path | path basename) → ($live_name)" $"\(($file.repo_path)\)"]
}

export def change-line [c: record]: nothing -> string {
    let before = preview-entry $c.key $c.before
    let after = preview-entry $c.key $c.after
    $"($c.key) live=($before) merged=($after)"
}

export def merge-report [file: record, unapplied: list<string>, drift: list<string>, risks: list<string>]: nothing -> string {
    [
        ...(header $file)
        ''
        '## Unapplied'
        ...($unapplied | default -e ['(none)'])
        ''
        '## Live drift'
        ...($drift | default -e ['(none)'])
        ''
        '## Merge risks'
        ...($risks | default -e ['(none)'])
    ] | str join "\n"
}

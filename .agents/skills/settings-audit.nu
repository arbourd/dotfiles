export def fail [message: string] {
    print -e $"compare.nu: ($message)"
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

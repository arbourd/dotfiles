#!/usr/bin/env nu
# Compares config/rex/defaults.sh with the live com.superlogical.rex preferences.
# Usage: nu .agents/skills/rex-settings-audit/scripts/compare.nu (read-only).

const DOMAIN = 'com.superlogical.rex'
const REPO_PATH = path self | path dirname | path join '../../../../config/rex/defaults.sh' | path expand

# Ignore keys that Rex, AppKit, or Sparkle write themselves.
const LOCAL_KEYS = [
    'Onboarding.firstRun'
    'RexSync.servers'
    'Workspace.activityGroupingResetToPriority'
    'Workspace.lastFocusedSession'
    'Workspace.launchKeyboardLayoutID'
    'Workspace.programActivitySeen'
    'rex.local-server.cached-route.v1'
    'rex.sync.hosts-migrated.v1'
]
const LOCAL_PATTERNS = ['^NS', '^SU', '^Shortcuts\..*Prompt$']

def is-local [key: string]: nothing -> bool {
    $key in $LOCAL_KEYS or ($LOCAL_PATTERNS | any {|pattern| $key =~ $pattern })
}

def fail [message: string] {
    print -e $"compare.nu: ($message)"
    exit 1
}

# Converts one plist XML node to a nu value. Data blobs stay opaque.
def plist-value [node: record]: nothing -> any {
    let text = $node.content | where tag == null | get content | str join
    match $node.tag {
        'string' | 'date' => $text
        'integer' => ($text | into int)
        'real' => ($text | into float)
        'true' => true
        'false' => false
        'data' => $"<data, ($text | str replace -ar '\s' '' | str length) base64 chars>"
        'array' => ($node.content | where tag != null | each {|child| plist-value $child })
        'dict' => (plist-dict $node)
        _ => (fail $"unknown plist tag ($node.tag)")
    }
}

def plist-dict [node: record]: nothing -> record {
    $node.content | where tag != null | chunks 2 | reduce -f {} {|pair, settings|
        let key = $pair.0.content.0.content
        $settings | insert $key (plist-value $pair.1)
    }
}

# Reads the live domain as a record. An unwritten domain counts as {}.
def live-settings [plist?: path]: nothing -> record {
    let xml = if $plist != null {
        open --raw $plist
    } else {
        let export = ^defaults export $DOMAIN - | complete
        if $export.exit_code != 0 { return {} }
        $export.stdout
    }
    let root = try { $xml | from xml --allow-dtd } catch {|e| fail $"live plist: ($e.msg)" }
    let dict = $root.content | where tag == 'dict' | get 0?
    if $dict == null { return {} }
    plist-dict $dict
}

# Parses each `defaults write` line and the `# Default:` comment above it.
def repo-settings [file: path]: nothing -> table {
    let lines = open --raw $file | lines
    let domain_pattern = $DOMAIN | str replace -a '.' '\.'
    let write_pattern = '^defaults write ' + $domain_pattern + ' (?<key>\S+) -(?<type>\w+) (?<raw>.+)$'
    $lines | enumerate | each {|entry|
        let write = $entry.item | parse -r $write_pattern | get 0?
        if $write == null { return null }
        let line = $entry.index + 1
        let raw = $write.raw | str trim
        let unquoted = if ($raw =~ '^".*"$') { $raw | str substring 1..-2 } else { $raw }
        let value = match $write.type {
            'string' => $unquoted
            'bool' | 'boolean' => (($unquoted | str lowercase) in ['true', 'yes', '1'])
            'int' | 'integer' => ($unquoted | into int)
            'float' => ($unquoted | into float)
            _ => (fail $"($file):($line): unsupported type -($write.type)")
        }
        let above = if $entry.index > 0 { $lines | get ($entry.index - 1) } else { '' }
        let default = $above | parse -r '^# Default: (?<value>.*)$' | get value.0?
        {key: $write.key, value: $value, default: $default, line: $line}
    }
}

def preview [value: any]: nothing -> string {
    let text = $value | to nuon
    if ($text | str length) > 70 { $"($text | str substring 0..69)…" } else { $text }
}

def main [
    --repo: path # defaults script to compare (default: config/rex/defaults.sh)
    --plist: path # plist XML to read instead of `defaults export`
] {
    let repo_file = $repo | default $REPO_PATH
    if not ($repo_file | path exists) { fail $"($repo_file): not found" }
    let ours = repo-settings $repo_file
    let live = live-settings $plist

    print '# Unapplied: in config/rex/defaults.sh, not yet in the live domain'
    for setting in $ours {
        let live_value = $live | get -o $setting.key
        if $live_value == $setting.value { continue }
        let live_preview = if $setting.key in $live { preview $live_value } else { 'unset' }
        print $"($setting.key) ours=(preview $setting.value) live=($live_preview)"
    }

    print "\n# Live drift: set in the live domain, not in config/rex/defaults.sh"
    for key in ($live | columns | sort) {
        if (is-local $key) or ($key in $ours.key) { continue }
        print $"($key) live=(preview ($live | get $key))"
    }

    print "\n# Missing defaults: repo keys without a `# Default:` comment above them"
    for setting in ($ours | where default == null) {
        print $"($setting.key) line=($setting.line)"
    }
}

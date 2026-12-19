#!/usr/bin/env nu

# Compare config/agents/sage.yaml with ~/.agents/sage.yaml and the skill directories.

use lib.nu fail

const ROOT = path self | path dirname | path join ../../../.. | path expand
const MANIFEST = $ROOT | path join config agents sage.yaml

def skills [file: string]: nothing -> list<record> {
    if not ($file | path exists) { return [] }
    let parsed = try { open --raw $file | from yaml } catch {|e| fail $"($file): ($e.msg)" }
    $parsed | get -o skills | default [] | each {|s|
        let repo = $s.repo? | default ''
        let local = $s.local_path? | default ''
        let source = if ($local | is-not-empty) { $local } else { $repo | str replace -r '^https://github\.com/' '' }
        {
            name: $s.name
            source: $"($source)/($s.path? | default '')"
            ref: ($s.ref? | default '')
        }
    }
}

def at [s: record]: nothing -> string {
    let ref = if ($s.ref | is-empty) { '(no ref)' } else { $s.ref }
    $"($s.source)@($ref)"
}

def entry [s: record]: nothing -> string { $"($s.name) (at $s)" }

# Lists directories that Sage does not manage. In ~/.claude/skills, a real directory blocks Sage's link.
def unmanaged [home: string, managed: list<string>]: nothing -> list<string> {
    let agents = $home | path join .agents skills
    let claude = $home | path join .claude skills
    let from_agents = if ($agents | path exists) {
        ls -a $agents | where type == dir | get name | path basename
            | where {|n| $n not-in $managed and not ($n | str starts-with '.') }
            | each {|n| $"~/.agents/skills/($n)" }
    } else { [] }
    let from_claude = if ($claude | path exists) {
        ls -a $claude | where type == dir | get name | path basename
            | where {|n| not ($n | str starts-with '.') }
            | each {|n| $"~/.claude/skills/($n)" }
    } else { [] }
    [...$from_agents ...$from_claude]
}

def section [title: string, rows: list<string>]: nothing -> list<string> {
    [$"## ($title)" ...(if ($rows | is-empty) { ['(none)'] } else { $rows })]
}

def main [] {
    if not ($MANIFEST | path exists) { fail $"($MANIFEST) not found" }
    let home = $env.HOME
    let repo = skills $MANIFEST
    let live = skills ($home | path join .agents sage.yaml)

    let extra = $live | where name not-in $repo.name | each { entry $in }
    let missing = $repo | where name not-in $live.name | each { entry $in }
    let changed = $repo | where name in $live.name | each {|r|
        let l = $live | where name == $r.name | first
        if $l != $r { [$"($r.name) live=(at $l) repo=(at $r)"] } else { [] }
    } | flatten

    print ([
        $"# sage.yaml → ~/.agents/sage.yaml \(($MANIFEST)\)"
        ''
        ...(section 'Not in repo' $extra)
        ''
        ...(section 'Not installed' $missing)
        ''
        ...(section 'Different' $changed)
        ''
        ...(section 'Unmanaged' (unmanaged $home $live.name))
    ] | str join "\n")
}

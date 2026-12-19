use std/assert
use std/testing *
use dot_audit.nu [copy-scripts SCRIPTS]

@before-each
def setup [] {
    {home: (mktemp -d -t skills-audit.XXXXXX)}
}

@after-each
def teardown [] {
    rm -rf $in.home
}

def manifest [skills: list<record>]: nothing -> string {
    {schema_version: 1, skills: $skills} | to yaml
}

def skill [name: string, ref?: string]: nothing -> record {
    let s = {name: $name, repo: 'https://github.com/arbourd/skills', path: $name}
    if $ref == null { $s } else { $s | insert ref $ref }
}

def _audit [home: string]: nothing -> record {
    let script = $home | path join repo $SCRIPTS skills.nu
    let r = with-env {HOME: $home} { ^nu -n $script o+e>| complete }
    # Skip the header with the scratch path and the blank line.
    {status: $r.exit_code, report: ($r.stdout | lines | skip 2)}
}

def _setup [home: string, repo: list<record>, live: list<record>] {
    copy-scripts ($home | path join repo) | ignore
    mkdir ($home | path join repo config agents) ($home | path join .agents)
    manifest $repo | save ($home | path join repo config agents sage.yaml)
    manifest $live | save ($home | path join .agents sage.yaml)
}

@test
def "dot-audit skills reports extra, missing, different and unmanaged skills" [] {
    let h = $in.home
    _setup $h [(skill same v1.0.0) (skill pinned v0.1.0) (skill wanted v1.0.0)] [
        (skill same v1.0.0) (skill pinned) (skill extra abc123)
    ]
    mkdir ($h | path join .agents skills same) ($h | path join .agents skills rex)
    mkdir ($h | path join .claude skills old) ($h | path join .claude skills .hidden)
    ^ln -s ($h | path join .agents skills same) ($h | path join .claude skills same)

    let r = _audit $h
    assert equal $r.status 0 ($r.report | str join "\n")
    assert equal $r.report [
        '## Not in repo' 'extra arbourd/skills/extra@abc123'
        '' '## Not installed' 'wanted arbourd/skills/wanted@v1.0.0'
        '' '## Different' 'pinned live=arbourd/skills/pinned@(no ref) repo=arbourd/skills/pinned@v0.1.0'
        '' '## Unmanaged' '~/.agents/skills/rex' '~/.claude/skills/old'
    ]
}

@test
def "dot-audit skills treats a missing live manifest as empty" [] {
    let h = $in.home
    _setup $h [(skill wanted v1.0.0)] []
    rm ($h | path join .agents sage.yaml)

    let r = _audit $h
    assert equal $r.status 0 ($r.report | str join "\n")
    assert equal $r.report [
        '## Not in repo' '(none)'
        '' '## Not installed' 'wanted arbourd/skills/wanted@v1.0.0'
        '' '## Different' '(none)'
        '' '## Unmanaged' '(none)'
    ]
}

@test
def "dot-audit skills reports local skill sources" [] {
    let h = $in.home
    _setup $h [(skill shared v1.0.0)] [
        {name: shared, local_path: /local/shared, path: '.'}
        {name: personal, local_path: /local/personal, path: '.'}
    ]
    let r = _audit $h
    assert equal $r.status 0 ($r.report | str join "\n")
    assert ('personal /local/personal/.@(no ref)' in $r.report)
    assert ('shared live=/local/shared/.@(no ref) repo=arbourd/skills/shared@v1.0.0' in $r.report)
}

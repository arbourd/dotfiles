use std/assert
use std/testing *

const DOTFILES = (path self | path dirname | path dirname)

@before-each
def setup [] {
    {home: (mktemp -d -t agent-review.XXXXXX)}
}

@after-each
def teardown [] {
    rm -rf $in.home
}

def exec [ctx: record, argv: list<string>, --cwd: string]: nothing -> record {
    let cwd = $cwd | default $env.PWD
    let r = do {
        cd $cwd
        "" | run-external ...$argv o+e>| complete
    }
    {status: $r.exit_code, output: ($r.stdout | str replace -r '\n+$' '')}
}

def between [start: string, --stop: string]: list<string> -> list<string> {
    $in | reduce -f {f: false, out: []} {|l, acc|
        if $l =~ $start {
            {f: true, out: $acc.out}
        } else if $stop != null and $l =~ $stop {
            {f: false, out: $acc.out}
        } else if $acc.f {
            {f: true, out: ($acc.out | append $l)}
        } else {
            $acc
        }
    } | get out
}

def field [n: int]: string -> string {
    $in | str trim | split row -r '\s+' | get -o $n | default ''
}

@test
def "repo codex config.toml pins every marketplace to a ref" [] {
    let markets = open --raw $"($DOTFILES)/agents/codex/config.toml" | from toml | get marketplaces | values
    assert ($markets | all {|m|
        ($m.ref? | default '') != '' and ($m.source? | default '') =~ '^https://github\.com/[^/]+/[^/]+\.git$'
    })
}

# jsonc-query evaluates expr with j bound to the file's JSONC, parsed by sqlite.
def jsonc-query [file: string, expr: string]: nothing -> string {
    ^sqlite3 ':memory:' (["WITH f(j) AS (SELECT json(CAST(readfile('" $file "') AS TEXT))) SELECT " $expr " FROM f"] | str join)
}

@test
def "repo claude settings.jsonc has no hooks key" [] {
    assert equal (jsonc-query $"($DOTFILES)/agents/claude/settings.jsonc" "json_type(j, '$.hooks') IS NULL") "1"
}

@test
def "repo claude settings.jsonc marketplace pins still match the Renovate regexes" [] {
    let c = $in
    let file = $"($DOTFILES)/agents/claude/settings.jsonc"
    let pins = jsonc-query $file "(SELECT count(*) FROM json_each(j, '$.extraKnownMarketplaces'))" | into int
    assert ($pins > 0)
    # Every pin must match one of the configured regexes, run as Renovate does over the raw file.
    let r = exec $c [bun '-e' r#'
        const fs = require("fs");
        const [renovate, file] = process.argv.slice(1);
        const text = fs.readFileSync(file, "utf8");
        const regexes = JSON.parse(fs.readFileSync(renovate, "utf8")).customManagers
            .filter((m) => m.managerFilePatterns.includes("agents/claude/settings.jsonc"))
            .flatMap((m) => m.matchStrings)
            .map((r) => new RegExp(r, "g"));
        const matchedRepos = regexes.flatMap((r) => [...text.matchAll(r)].map((m) => m.groups.depName));
        console.log(new Set(matchedRepos).size);
    '# $"($DOTFILES)/.github/renovate.json" $file]
    assert equal $r.status 0
    assert equal ($r.output | ansi strip | into int) $pins
}

@test
def ".claude/skills links to the repo skills" [] {
    assert equal ($"($DOTFILES)/.claude/skills/orca-settings/SKILL.md" | path type) file
}

@test
def "orca-settings defaults.js prints defaults from a given dir and leaves it in place" [] {
    let c = $in
    mkdir $"($c.home)/asar/out/shared/orca-profiles"
    "exports.getDefaultSettings = () => ({ theme: 'system' });\n" | save $"($c.home)/asar/out/shared/orca-profiles/constants.js"

    let r = exec $c [bun $"($DOTFILES)/.agents/skills/orca-settings/scripts/defaults.js" $"($c.home)/asar"]
    assert equal $r.status 0
    assert equal ($r.output | from json).theme system
    assert equal ($"($c.home)/asar/out/shared/orca-profiles/constants.js" | path type) file
}

@test
def "vendored skills are pinned and present in agents/skills" [] {
    let skills = open $"($DOTFILES)/agents/skills.json" | get skills
    # A commit pin is immutable; a branch or tag in its place would drift silently.
    let unpinned = $skills | values | get source | where not ($it =~ '@[0-9a-f]{40}$')
    assert equal $unpinned []

    # Skills absent from skills.json are local and maintained here.
    for name in ($skills | columns) {
        assert ($"($DOTFILES)/agents/skills/($name)/SKILL.md" | path exists) $"($name) not vendored"
    }
}

def build-dot [ctx: record]: nothing -> string {
    let binary = $"($ctx.home)/dot"
    let r = exec $ctx --cwd $DOTFILES [go build -o $binary ./cmd/dot]
    assert equal $r.status 0 $r.output
    $binary
}

def matrix []: nothing -> list<string> {
    open --raw $"($DOTFILES)/.github/workflows/ci.yml" | lines
        | between 'command:' --stop 'steps:' | where ($it | str trim) != ''
        | each { str trim | str replace -r '^- ' '' }
}

def targets [ctx: record, binary: string, cmd: string]: nothing -> list<string> {
    let r = exec $ctx --cwd $DOTFILES [$binary $cmd --help]
    assert equal $r.status 0 $r.output
    let result = $r.output | lines | between '^Targets:' --stop '^Usage:'
        | each { field 0 } | where $it != '' | sort
    assert ($result | is-not-empty)
    $result
}

@test
def "command lists stay in sync across Go dot and ci" [] {
    let c = $in
    let binary = build-dot $c
    let r = exec $c --cwd $DOTFILES [$binary --help]
    assert equal $r.status 0 $r.output
    let commands = $r.output | lines | between '^Available Commands:' --stop '^Flags:'
        | each { field 0 } | where $it != '' and $it != 'completion' | sort
    assert ($commands | is-not-empty)
    let ci = matrix | each { field 0 } | uniq | sort
    assert equal $ci $commands
}

@test
def "install and merge targets stay in sync across Go dot and ci" [] {
    let c = $in
    let binary = build-dot $c
    let installs = targets $c $binary install | each {|t| $"install ($t)" }
    let ci = matrix
    let ci_installs = $ci | where ($it | str starts-with 'install ') | sort
    assert equal $ci_installs $installs
    let merges = targets $c $binary merge
    assert ($merges | is-not-empty)
    assert equal ($ci | where ($it | str starts-with 'merge')) [merge]
}

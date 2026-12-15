use std/assert
use std/testing *

const DOTFILES = (path self | path dirname | path dirname)

@test
def "renovate managers for internal/install/pins.go match every pin, and config/sh/fish_plugins pins the same Fisher" [] {
    # Nushell regexes lack named groups, so use JavaScript as Renovate does.
    let r = ^bun -e r#'
        const fs = require("fs");
        const [renovate, file] = process.argv.slice(1);
        const text = fs.readFileSync(file, "utf8");
        const managers = JSON.parse(fs.readFileSync(renovate, "utf8")).customManagers
            .filter((m) => m.managerFilePatterns.includes("internal/install/pins.go"));
        const found = managers.flatMap((m) => m.matchStrings)
            .flatMap((s) => [...text.matchAll(new RegExp(s, "g"))].map((x) => x.groups));
        console.log(JSON.stringify(found));
    '# $"($DOTFILES)/.github/renovate.json" $"($DOTFILES)/internal/install/pins.go" o+e>| complete
    assert equal $r.exit_code 0
    let found = $r.stdout | from json
    let pins = open --raw $"($DOTFILES)/internal/install/pins.go"
    let pinned = $pins | parse --regex 'const VimPlugVersion = "(?<v>[^"]+)"' | get v
    assert equal ($pinned | length) 1

    let vim = $found | where depName? == "junegunn/vim-plug"
    assert equal ($vim | length) 1
    assert equal ($vim | first | get currentValue) ($pinned | first)
    assert equal ($vim | first | get datasource) "github-tags"
    let vim_commit = $pins | parse --regex 'const VimPlugCommit = "(?<c>[0-9a-f]{40})"' | get c
    assert equal ($vim | first | get currentDigest) ($vim_commit | first)

    let fisher = $found | where depName? == "jorgebucaran/fisher"
    assert equal ($fisher | length) 1
    let fv = $pins | parse --regex 'const FisherVersion = "(?<v>[^"]+)"' | get v | first
    let fc = $pins | parse --regex 'const FisherCommit = "(?<c>[0-9a-f]{40})"' | get c | first
    assert equal ($fisher | first | get currentValue) $fv
    assert equal ($fisher | first | get currentDigest) $fc
    assert equal ($fisher | first | get datasource) "github-tags"
    assert str contains (open --raw $"($DOTFILES)/config/sh/fish_plugins") $"jorgebucaran/fisher@($fv)\n"
}

@test
def "renovate managers for workflows and agent marketplaces match every pin" [] {
    let files = ['.github/workflows/ci.yml' '.github/workflows/generate.yml' 'config/agents/claude/settings.jsonc' 'config/agents/codex/config.toml']
    let r = do {
        cd $DOTFILES
        ^bun -e r#'
            const fs = require("fs");
            const managers = JSON.parse(fs.readFileSync(".github/renovate.json", "utf8")).customManagers;
            const found = process.argv.slice(1).flatMap((file) => {
                const text = fs.readFileSync(file, "utf8");
                return managers.filter((m) => m.managerFilePatterns.includes(file))
                    .flatMap((m) => m.matchStrings)
                    .flatMap((s) => [...text.matchAll(new RegExp(s, "g"))])
                    .map(({groups: g}) => `${g.depName}@${g.currentDigest ?? g.currentValue}`);
            });
            console.log(JSON.stringify(found.sort()));
        '# ...$files o+e>| complete
    }
    assert equal $r.exit_code 0 $r.stdout

    let ci = open --raw $"($DOTFILES)/.github/workflows/ci.yml"
        | parse --regex 'depName=(?<dep>goreleaser/goreleaser)\n\s*version: (?<v>\S+)' | each { $"($in.dep)@($in.v)" }
    let nushell = ['ci.yml' 'generate.yml'] | each {|workflow|
        open --raw $"($DOTFILES)/.github/workflows/($workflow)"
            | parse --regex 'depName=(?<dep>nushell/nushell)\n\s*version: (?<v>\S+)'
            | each { $"($in.dep)@($in.v)" }
    }
    let claude = ^sqlite3 ':memory:' $"SELECT json\(CAST\(readfile\('($DOTFILES)/config/agents/claude/settings.jsonc'\) AS TEXT\)\)"
        | from json | get extraKnownMarketplaces | values | each { $"($in.source.repo)@($in.source.ref)" }
    # A source that is not a GitHub .git URL stays unchanged and fails the comparison.
    let codex = open $"($DOTFILES)/config/agents/codex/config.toml" | get marketplaces | values
        | each { $"($in.source | str replace -r '^https://github\.com/(.+)\.git$' '$1')@($in.ref)" }
    assert equal ($ci | length) 2
    assert equal ($nushell | first | length) 1
    assert equal ($nushell | first) ($nushell | last)
    assert equal ($r.stdout | from json) ($ci | append ($nushell | flatten) | append $claude | append $codex | sort)
}

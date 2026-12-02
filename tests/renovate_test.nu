
use std/assert
use std/testing *

const DOTFILES = (path self | path dirname | path dirname)

@before-each
def setup [] {
    {home: (mktemp -d)}
}

@after-each
def teardown [] {
    rm -rf $in.home
}

@test
def "renovate managers for internal/install/pins.go match the vim-plug and Fisher pins and the Homebrew pin" [] {
    # Nushell regexes lack named groups, so use JavaScript as Renovate does.
    let r = ^bun -e r#'
        const fs = require("fs");
        const [renovate, file] = process.argv.slice(1);
        const text = fs.readFileSync(file, "utf8");
        const managers = JSON.parse(fs.readFileSync(renovate, "utf8")).customManagers
            .filter((m) => m.managerFilePatterns.includes("internal/install/pins.go"));
        const found = managers.flatMap((m) => m.matchStrings)
            .flatMap((s) => [...text.matchAll(new RegExp(s, "g"))].map((x) => x.groups));
        console.log(JSON.stringify({found, managers}));
    '# $"($DOTFILES)/.github/renovate.json" $"($DOTFILES)/internal/install/pins.go" o+e>| complete
    assert equal $r.exit_code 0
    let out = $r.stdout | from json
    let pins = open --raw $"($DOTFILES)/internal/install/pins.go"
    let pinned = $pins | parse --regex 'const VimPlugVersion = "(?<v>[^"]+)"' | get v
    assert equal ($pinned | length) 1

    let vim = $out.found | where depName? == "junegunn/vim-plug"
    assert equal ($vim | length) 1
    assert equal ($vim | first | get currentValue) ($pinned | first)
    assert equal ($vim | first | get datasource) "github-tags"
    let vim_commit = $pins | parse --regex 'const VimPlugCommit = "(?<c>[0-9a-f]{40})"' | get c
    assert equal ($vim | first | get currentDigest) ($vim_commit | first)

    let fisher = $out.found | where depName? == "jorgebucaran/fisher"
    assert equal ($fisher | length) 1
    let fv = $pins | parse --regex 'const FisherVersion = "(?<v>[^"]+)"' | get v | first
    let fc = $pins | parse --regex 'const FisherCommit = "(?<c>[0-9a-f]{40})"' | get c | first
    assert equal ($fisher | first | get currentValue) $fv
    assert equal ($fisher | first | get currentDigest) $fc
    assert equal ($fisher | first | get datasource) "github-tags"

    let brew = $out.managers | where {|m| $m.matchStrings | any {|s| $s | str contains "Homebrew/install" } }
    assert equal ($brew | length) 1
    let m = $brew | first
    assert equal $m.depNameTemplate "Homebrew/install"
    assert equal $m.packageNameTemplate "https://github.com/Homebrew/install"
    assert equal $m.datasourceTemplate "git-refs"
    # The manager's regex must still match the pinned installer URL.
    let hits = $out.found | where {|g| $g.depName? == null and ($g.currentDigest? | default '') =~ '^[0-9a-f]{40}$' }
    assert equal ($hits | length) 1
}

@test
def "renovate manager for ci.yml matches both GoReleaser version pins" [] {
    let r = ^bun -e r#'
        const fs = require("fs");
        const [renovate, file] = process.argv.slice(1);
        const text = fs.readFileSync(file, "utf8");
        const found = JSON.parse(fs.readFileSync(renovate, "utf8")).customManagers
            .filter((m) => m.managerFilePatterns.includes(".github/workflows/ci.yml"))
            .flatMap((m) => m.matchStrings)
            .flatMap((s) => [...text.matchAll(new RegExp(s, "g"))].map((x) => x.groups));
        console.log(JSON.stringify(found));
    '# $"($DOTFILES)/.github/renovate.json" $"($DOTFILES)/.github/workflows/ci.yml" o+e>| complete
    assert equal $r.exit_code 0
    let found = $r.stdout | from json | where depName? == "goreleaser/goreleaser"
    let pins = open --raw $"($DOTFILES)/.github/workflows/ci.yml" | parse --regex 'goreleaser/goreleaser\n\s*version: (?<v>\S+)' | get v
    assert equal ($found | length) 2
    assert equal ($pins | length) 2
    assert equal ($found | get currentValue) $pins
    assert ($found | all {|g| $g.datasource == "github-releases" and $g.currentValue =~ '^v\d+\.\d+\.\d+$' })
}

@test
def "sh/fish_plugins pins the Fisher version that internal/install/pins.go bootstraps" [] {
    let pins = open --raw $"($DOTFILES)/internal/install/pins.go"
    let version = ($pins | parse --regex 'FisherVersion\s*=\s*"(?<v>[^"]+)"' | get v.0)
    let plugins = open --raw $"($DOTFILES)/sh/fish_plugins"
    assert str contains $plugins $"jorgebucaran/fisher@($version)\n"
}

use std/assert
use std/testing *

const DOTFILES = (path self | path dirname | path dirname)

def renovate-matches [file: string]: nothing -> list<record> {
    let r = do {
        cd $DOTFILES
        ^bun -e r#'
            const fs = require("fs");
            const file = process.argv[1];
            const text = fs.readFileSync(file, "utf8");
            const managers = JSON.parse(fs.readFileSync(".github/renovate.json", "utf8")).customManagers;
            const found = managers.filter((m) => m.managerFilePatterns.includes(file))
                .flatMap((m) => m.matchStrings)
                .flatMap((s) => [...text.matchAll(new RegExp(s, "g"))].map((x) => x.groups));
            console.log(JSON.stringify(found));
        '# $file o+e>| complete
    }
    assert equal $r.exit_code 0 $r.stdout
    $r.stdout | from json
}

def expected-pin [repo, ref]: nothing -> record {
    let field = if $ref =~ '^(?:[0-9a-f]{40}|[0-9a-f]{64})$' { 'currentDigest' } else { 'currentValue' }
    {depName: $repo} | insert $field $ref
}

@test
def "renovate managers for fish, vim and nvim match every pin" [] {
    let fields = [depName currentValue currentDigest]
    let fish_file = 'config/sh/fish_plugins'
    let fish_expected = open --raw ($DOTFILES | path join $fish_file) | lines
        | parse '{repo}@{ref}'
        | each {|p| expected-pin $p.repo $p.ref } | select --optional ...$fields | sort
    let fish_actual = renovate-matches $fish_file | select --optional ...$fields | sort
    assert equal $fish_actual $fish_expected $fish_file

    let vim_file = 'config/vim/vimrc'
    let nvim_file = 'config/nvim/init.lua'
    let vim_expected = open --raw ($DOTFILES | path join $vim_file) | parse --regex '\b(?<digest>[0-9a-f]{40})\b' | get digest | sort
    let vim_actual = renovate-matches $vim_file
    assert equal ($vim_actual | get --optional currentDigest | compact | sort) $vim_expected $vim_file
    let vim_plug = $vim_actual | where depName == 'junegunn/vim-plug'
    assert equal ($vim_plug | length) 1
    assert str contains (open --raw ($DOTFILES | path join $vim_file)) $"/junegunn/vim-plug/($vim_plug.0.currentValue)/plug.vim"
    let vim_tags = open --raw ($DOTFILES | path join $vim_file)
        | parse --regex "Plug '(?:https://codeberg\\.org/)?(?<repo>[\\w.-]+/[\\w.-]+)', \\{'tag': '(?<ref>[^']+)'\\}"
        | each {|p| expected-pin $p.repo $p.ref } | select --optional ...$fields | sort
    let vim_tagged = $vim_actual | where depName in ['lifepillar/vim-solarized8' 'vim-airline/vim-airline'] | select --optional ...$fields | sort
    assert equal ($vim_tags | length) 2
    assert equal $vim_tagged $vim_tags $vim_file

    let nvim_expected = open --raw ($DOTFILES | path join $nvim_file)
        | parse --regex 'src = "https://github\.com/(?<repo>[^"]+)",\s*version = "(?<ref>[^"]+)"'
        | each {|p| expected-pin $p.repo $p.ref } | select --optional ...$fields | sort
    let nvim_actual = renovate-matches $nvim_file | select --optional ...$fields | sort
    assert equal $nvim_actual $nvim_expected $nvim_file
}

@test
def "renovate managers for workflows, agent marketplaces and skills match every pin" [] {
    let ci_file = '.github/workflows/ci.yml'
    let claude_file = 'config/agents/claude/settings.jsonc'
    let codex_file = 'config/agents/codex/config.toml'
    let skills_file = 'config/agents/sage.yaml'
    let ci = open --raw ($DOTFILES | path join $ci_file)
        | parse --regex 'depName=(?<depName>goreleaser/goreleaser)\n\s*version: (?<currentValue>\S+)'
    let nushell = open --raw ($DOTFILES | path join $ci_file)
        | parse --regex 'depName=(?<depName>nushell/nushell)\n\s*version: (?<currentValue>\S+)'
    let claude = ^sqlite3 ':memory:' $"SELECT json\(CAST\(readfile\('($DOTFILES)/($claude_file)'\) AS TEXT\)\)"
        | from json | get extraKnownMarketplaces | values | compact
        | each {|m| expected-pin $m.source.repo $m.source.ref }
    let codex = open ($DOTFILES | path join $codex_file) | get marketplaces | values
        | each {|m| {depName: ($m.source | str replace -r '^https://github\.com/(.+)\.git$' '$1'), currentValue: $m.ref} }
    let skills = open ($DOTFILES | path join $skills_file) | get skills
        | each {|s| expected-pin ($s.repo | str replace 'https://github.com/' '') $s.ref }

    assert equal ($ci | length) 2
    assert equal ($nushell | length) 1
    for case in [
        {file: $ci_file, expected: ($ci | append $nushell)}
        {file: $claude_file, expected: $claude}
        {file: $codex_file, expected: $codex}
        {file: $skills_file, expected: $skills}
    ] {
        let fields = [depName currentValue currentDigest]
        let actual = renovate-matches $case.file | select --optional ...$fields | sort
        let expected = $case.expected | select --optional ...$fields | sort
        assert equal $actual $expected $case.file
    }
}

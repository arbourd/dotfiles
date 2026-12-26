use std/assert
use std/testing *

const DOTFILES = (path self | path dirname | path dirname)
const COMMIT = '^(?:[0-9a-f]{40}|[0-9a-f]{64})$'
const RELEASE = '^v?\d+(?:\.\d+)+$'

def read [file: string]: nothing -> string {
    open --raw ($DOTFILES | path join $file)
}

def renovate-config []: nothing -> record {
    read .github/renovate.json | from json
}

# The test renderer supports only {{#if x}}a{{else}}b{{/if}} and {{{x}}}.
def managed [file: string]: string -> list<record> {
    let text = $in
    let r = do {
        cd $DOTFILES
        $text | ^bun -e r#'
            const fs = require("fs");
            const file = process.argv[1];
            const text = fs.readFileSync(0, "utf8");
            const render = (template, groups) => template
                ?.replace(/\{\{#if (\w+)\}\}(.*?)\{\{else\}\}(.*?)\{\{\/if\}\}/g, (_, name, yes, no) => groups[name] ? yes : no)
                .replace(/\{\{\{(\w+)\}\}\}/g, (_, name) => groups[name]);
            const { customManagers } = JSON.parse(fs.readFileSync(".github/renovate.json", "utf8"));
            const found = [];
            for (const manager of customManagers) {
                if (!manager.managerFilePatterns.includes(file)) continue;
                for (const pattern of manager.matchStrings) {
                    for (const { groups } of text.matchAll(new RegExp(pattern, "g"))) {
                        found.push({
                            repo: groups.depName,
                            ref: groups.currentDigest ?? groups.currentValue,
                            datasource: groups.datasource ?? render(manager.datasourceTemplate, groups),
                            value: render(manager.currentValueTemplate, groups) ?? groups.currentValue,
                            registry: manager.registryUrlTemplate ?? "",
                        });
                    }
                }
            }
            console.log(JSON.stringify(found));
        '# $file | complete
    }
    assert equal $r.exit_code 0 $r.stderr
    $r.stdout | from json
}

def github-pin [repo: string, ref: string, branch: string]: nothing -> record {
    if $ref =~ $COMMIT {
        {repo: $repo, ref: $ref, datasource: github-digest, value: $branch, registry: ''}
    } else {
        {repo: $repo, ref: $ref, datasource: github-tags, value: $ref, registry: ''}
    }
}

def assert-pins [file: string, branch: string, pins: list<record>] {
    assert ($pins | is-not-empty) $"no pins found in ($file)"
    for pin in $pins {
        assert ($pin.ref =~ $COMMIT or $pin.ref =~ $RELEASE) $"($pin.repo) follows ($pin.ref), not a release or commit"
    }
    let text = read $file
    let expected = $pins | each {|p| github-pin $p.repo $p.ref $branch }
    assert equal ($text | managed $file | sort) ($expected | sort) $file

    let sha1 = '' | fill --width 40 --character a
    let sha256 = '' | fill --width 64 --character b
    # Replace longer refs first so a shorter version cannot replace their prefix.
    let refs = $pins.ref | uniq | sort-by --reverse { str length }
    # The second and third refs look like commits but are tags.
    for ref in ['v9.8.7' $"($sha1)-rc1" $"($sha1)a" $sha1 $sha256] {
        let changed = $refs | reduce --fold $text {|old, acc| $acc | str replace --all $old $ref }
        let expected = $pins | each {|p| github-pin $p.repo $ref $branch }
        assert equal ($changed | managed $file | sort) ($expected | sort) $"($file) with ($ref)"
    }
}

@test
def "renovate tracks every fish plugin" [] {
    let file = 'config/sh/fish_plugins'
    assert-pins $file main (read $file | lines | parse '{repo}@{ref}')
    assert equal (read $file | managed $file | length) (read $file | lines | length) 'unpinned plugin'
}

@test
def "renovate tracks every Vim plugin" [] {
    let file = 'config/vim/vimrc'
    let vimrc = read $file
    # A nondefault branch makes an ignored override visible.
    for text in [$vimrc ($vimrc | str replace "'branch': 'master'" "'branch': 'other'")] {
        let plugs = $text | lines | where $it starts-with 'Plug '
        let plugins = $plugs
            | parse --regex "^Plug '(?<repo>[^']+)', \\{(?:'branch': '(?<branch>[^']+)', )?'(?:tag|commit)': '(?<ref>[^']+)'\\}"
        assert equal ($plugins | length) ($plugs | length) 'unpinned plugin'
        let vim_plug = $text
            | parse --regex 'githubusercontent\.com/(?<repo>junegunn/vim-plug)/(?<ref>[^/]+)/plug\.vim'
        assert equal ($vim_plug | length) 1

        let expected = $plugins | append $vim_plug | each {|p|
            assert ($p.ref =~ $COMMIT or $p.ref =~ $RELEASE) $"($p.repo) follows ($p.ref), not a release or commit"
            if $p.repo starts-with 'https://codeberg.org/' {
                let repo = $p.repo | str replace 'https://codeberg.org/' ''
                {repo: $repo, ref: $p.ref, datasource: forgejo-tags, value: $p.ref, registry: 'https://codeberg.org'}
            } else {
                let branch = $p.branch? | default --empty master
                github-pin $p.repo $p.ref $branch
            }
        }
        assert equal ($text | managed $file | sort) ($expected | sort)
    }
}

@test
def "renovate tracks every Neovim plugin" [] {
    let file = 'config/nvim/init.lua'
    let text = read $file
    let pins = $text | parse --regex 'src = "https://github\.com/(?<repo>[^"]+)",\s*version = "(?<ref>[^"]+)"'
    assert equal ($pins | length) ($text | parse --regex '(?<src>\bsrc = )' | length) 'unpinned plugin'
    assert-pins $file master $pins
}

@test
def "renovate tracks every Claude marketplace" [] {
    let file = 'config/agents/claude/settings.jsonc'
    let pins = ^sqlite3 ':memory:' $"SELECT json\(CAST\(readfile\('($DOTFILES)/($file)'\) AS TEXT\)\)"
        | from json | get extraKnownMarketplaces | values | compact | get source | select repo ref
    assert-pins $file main $pins
}

@test
def "renovate tracks every Codex marketplace" [] {
    let file = 'config/agents/codex/config.toml'
    let pins = read $file | from toml | get marketplaces | values
        | each {|m| {repo: ($m.source | str replace --regex '^https://github\.com/(.+)\.git$' '$1'), ref: $m.ref} }
    assert-pins $file main $pins
}

@test
def "renovate tracks every Sage skill" [] {
    let file = 'config/agents/sage.yaml'
    let pins = read $file | from yaml | get skills
        | each {|s| {repo: ($s.repo | str replace 'https://github.com/' ''), ref: $s.ref} }
    assert-pins $file main $pins
}

@test
def "renovate tracks every annotated workflow tool" [] {
    for path in (glob ($DOTFILES | path join '.github/workflows/*.yml')) {
        let file = $path | path relative-to $DOTFILES
        let text = read $file
        let annotations = $text | parse --regex '# renovate: datasource=(?<datasource>\S+) depName=(?<repo>\S+)'
        assert equal ($text | managed $file | select datasource repo) $annotations $file
    }
}

@test
def "renovate patterns are all in use" [] {
    let config = renovate-config
    for manager in $config.customManagers {
        let texts = $manager.managerFilePatterns | each {|file| read $file }
        for pattern in $manager.matchStrings {
            let regex = $pattern | str replace --all '(?<' '(?P<'
            assert ($texts | any {|text| $text =~ $regex }) $"no pin matches ($pattern)"
        }
    }
    for pattern in ($config.packageRules | get --optional matchFileNames | compact | flatten) {
        assert (glob ($DOTFILES | path join $pattern) | is-not-empty) $"no file matches ($pattern)"
    }
}

# Tests for the homebrew-drift skill's compare.nu, run with:
#   tests/run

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

def brew-fixture [home: string]: nothing -> string {
    let skill = $"($home)/repo/.agents/skills/homebrew-drift/scripts"
    mkdir $skill $"($home)/bin"
    cp $"($DOTFILES)/.agents/skills/homebrew-drift/scripts/compare.nu" $skill
    $"($home)/bin/brew"
}

def _compare_setup [h: string, formula: string, cask: string, leaves: string, info: record] {
    let brew = brew-fixture $h
    $"($formula)\n" | save $"($h)/formula"
    $"($cask)\n" | save $"($h)/cask"
    $"($leaves)\n" | save $"($h)/leaves"
    $info | to json | save $"($h)/info.json"
    $info.casks | get full_token | str join "\n" | save $"($h)/list-cask"
    r##'#!/bin/sh
d="$FAKE_HOME"
case "$1 $2" in
    "bundle list") case "$3" in --formula) cat "$d/formula" ;; --cask) cat "$d/cask" ;; esac ;;
    "leaves --installed-on-request") cat "$d/leaves" ;;
    "list --cask") cat "$d/list-cask" ;;
    "info --json=v2") cat "$d/info.json" ;;
    *) echo "unexpected: $*" >&2; exit 1 ;;
esac
'## | save $brew
    ^chmod +x $brew
}

def _compare [ctx: record]: nothing -> record {
    let h = $ctx.home
    let r = ^env $"FAKE_HOME=($h)" $"BREW=($h)/bin/brew" nu $"($h)/repo/.agents/skills/homebrew-drift/scripts/compare.nu" o+e>| complete
    {status: $r.exit_code, output: $r.stdout}
}

# _report <output> returns the report lines after the Brewfile header.
def _report [output: string]: nothing -> list<string> {
    $output | lines | skip 2
}

@test
def "homebrew-drift compare.nu reports installed-but-unlisted and listed-but-missing, formulae and casks" [] {
    let c = $in
    _compare_setup $c.home "git\nwget" "slack\nfirefox" "git\njq\narbourd/tap/awman" {
        formulae: [
            [name full_name aliases oldnames];
            [git git [] []]
            [jq jq [] []]
            [awman arbourd/tap/awman [] []]
            [libfoo libfoo [] []]
        ]
        casks: [
            [token full_token old_tokens];
            [slack slack []]
            [vlc vlc []]
        ]
    }

    let r = _compare $c
    assert equal $r.status 0
    assert equal (_report $r.output) [
        '## Not in Brewfile' 'formula jq' 'formula arbourd/tap/awman' 'cask vlc'
        '' '## Not installed' 'formula wget' 'cask firefox'
    ]
}

@test
def "homebrew-drift compare.nu matches tap-qualified names, aliases, and old names" [] {
    let c = $in
    _compare_setup $c.home "arbourd/tap/go\nkubectl\nexa" iterm "go\nkubernetes-cli\neza" {
        formulae: [
            [name full_name aliases oldnames];
            [go go [] []]
            [kubernetes-cli kubernetes-cli [kubectl] []]
            [eza eza [] [exa]]
        ]
        casks: [{token: iterm2, full_token: iterm2, old_tokens: [iterm]}]
    }

    let r = _compare $c
    assert equal $r.status 0
    assert equal (_report $r.output) ['## Not in Brewfile' '(none)' '' '## Not installed' '(none)']
}

@test
def "homebrew-drift compare.nu errors when brew fails or cannot start" [] {
    let c = $in
    let brew = brew-fixture $c.home
    "#!/bin/sh\necho boom >&2\nexit 1\n" | save $brew
    ^chmod +x $brew

    let r = _compare $c
    assert equal $r.status 1
    assert str contains $r.output boom
    assert not ($r.output | str contains '## Not in Brewfile')

    rm $brew

    let r = _compare $c
    assert equal $r.status 1
    assert str contains $r.output $"($c.home)/bin/brew"
}

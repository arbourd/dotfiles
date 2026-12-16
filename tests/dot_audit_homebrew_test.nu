use std/assert
use std/testing *
use dot_audit.nu [copy-scripts SCRIPTS]

@before-each
def setup [] {
    {home: (mktemp -d -t homebrew-audit.XXXXXX)}
}

@after-each
def teardown [] {
    rm -rf $in.home
}

def brew-fixture [home: string]: nothing -> string {
    copy-scripts ($home | path join repo) | ignore
    mkdir ($home | path join bin)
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
    let script = $h | path join repo $SCRIPTS homebrew.nu
    let r = with-env {FAKE_HOME: $h, BREW: ($h | path join bin brew)} {
        ^nu -n $script o+e>| complete
    }
    {status: $r.exit_code, output: $r.stdout}
}

def _report [output: string]: nothing -> list<string> {
    # Skip the temporary Brewfile path and the blank line.
    $output | lines | skip 2
}

@test
def "dot-audit homebrew reports missing and unlisted formulae and casks" [] {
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
    assert equal $r.status 0 $r.output
    assert equal (_report $r.output) [
        '## Not in Brewfile' 'formula jq' 'formula arbourd/tap/awman' 'cask vlc'
        '' '## Not installed' 'formula wget' 'cask firefox'
    ]
}

@test
def "dot-audit homebrew matches tap-qualified names, aliases, and old names" [] {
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
    assert equal $r.status 0 $r.output
    assert equal (_report $r.output) ['## Not in Brewfile' '(none)' '' '## Not installed' '(none)']
}

@test
def "dot-audit homebrew errors when brew fails or cannot start" [] {
    let c = $in
    let brew = brew-fixture $c.home
    "#!/bin/sh\necho boom >&2\nexit 1\n" | save $brew
    ^chmod +x $brew

    let r = _compare $c
    assert equal $r.status 1 $r.output
    assert str contains $r.output boom
    assert not ($r.output | str contains '## Not in Brewfile')

    rm $brew

    let r = _compare $c
    assert equal $r.status 1 $r.output
    assert str contains $r.output $"($c.home)/bin/brew"
}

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

# _compare_setup <ctx> <Brewfile-bundle-list-formula> <cask> <leaves> <installed-formula> <installed-cask> lays out a fake repo
# and a fake brew answering from the given newline-separated lists. Its `info --installed` makes kubectl an alias of kubernetes-cli,
# exa an old name of eza, and iterm an old token of iterm2.
def _compare_setup [ctx: record, formula: string, cask: string, leaves: string, list_formula: string, list_cask: string] {
    let h = $ctx.home
    let skill = $"($h)/repo/.agents/skills/homebrew-drift/scripts"
    mkdir $skill $"($h)/bin"
    cp $"($DOTFILES)/.agents/skills/homebrew-drift/scripts/compare.nu" $skill
    $"($formula)\n" | save $"($h)/formula"
    $"($cask)\n" | save $"($h)/cask"
    $"($leaves)\n" | save $"($h)/leaves"
    $"($list_formula)\n" | save $"($h)/list-formula"
    $"($list_cask)\n" | save $"($h)/list-cask"
    r##'#!/bin/sh
d="$FAKE_HOME"
case "$1 $2" in
    "bundle list") case "$3" in --formula) cat "$d/formula" ;; --cask) cat "$d/cask" ;; esac ;;
    "leaves --installed-on-request") cat "$d/leaves" ;;
    "list --cask") cat "$d/list-cask" ;;
    "info --json=v2")
        printf '{"formulae":['; sep=; while read -r n; do
            [ -n "$n" ] || continue
            case "$n" in kubernetes-cli) al='"kubectl"' ;; *) al= ;; esac
            case "$n" in eza) on='"exa"' ;; *) on= ;; esac
            printf '%s{"name":"%s","full_name":"%s","aliases":[%s],"oldnames":[%s]}' "$sep" "${n##*/}" "$n" "$al" "$on"; sep=,
        done < "$d/list-formula"
        printf '],"casks":['; sep=; while read -r n; do
            [ -n "$n" ] || continue
            case "$n" in iterm2) ot='"iterm"' ;; *) ot= ;; esac
            printf '%s{"token":"%s","full_token":"%s","old_tokens":[%s]}' "$sep" "${n##*/}" "$n" "$ot"; sep=,
        done < "$d/list-cask"
        printf ']}' ;;
    *) echo "unexpected: $*" >&2; exit 1 ;;
esac
'## | save -f $"($h)/bin/brew"
    ^chmod +x $"($h)/bin/brew"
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
    _compare_setup $c "git\nwget" "slack\nfirefox" "git\njq\narbourd/tap/awman" "git\njq\nawman\nlibfoo" "slack\nvlc"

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
    _compare_setup $c "arbourd/tap/go\nkubectl\nexa" 'iterm' "go\nkubernetes-cli\neza" "go\nkubernetes-cli\neza" 'iterm2'

    let r = _compare $c
    assert equal $r.status 0
    assert equal (_report $r.output) ['## Not in Brewfile' '(none)' '' '## Not installed' '(none)']
}

@test
def "homebrew-drift compare.nu errors when brew fails" [] {
    let c = $in
    _compare_setup $c 'git' 'slack' 'git' 'git' 'slack'
    "#!/bin/sh\necho boom >&2\nexit 1\n" | save -f $"($c.home)/bin/brew"

    let r = _compare $c
    assert equal $r.status 1
    assert str contains $r.output boom
    assert not ($r.output | str contains '## Not in Brewfile')
}

@test
def "homebrew-drift compare.nu names the brew binary when it cannot start" [] {
    let c = $in
    _compare_setup $c 'git' 'slack' 'git' 'git' 'slack'
    rm $"($c.home)/bin/brew"

    let r = _compare $c
    assert equal $r.status 1
    assert str contains $r.output $"($c.home)/bin/brew"
}

# Run these tests with tests/run.

use std/assert
use std/testing *

const DOTFILES = path self | path dirname | path dirname
const SCRIPT = $DOTFILES | path join '.agents/skills/rex-settings-audit/scripts/compare.nu'

@before-each
def setup [] {
    {home: (mktemp -d -t rex-audit-test.XXXXXX)}
}

@after-each
def teardown [] {
    rm -rf $in.home
}

# Runs compare.nu on a repo script and a live plist dict body in a scratch home.
def _compare [home: path, repo: string, dict: string]: nothing -> record {
    let repo_file = $home | path join 'defaults.sh'
    let plist_file = $home | path join 'live.plist'
    $"#!/bin/sh\n($repo)\n" | save -f $repo_file
    let plist = $'<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
($dict)
</dict>
</plist>
'
    $plist | save -f $plist_file
    let result = ^nu -n $SCRIPT --repo $repo_file --plist $plist_file o+e>| complete
    {status: $result.exit_code, output: ($result.stdout | str trim)}
}

@test
def "rex-settings-audit compare.nu reports unapplied values, live drift, and missing defaults" [] {
    let home = $in.home
    let repo = [
        '# Default: system'
        'defaults write com.superlogical.rex Workspace.appearance -string "dark"'
        '# Default: false'
        'defaults write com.superlogical.rex Workspace.tabsFill -bool true'
        'defaults write com.superlogical.rex Workspace.size -int 3'
        '# Default: Menlo'
        'defaults write com.superlogical.rex Workspace.font -string "Source Code Pro"'
    ] | str join "\n"
    let dict = [
        '<key>Workspace.appearance</key><string>dark</string>'
        '<key>Workspace.tabsFill</key><false/>'
        '<key>Workspace.font</key><string>Source Code Pro</string>'
        '<key>Workspace.width</key><real>215</real>'
        '<key>Workspace.blob</key><data>AAAA</data>'
        '<key>rex.origins</key><array><string>https://e.x</string></array>'
        '<key>SUHasLaunchedBefore</key><true/>'
        '<key>NSWindow Frame Workspace</key><string>0 0 1 1</string>'
        '<key>Workspace.lastFocusedSession</key><data>AAAA</data>'
    ] | str join "\n"
    let result = _compare $home $repo $dict
    assert equal $result.status 0
    assert equal $result.output ([
        '# Unapplied: in config/rex/defaults.sh, not yet in the live domain'
        'Workspace.tabsFill ours=true live=false'
        'Workspace.size ours=3 live=unset'
        ''
        '# Live drift: set in the live domain, not in config/rex/defaults.sh'
        'Workspace.blob live="<data, 4 base64 chars>"'
        'Workspace.width live=215.0'
        'rex.origins live=["https://e.x"]'
        ''
        '# Missing defaults: repo keys without a `# Default:` comment above them'
        'Workspace.size line=6'
    ] | str join "\n")
}

@test
def "rex-settings-audit compare.nu fails with one line on an unsupported type" [] {
    let result = _compare $in.home 'defaults write com.superlogical.rex Workspace.x -dict a b' ''
    assert equal $result.status 1
    assert str contains $result.output 'compare.nu: '
    assert str contains $result.output 'unsupported type -dict'
}

@test
def "rex-settings-audit compare.nu passes on the repo defaults script" [] {
    let home = $in.home
    let repo = open --raw ($DOTFILES | path join 'config/rex/defaults.sh')
    let result = _compare $home $repo ''
    assert equal $result.status 0
    assert str contains $result.output ' live=unset'
    assert not ($result.output | str contains 'line=')
}

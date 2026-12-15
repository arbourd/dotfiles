use std/assert
use std/testing *

const SCRIPT = (path self | path dirname | path dirname | path join .agents skills release scripts release.nu)

@before-each
def setup [] {
    {home: (mktemp -d -t release-test.XXXXXX)}
}

@after-each
def teardown [] {
    rm -rf $in.home
}

def release-fixture [home: string] {
    let repo = $home | path join repo
    let origin = $home | path join origin.git
    let scripts = $repo | path join .agents skills release scripts
    let gh = $home | path join gh
    let notes = $home | path join notes.md

    mkdir $scripts
    cp $SCRIPT $scripts
    ^git init -q --bare $origin
    do {
        cd $repo
        ^git init -q -b main
        ^git config user.name Human
        ^git config user.email h@example.com
        ^git config commit.gpgsign false
        ^git config core.hooksPath /dev/null
        ^git config $"url.($origin).insteadOf" git@github.com:arbourd/dotfiles.git
        ^git remote add origin git@github.com:arbourd/dotfiles.git
        ^git add .agents/skills/release/scripts/release.nu
        ^git commit -qm "Previous release"
        ^git tag v0.1.10
        ^git -c user.name="renovate[bot]" commit --allow-empty -qm "Update dependency (#7)"
        ^git commit --allow-empty -qm "Fix startup"
        ^git push -q origin main --tags
    }

    r##'#!/bin/sh
for last do :; done
[ "$last" = arbourd/dotfiles ] || exit 1
case "$1 $2" in
    "release view") cat "$RELEASE_FIXTURE/latest" ;;
    "release list") cat "$RELEASE_FIXTURE/drafts" ;;
    "release create")
        printf '%s\n' "$@" > "$RELEASE_FIXTURE/gh-args"
        echo https://example.test/release ;;
    *) exit 1 ;;
esac
'## | save $gh
    ^chmod +x $gh
    "v0.1.10\n" | save ($home | path join latest)
    "" | save ($home | path join drafts)
    "## Fixed\n- Startup\n" | save $notes
    let head = ^git -C $repo rev-parse HEAD | str trim
    {home: $home, repo: $repo, origin: $origin, script: ($scripts | path join release.nu), gh: $gh, notes: $notes, head: $head}
}

def release [fixture: record, ...args: string] {
    with-env {RELEASE_FIXTURE: $fixture.home, RELEASE_GH: $fixture.gh} {
        ^nu -n $fixture.script ...$args | complete
    }
}

def assert-create-refused [fixture: record, version: string, sha: string, message: string] {
    let result = release $fixture create $version $fixture.notes $sha
    assert equal $result.exit_code 1
    assert str contains $result.stderr $message
    assert not ($fixture.home | path join gh-args | path exists)
}

@test
def "release plan gives the next version and commits since the latest release" [] {
    let fixture = release-fixture $in.home
    let result = release $fixture plan minor
    assert equal $result.exit_code 0 $result.stderr
    let plan = $result.stdout | from json
    assert equal [$plan.current $plan.next $plan.sha] [v0.1.10 v0.2.0 $fixture.head]
    assert equal ($plan.commits | select author subject pr) [
        {author: Human, subject: "Fix startup", pr: null}
        {author: "renovate[bot]", subject: "Update dependency (#7)", pr: 7}
    ]

    assert equal ((release $fixture plan major).stdout | from json | get next) v1.0.0
    assert equal ((release $fixture plan patch).stdout | from json | get next) v0.1.11
}

@test
def "release plan refuses an empty release" [] {
    let fixture = release-fixture $in.home
    ^git -C $fixture.origin tag v0.1.11 $fixture.head
    "v0.1.11\n" | save -f ($fixture.home | path join latest)

    let result = release $fixture plan patch
    assert equal $result.exit_code 1
    assert str contains $result.stderr "no commits since v0.1.11"
}

@test
def "release create passes the planned commit and notes to GitHub as a draft" [] {
    let fixture = release-fixture $in.home
    ^git -C $fixture.origin tag other/v0.2.0 $fixture.head

    let result = release $fixture create v0.2.0 $fixture.notes ($fixture.head | str substring 0..<7)
    assert equal $result.exit_code 0 $result.stderr
    assert equal ($result.stdout | str trim) https://example.test/release
    assert equal (open --raw ($fixture.home | path join gh-args) | lines) [
        release create v0.2.0 --draft --target $fixture.head --title v0.2.0
        --notes-file ($fixture.notes | path expand) --repo arbourd/dotfiles
    ]
}

@test
def "release create requires the planned commit on clean main in sync with origin" [] {
    let fixture = release-fixture $in.home
    ^git -C $fixture.repo checkout -qb feature
    assert-create-refused $fixture v0.2.0 $fixture.head "not on main"

    ^git -C $fixture.repo checkout -q main
    ^git -C $fixture.repo commit --allow-empty -qm "Advance main"
    let head = ^git -C $fixture.repo rev-parse HEAD | str trim
    assert-create-refused $fixture v0.2.0 $fixture.head "rerun plan"
    assert-create-refused $fixture v0.2.0 $head "not in sync"

    "dirty" | save ($fixture.repo | path join untracked)
    assert-create-refused $fixture v0.2.0 $head "dirty"
}

@test
def "release create refuses when origin advances after planning" [] {
    let fixture = release-fixture $in.home
    let result = release $fixture plan minor
    assert equal $result.exit_code 0 $result.stderr
    let plan = $result.stdout | from json

    let other = $fixture.home | path join other
    ^git clone -q $fixture.origin $other --branch main
    ^git -C $other -c user.name=Human -c user.email=h@example.com -c commit.gpgsign=false -c core.hooksPath=/dev/null commit --allow-empty -qm "Advance origin"
    ^git -C $other push -q origin main

    assert-create-refused $fixture $plan.next $plan.sha "not in sync"
}

@test
def "release create refuses an existing draft or tag" [] {
    let fixture = release-fixture $in.home
    "v0.2.0\n" | save -f ($fixture.home | path join drafts)
    assert-create-refused $fixture v0.2.0 $fixture.head "release or draft"

    ^git -C $fixture.repo tag v0.2.0
    assert-create-refused $fixture v0.2.0 $fixture.head "tag v0.2.0 already exists"

    ^git -C $fixture.origin tag v0.1.11 $fixture.head
    assert-create-refused $fixture v0.1.11 $fixture.head "already exists on origin"
}

@test
def "release create requires a valid next version and nonempty notes" [] {
    let fixture = release-fixture $in.home
    assert-create-refused $fixture v0.02.0 $fixture.head "must look like v1.2.3"
    assert-create-refused $fixture v0.3.0 $fixture.head "is not a major, minor or patch bump"
    assert-create-refused $fixture v0.2.0 HEAD "must be a commit hash"

    "\n" | save -f $fixture.notes
    assert-create-refused $fixture v0.2.0 $fixture.head "notes file is empty"
}

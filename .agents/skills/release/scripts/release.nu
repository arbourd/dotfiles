#!/usr/bin/env nu

# Plans a release and scaffolds a draft GitHub release for this repo.
#   nu .agents/skills/release/scripts/release.nu plan <major|minor|patch>        (fetches tags; changes nothing else)
#   nu .agents/skills/release/scripts/release.nu create <vX.Y.Z> <notes-file> <sha>    (creates a draft GitHub release)
# RELEASE_GIT and RELEASE_GH override the binaries, for tests.

const ROOT = path self | path dirname | path dirname | path dirname | path dirname | path dirname

const BUMPS = [major minor patch]

def fail [msg: string] { error make --unspanned {msg: $msg} }

def --wrapped run-in-repo [--allow-failure, bin: string, ...args: string] {
    let result = do { cd $ROOT; ^$bin ...$args } | complete
    if $result.exit_code != 0 and not $allow_failure {
        fail $"($bin) ($args | str join ' '): ($result.stderr | str trim)"
    }
    $result.stdout | str trim
}

def --wrapped repo-git [--allow-failure, ...args: string] {
    run-in-repo --allow-failure=$allow_failure ($env.RELEASE_GIT? | default git) ...$args
}

def --wrapped gh-release [repo: string, ...args: string] {
    run-in-repo ($env.RELEASE_GH? | default gh) release ...$args --repo $repo
}

# GitHub must target the same repository as the Git checks.
def gh-repo [] {
    let url = repo-git config --get remote.origin.url
    let repo = $url | parse -r '[:/](?<repo>[^/:]+/[^/]+?)(?:\.git)?/?$' | get 0?.repo?
    if $repo == null { fail $"can't read owner/repo from origin ($url)" }
    $repo
}

def version-parts [tag: string] {
    let parts = $tag | parse -r '^v(?<major>0|[1-9]\d*)\.(?<minor>0|[1-9]\d*)\.(?<patch>0|[1-9]\d*)$' | get 0?
    if $parts == null { return null }
    $parts | into int major minor patch
}

def latest-release [repo: string] {
    let tag = gh-release $repo view --json tagName --jq .tagName
    let version = version-parts $tag
    if $version == null { fail $"latest release ($tag) is not vX.Y.Z" }
    {tag: $tag, version: $version}
}

def bump [version: record, kind: string] {
    let major = $version.major
    let minor = $version.minor
    let patch = $version.patch
    match $kind {
        major => $"v($major + 1).0.0"
        minor => $"v($major).($minor + 1).0"
        patch => $"v($major).($minor).($patch + 1)"
    }
}

def "main plan" [kind: string] {
    if $kind not-in $BUMPS { fail "bump must be major, minor or patch" }
    # The release tag is created on GitHub, so the log range needs it fetched.
    repo-git fetch --tags origin
    let release = latest-release (gh-repo)
    let current = $release.tag
    let next = bump $release.version $kind
    let sha = repo-git rev-parse HEAD
    let commits = repo-git log $"($current)..($sha)" --first-parent "--format=%h%x1f%an%x1f%s"
        | lines
        | split column (char --integer 0x1f) sha author subject
        | each {|commit|
            let pr = $commit.subject | parse -r '\(#(?<n>\d+)\)$' | get 0?.n?
            $commit | insert pr ($pr | if $in != null { into int })
        }
    if ($commits | is-empty) { fail $"no commits since ($current)" }
    {current: $current, next: $next, sha: $sha, commits: $commits} | to json
}

def "main create" [version: string, notes_file: path, sha: string] {
    if (version-parts $version) == null { fail "version must look like v1.2.3" }
    if (open --raw $notes_file | str trim | is-empty) { fail "notes file is empty" }
    if $sha !~ '^[0-9a-f]{7,40}$' { fail "sha must be a commit hash" }

    if (repo-git rev-parse --abbrev-ref HEAD) != main { fail "not on main" }
    if (repo-git status --porcelain) != "" { fail "working tree is dirty" }
    repo-git fetch origin main
    let head = repo-git rev-parse HEAD
    # Expand a short sha; an unknown one resolves to nothing and fails the comparison.
    let planned = repo-git --allow-failure rev-parse --verify --quiet $"($sha)^{commit}"
    if $head != $planned { fail $"HEAD is ($head), not the planned ($sha); rerun plan" }
    if $head != (repo-git rev-parse origin/main) { fail "main is not in sync with origin/main" }
    if (repo-git tag --list $version) != "" { fail $"tag ($version) already exists" }
    if (repo-git ls-remote --tags origin $"refs/tags/($version)") != "" { fail $"tag ($version) already exists on origin" }

    let repo = gh-repo
    let release = latest-release $repo
    if $version not-in ($BUMPS | each {|kind| bump $release.version $kind }) {
        fail $"($version) is not a major, minor or patch bump of ($release.tag)"
    }

    # A draft has no tag, so the tag checks above can't see an earlier draft of this version.
    let releases = gh-release $repo list --limit 1000 --json tagName --jq '.[].tagName' | lines
    if $version in $releases { fail $"a release or draft for ($version) already exists" }

    gh-release $repo create $version --draft --target $head --title $version --notes-file ($notes_file | path expand)
}

def main [] {
    fail "usage: release.nu plan <major|minor|patch> | create <vX.Y.Z> <notes-file> <sha>"
}

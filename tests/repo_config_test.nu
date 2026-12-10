use std/assert
use std/testing *

const DOTFILES = (path self | path dirname | path dirname)

# jsonc-query evaluates expr with j bound to the file's JSONC, parsed by sqlite.
def jsonc-query [file: string, expr: string]: nothing -> string {
    ^sqlite3 ':memory:' (["WITH f(j) AS (SELECT json(CAST(readfile('" $file "') AS TEXT))) SELECT " $expr " FROM f"] | str join)
}

@test
def "repo claude settings.jsonc has no hooks key" [] {
    assert equal (jsonc-query $"($DOTFILES)/agents/claude/settings.jsonc" "json_type(j, '$.hooks') IS NULL") "1"
}

@test
def ".claude/skills links to the repo skills" [] {
    assert equal ($"($DOTFILES)/.claude/skills/homebrew-drift/SKILL.md" | path type) file
}

@test
def "vendored skills are pinned and present in agents/skills" [] {
    let skills = open $"($DOTFILES)/agents/skills.json" | get skills
    # A commit pin is immutable; a branch or tag in its place would drift silently.
    let unpinned = $skills | values | get source | where not ($it =~ '@(?:[0-9a-f]{40}|[0-9a-f]{64})$')
    assert equal $unpinned []

    # Skills absent from skills.json are local and maintained here.
    for name in ($skills | columns) {
        assert ($"($DOTFILES)/agents/skills/($name)/SKILL.md" | path exists) $"($name) not vendored"
    }
}

use std/assert
use std/testing *

const DOTFILES = (path self | path dirname | path dirname)

# jsonc-query evaluates expr with j bound to the file's JSONC, parsed by sqlite.
def jsonc-query [file: string, expr: string]: nothing -> string {
    ^sqlite3 ':memory:' (["WITH f(j) AS (SELECT json(CAST(readfile('" $file "') AS TEXT))) SELECT " $expr " FROM f"] | str join)
}

@test
def "repo claude settings.jsonc has no hooks key" [] {
    assert equal (jsonc-query $"($DOTFILES)/config/agents/claude/settings.jsonc" "json_type(j, '$.hooks') IS NULL") "1"
}

@test
def ".claude/skills links to the repo skills" [] {
    assert equal ($"($DOTFILES)/.claude/skills" | path type) symlink
    assert equal (^readlink $"($DOTFILES)/.claude/skills") ../.agents/skills
}

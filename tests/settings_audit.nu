const DOTFILES = path self | path dirname | path dirname
const SKILLS = '.agents/skills'

export def audit-checkout [home: string, app: string]: nothing -> string {
    let repo = $home | path join repo
    let skill = $"($app)-settings-audit"
    let skills = $repo | path join $SKILLS
    mkdir $skills ($repo | path join config agents $app) ($home | path join $".($app)")
    cp -r ($DOTFILES | path join $SKILLS $skill) $skills
    cp ($DOTFILES | path join $SKILLS settings-audit.nu) $skills
    for entry in [go.mod go.sum cmd internal embed.go] {
        ^ln -s ($DOTFILES | path join $entry) ($repo | path join $entry)
    }
    # go:embed rejects symlinks, so copy the embedded files.
    let embedded = do { cd $DOTFILES; ^go list -json . | from json | get EmbedFiles }
    for entry in $embedded {
        let dest = $repo | path join $entry
        mkdir ($dest | path dirname)
        cp ($DOTFILES | path join $entry) $dest
    }
    $skills | path join $skill scripts compare.nu
}

export def run-audit [home: string, script: string]: nothing -> record {
    # Keep Go's caches outside the scratch HOME.
    let cache = ^go env -json GOCACHE GOMODCACHE | from json
    with-env ($cache | insert HOME $home) {
        ^nu -n $script o+e>| complete
    }
}

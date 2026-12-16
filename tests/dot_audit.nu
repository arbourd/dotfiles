const DOTFILES = path self | path dirname | path dirname
export const SCRIPTS = '.agents/skills/dot-audit/scripts'

export def copy-scripts [repo: string]: nothing -> string {
    let scripts = $repo | path join $SCRIPTS
    mkdir ($scripts | path dirname)
    cp -r ($DOTFILES | path join $SCRIPTS) ($scripts | path dirname)
    $scripts
}

export def audit-checkout [home: string, app: string]: nothing -> string {
    let repo = $home | path join repo
    let scripts = copy-scripts $repo
    mkdir ($repo | path join config agents $app) ($home | path join $".($app)")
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
    $scripts | path join $"($app).nu"
}

export def run-audit [home: string, script: string]: nothing -> record {
    # Keep Go's caches outside the scratch HOME.
    let cache = ^go env -json GOCACHE GOMODCACHE | from json
    with-env ($cache | insert HOME $home) {
        ^nu -n $script o+e>| complete
    }
}

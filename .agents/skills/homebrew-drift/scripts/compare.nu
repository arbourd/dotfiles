#!/usr/bin/env nu

# Compare config/homebrew/Brewfile with installed formulae and casks.

const ROOT = path self | path dirname | path join ../../../.. | path expand
const BREWFILE = $ROOT | path join config homebrew Brewfile
const BREW_ENV = {
    HOMEBREW_NO_AUTO_UPDATE: '1'
    HOMEBREW_NO_ENV_HINTS: '1'
    HOMEBREW_BUNDLE_NO_LOCK: '1'
}

def fail [message: string] {
    print -e $"compare.nu: ($message)"
    exit 1
}

def brew [...args: string]: nothing -> string {
    let binary = $env.BREW? | default -e 'brew'
    let arguments = $args | str join ' '
    let result = try {
        "" | run-external $binary ...$args | complete
    } catch {|error| fail $"brew ($arguments): ($error.msg): ($binary)" }

    if $result.exit_code != 0 {
        let message = $result.stderr | str trim | default -e $"Command failed: ($binary) ($arguments)"
        fail $"brew ($arguments): ($message)"
    }
    $result.stdout
}

def brew-lines [...args: string]: nothing -> list<string> {
    brew ...$args | split row "\n" | str trim | compact -e
}

# Return the last `/` segment so tap-qualified and unqualified names, such as arbourd/tap/go and go, match.
def short []: string -> string {
    split row '/' | last
}

def compare [kind: string, on_request_args: list<string>]: nothing -> record {
    let wanted = brew-lines bundle list $"--($kind)" $"--file=($BREWFILE)"
    let wanted_short = $wanted | each { short }
    let installed = brew info '--json=v2' '--installed' | from json
    let packages = if $kind == 'cask' { $installed.casks } else { $installed.formulae }
    # Index all names, aliases, and old names so Brewfile entries like kubectl match kubernetes-cli.
    let ids = $packages | reduce -f {} {|item, ids|
        let names = if $kind == 'cask' {
            [$item.token $item.full_token ...$item.old_tokens]
        } else {
            [$item.name $item.full_name ...$item.aliases ...$item.oldnames]
        }
        $ids | upsert ($names | first) ($names | each { short })
    }

    let extra = brew-lines ...$on_request_args | where {|name|
        let names = $ids | get ($name | short)
        not ($names | any {|id| $id in $wanted_short })
    }
    let installed_names = $ids | values | flatten
    let missing = $wanted | where {|name| ($name | short) not-in $installed_names }
    {extra: $extra, missing: $missing}
}

def section [title: string, formulae: list<string>, casks: list<string>]: nothing -> list<string> {
    let rows = [
        ...($formulae | each {|name| $"formula ($name)" })
        ...($casks | each {|name| $"cask ($name)" })
    ]
    [$"## ($title)" ...(if ($rows | is-empty) { ['(none)'] } else { $rows })]
}

def main [] {
    load-env $BREW_ENV
    let formula = compare formula ['leaves' '--installed-on-request']
    let cask = compare cask ['list' '--cask' '-1' '--full-name']
    print ([
        $"# Brewfile → brew \(($BREWFILE)\)"
        ''
        ...(section 'Not in Brewfile' $formula.extra $cask.extra)
        ''
        ...(section 'Not installed' $formula.missing $cask.missing)
    ] | str join "\n")
}

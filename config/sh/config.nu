## Exports
#

$env.DISABLE_TELEMETRY = '1'
$env.DO_NOT_TRACK = '1'
$env.EDITOR = 'vim'
$env.PATH = ($env.PATH | prepend [
    ($nu.home-dir | path join .local bin)
    ($nu.home-dir | path join go bin)
    ($nu.home-dir | path join .cargo bin)
    '/opt/homebrew/opt/rustup/bin'
])

## Initializations
#

# Nushell can't source generated code, so write it to the vendor autoload dir, which loads after this file.
def save-autoload [name: string, generate: closure] {
    let dir = $nu.data-dir | path join vendor autoload
    mkdir $dir
    # The temporary file stays outside the *.nu glob until the atomic rename.
    let tmp = mktemp --tmpdir-path $dir $"($name).nu.XXXXXX"
    try {
        do $generate | save --force $tmp
        mv --force $tmp ($dir | path join $"($name).nu")
    } finally {
        rm --force $tmp
    }
}

let wt = '/opt/homebrew/bin/wt'
if ($wt | path exists) {
    try {
        save-autoload wt { ^$wt config shell init nu }
    } catch {|err|
        print -e $"Worktrunk initialization failed. ($err.msg)"
    }
}

let zoxide = '/opt/homebrew/bin/zoxide'
if ($zoxide | path exists) {
    try {
        save-autoload zoxide { ^$zoxide init nushell }
    } catch {|err|
        print -e $"Zoxide initialization failed. ($err.msg)"
    }
}

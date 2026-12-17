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
def save-autoload [bin: string, label: string, generate: closure] {
    if not ($bin | path exists) { return }
    let name = $bin | path basename
    try {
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
    } catch {|err|
        print -e $"($label) initialization failed. ($err.msg)"
    }
}

let wt = '/opt/homebrew/bin/wt'
save-autoload $wt Worktrunk { ^$wt config shell init nu }

let zoxide = '/opt/homebrew/bin/zoxide'
save-autoload $zoxide Zoxide { ^$zoxide init nushell }

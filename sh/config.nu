## Initializations
#
# Nushell can't source generated code, so write it to the vendor autoload dir, which loads after this file.
if (which wt | where type == external | is-not-empty) {
    let dir = $nu.data-dir | path join vendor autoload
    mkdir $dir
    # Rename into place so concurrent startups never load a partial file; the name avoids the *.nu autoload glob.
    let tmp = mktemp --tmpdir-path $dir wt.nu.XXXXXX
    try {
        ^wt config shell init nu | save --force $tmp
        mv --force $tmp ($dir | path join wt.nu)
    } finally {
        rm --force $tmp
    }
}

use std/assert
use std/testing *

const CONFIG = path self | path dirname | path join ../config/sh/config.nu | path expand

@before-each
def setup [] {
    {home: (mktemp -d -t nu-startup.XXXXXX)}
}

@after-each
def teardown [] {
    rm -rf $in.home
}

@test
def "Nushell startup preserves Worktrunk autoload when generation fails" [] {
    let home = $in.home
    let bin = $home | path join bin
    mkdir $bin
    let wt = $bin | path join wt
    "#!/bin/sh\ntouch \"$XDG_DATA_HOME/wt-called\"\necho partial-output\nexit 1\n" | save $wt
    ^chmod +x $wt

    with-env {XDG_DATA_HOME: $home, PATH: ($env.PATH | prepend $bin)} {
        let data = ^nu -n -c '$nu.data-dir' | str trim
        assert equal ($data | path dirname) $home
        let autoload = $data | path join vendor autoload
        mkdir $autoload
        let existing = $autoload | path join wt.nu
        "# existing autoload\n" | save $existing
        let result = ^nu -n -c $"source ($CONFIG | to nuon)" | complete
        assert ($home | path join wt-called | path exists)
        assert equal (open --raw $existing) "# existing autoload\n" $result.stderr
        assert equal (ls -a $autoload | get name | each { path basename }) ['wt.nu']
    }
}

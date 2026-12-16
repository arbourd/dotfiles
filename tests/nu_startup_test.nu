use std/assert
use std/testing *

const CONFIG = path self | path dirname | path join ../config/sh/config.nu | path expand

@before-each
def setup [] {
    let home = mktemp -d -t nu-startup.XXXXXX
    let bin = $home | path join bin
    mkdir $bin
    let zoxide = $bin | path join zoxide
    "#!/bin/sh\nprintf '%s\\n' \"$@\"\n" | save $zoxide
    ^chmod +x $zoxide
    let config = $home | path join config.nu
    # Redirect Homebrew paths so the tests use only the fake binaries.
    open --raw $CONFIG
        | str replace "'/opt/homebrew/bin/wt'" ($bin | path join wt | to nuon)
        | str replace "'/opt/homebrew/bin/zoxide'" ($bin | path join zoxide | to nuon)
        | save $config
    {home: $home, bin: $bin, config: $config}
}

@after-each
def teardown [] {
    rm -rf $in.home
}

@test
def "Nushell startup generates Zoxide autoload" [] {
    let ctx = $in
    with-env {XDG_DATA_HOME: $ctx.home} {
        let data = ^nu -n -c '$nu.data-dir' | str trim
        let autoload = $data | path join vendor autoload
        ^nu -n -c $"source ($ctx.config | to nuon)"
        assert equal (open --raw ($autoload | path join zoxide.nu)) "init\nnushell\n"
    }
}

@test
def "Nushell startup preserves Worktrunk autoload when generation fails" [] {
    let ctx = $in
    let home = $ctx.home
    let wt = $ctx.bin | path join wt
    "#!/bin/sh\ntouch \"$XDG_DATA_HOME/wt-called\"\necho partial-output\nexit 1\n" | save $wt
    ^chmod +x $wt

    with-env {XDG_DATA_HOME: $home} {
        let data = ^nu -n -c '$nu.data-dir' | str trim
        assert equal ($data | path dirname) $home
        let autoload = $data | path join vendor autoload
        mkdir $autoload
        let existing = $autoload | path join wt.nu
        "# existing autoload\n" | save $existing
        let result = ^nu -n -c $"source ($ctx.config | to nuon)" | complete
        assert ($home | path join wt-called | path exists)
        assert equal (open --raw $existing) "# existing autoload\n" $result.stderr
        assert equal (open --raw ($autoload | path join zoxide.nu)) "init\nnushell\n"
        assert equal $result.exit_code 0 $result.stderr
        assert str contains $result.stderr 'Worktrunk initialization failed'
        assert equal (ls -a $autoload | get name | each { path basename } | sort) ['wt.nu' 'zoxide.nu']
    }
}

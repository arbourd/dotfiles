set default_user (whoami)
set fish_greeting ""

## Exports
#

set -x DISABLE_TELEMETRY 1
set -x DO_NOT_TRACK 1
set -x EDITOR vim
set -x PATH $HOME/.local/bin $HOME/go/bin $HOME/.cargo/bin /opt/homebrew/opt/rustup/bin $PATH
set -x SHELL /opt/homebrew/bin/fish

## Initializations
#

if test -e /opt/homebrew/bin/brew
    eval (/opt/homebrew/bin/brew shellenv)
end

if test -x /opt/homebrew/bin/wt
    /opt/homebrew/bin/wt config shell init fish | source
end

if test -x /opt/homebrew/bin/zoxide
    /opt/homebrew/bin/zoxide init fish | source
end

source ~/.config/fish/private.fish

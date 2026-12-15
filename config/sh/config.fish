set default_user (whoami)
set fish_greeting ""

## Exports
#
set -x SHELL /opt/homebrew/bin/fish
set -x EDITOR vim

set -x PATH $HOME/.local/bin $PATH
set -x PATH $HOME/go/bin $PATH
set -x PATH $HOME/.cargo/bin $PATH
set -x PATH /opt/homebrew/opt/rustup/bin $PATH

set -x DISABLE_TELEMETRY 1
set -x DO_NOT_TRACK 1

## Initializations
#
if test -e /opt/homebrew/bin/brew
    eval (/opt/homebrew/bin/brew shellenv)
end

if test -x /opt/homebrew/bin/zoxide
    /opt/homebrew/bin/zoxide init fish | source
end

if command -q wt
    wt config shell init fish | source
end

source ~/.config/fish/private.fish

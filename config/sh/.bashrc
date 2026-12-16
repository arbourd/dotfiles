## Exports
#

export DISABLE_TELEMETRY=1
export DO_NOT_TRACK=1
export EDITOR=vim
export PATH="$HOME/.local/bin:$HOME/go/bin:$HOME/.cargo/bin:/opt/homebrew/opt/rustup/bin:$PATH"

## Initializations
#

if [[ -x /opt/homebrew/bin/brew ]]; then eval "$(/opt/homebrew/bin/brew shellenv)"; fi

if [[ -r /opt/homebrew/etc/profile.d/bash_completion.sh ]]; then
    . /opt/homebrew/etc/profile.d/bash_completion.sh
fi

if [[ -x /opt/homebrew/bin/wt ]]; then eval "$(/opt/homebrew/bin/wt config shell init bash)"; fi
if [[ -x /opt/homebrew/bin/zoxide ]]; then eval "$(/opt/homebrew/bin/zoxide init bash)"; fi

## Aliases
#
alias k="kubectl"

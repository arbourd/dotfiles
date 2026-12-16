## Exports
#

export DISABLE_TELEMETRY=1
export DO_NOT_TRACK=1
export EDITOR=vim
typeset -U path
path=("$HOME/.local/bin" "$HOME/go/bin" "$HOME/.cargo/bin" /opt/homebrew/opt/rustup/bin "${path[@]}")

## Initializations
#

if [[ -x /opt/homebrew/bin/brew ]]; then eval "$(/opt/homebrew/bin/brew shellenv)"; fi

if [[ -d ~/.zsh/completions ]]; then
    fpath=(~/.zsh/completions "${fpath[@]}")
fi
autoload -Uz compinit
compinit

if [[ -x /opt/homebrew/bin/wt ]]; then eval "$(/opt/homebrew/bin/wt config shell init zsh)"; fi
if [[ -x /opt/homebrew/bin/zoxide ]]; then eval "$(/opt/homebrew/bin/zoxide init zsh)"; fi

## Bindings
#

bindkey -e
bindkey -M emacs '^[[1;3D' backward-word
bindkey -M emacs '^[[1;3C' forward-word
bindkey -M emacs '^[[1;5D' backward-word
bindkey -M emacs '^[[1;5C' forward-word

## Aliases
#
alias k="kubectl"

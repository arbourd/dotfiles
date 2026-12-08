# dotfiles

Automated environment as code.

## Installation

  1. Install with script

      ```console
      $ curl -fsSL https://raw.githubusercontent.com/arbourd/dotfiles/main/install.sh | sh
      ```

  1. Run `dot`

      ```console
      $ dot --help
      Sets up and maintains this machine from the dotfiles repository

      Usage:
        dot [flags]
        dot [command]

      Available Commands:
        completion  Generate the autocompletion script for the specified shell
        help        Help about any command
        init        clones dotfiles to ~/.local/share/dotfiles as a sparse checkout
        install     installs all packages, or just the targets given
        link        symlinks dotfiles and removes stale symlinks
        merge       merges settings into claude, codex and rex, or just the targets given
        update      updates the dotfiles repository
        version     prints the dot version and the dotfiles commit sha

      Flags:
        -h, --help      help for dot
        -v, --verbose   shows full output instead of spinners

      Use "dot [command] --help" for more information about a command.
      ```

## Merge previews

Run `dot merge claude --dry-run` or `dot merge codex --dry-run` to preview
settings changes without writing files or updating marketplaces. It prints a
JSON array of each file pair’s `repo_path`, `live_path`, `repo`, `live`, and
`merged` values. The preview includes raw settings values.

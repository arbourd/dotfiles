# dotfiles

Set up and maintain a macOS environment with `dot`.

## Installation

Install `dot` with Homebrew.

```sh
brew install arbourd/tap/dot
```

[Homebrew installation guide](https://docs.brew.sh/Installation)

Apply the dotfiles and install packages.

```sh
dot apply
dot install
```

`dot apply` copies dotfiles and merges Antigravity, Claude Code, Codex, and Sage configuration. Repository values take precedence.

The default install runs its targets in alphabetical order. Run `dot install plugins` to update only the plugin marketplaces.

`dot apply` merges the pinned agent skills in `config/agents/sage.yaml` into `~/.agents/sage.yaml`. Skills you added with `sage skills add` stay. If the skills change, run `sage sync` to install them.

## Local development

Set `DOT_DIR` to your checkout when you preview or apply local edits.

```sh
DOT_DIR="$PWD" go run ./cmd/dot diff
DOT_DIR="$PWD" go run ./cmd/dot apply
```

Changes to `config/` require updated file hashes. Run `go generate ./...`. Stage `internal/history/hashes.json`.

## Preview changes

Run `dot diff` before you apply changes. The preview includes file changes, merges, conflicts, and removals.

Apply skips conflicts and reports the reason for each one. Review conflicts with `dot diff`. Use `dot apply --force` to overwrite conflicts.

Each changed merge entry has a `Merge:` header and shows changes to keys that the repository sets.

`dot diff` shows which merged configuration symlinks `dot apply` will replace. Apply writes a regular file with mode `0600` at each of those paths and leaves the symlink targets intact.

Run `dot diff --json` for [JSON output](ARCHITECTURE.md#diff-output).

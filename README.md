# dotfiles

Set up and maintain a macOS environment with `dot`.

## Installation

Install `dot` with Homebrew.

```sh
brew install arbourd/tap/dot
```

[Homebrew installation guide](https://docs.brew.sh/Installation)

Then copy the dotfiles, install packages, and merge application configuration.

```sh
dot apply
dot install
dot merge
```

## Local development

Set `DOT_DIR` to your checkout when you preview or apply local edits.

```sh
DOT_DIR="$PWD" go run ./cmd/dot diff
DOT_DIR="$PWD" go run ./cmd/dot apply
```

Run `dot diff --json` for [JSON output](ARCHITECTURE.md#diff-output).

Changes to `config/` require updated file hashes. Run `go generate ./...` and stage `internal/history/hashes.json`.

## Merge previews

Run `dot merge claude --dry-run` or `dot merge codex --dry-run` to preview changes without writing files or updating marketplaces. The JSON output includes the repository, live, and merged values for each file pair.

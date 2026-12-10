# dotfiles

Set up and maintain a macOS environment with `dot`.

## Installation

Install Homebrew and `dot` with the setup script.

```sh
curl -fsSL https://raw.githubusercontent.com/arbourd/dotfiles/main/install.sh | sh
```

Then copy the dotfiles, install packages, and merge application configuration.

```sh
dot apply
dot install
dot merge
```

## Updates

Run `brew upgrade dot` to get the latest release. Run `dot diff` to preview changes to copied files, then run `dot apply`.

If you used a previous release, apply replaces links to the old dotfiles clone and removes retired skill links. You can remove the old clone by hand after the migration.

## Local development

Set `DOT_DIR` to your checkout when you preview or apply local edits.

```sh
DOT_DIR="$PWD" go run ./cmd/dot diff
DOT_DIR="$PWD" go run ./cmd/dot apply
```

After you edit an embedded file, run `go generate ./...` to record the new hashes. Include `internal/history/hashes.json` with your change. See [ARCHITECTURE.md](ARCHITECTURE.md) for the copy rules.

## Merge previews

Run `dot merge claude --dry-run` or `dot merge codex --dry-run` to preview changes without writing files or updating marketplaces. The JSON output includes the repository, live, and merged values for each file pair.

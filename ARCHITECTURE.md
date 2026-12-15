# Architecture

## Source and history

`embed.go` adds `config/` to the binary at build time. For apply, diff, install, and merge, `internal/source` extracts the files to a temporary directory and cleans up after the command. If you set `DOT_DIR`, these commands read from that directory.

`internal/history/hashes.json` stores SHA-256 content hashes by source path. `go generate ./...` reads history from the fetched upstream of local `main`, or `origin/main` if no upstream is configured. Generation fails if that ref is missing. The generator adds hashes for the embedded files in the working tree and replaces the output. Earlier local versions drop out unless the upstream history already contains their hashes. Releases build from the committed files.

The pre-commit hook runs the generator on a temporary copy of the staged files. It sets `GIT_DIR` to the original repository's Git directory so the generator can read the baseline history. The hook rejects the commit if the staged `hashes.json` is missing or differs from the generated file.

## Apply and diff

`internal/apply` plans changes before it writes. Apply uses atomic writes, so a failed write leaves the old file in place. Diff shows the plan without writing.

1. Keep a file if its content and permissions match. Repair permissions if only those differ.
2. Write missing files and replace copies whose hashes match a version in history.
3. Replace links into the old clone.
4. Report other differences as conflicts, skip those files, and exit with an error. Use `dot apply --force` to overwrite conflicts.

Apply removes retired skill files and fish functions whose hashes match history. It also removes stale links into the old clone, including retired skill folder links. The old clone stays on disk.

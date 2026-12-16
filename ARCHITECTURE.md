# Architecture

## Source and history

`embed.go` adds `config/` to the binary at build time. For apply, diff, install, and merge, `internal/source` extracts the files to a temporary directory and cleans up after the command. If you set `DOT_DIR`, these commands read from that directory.

`internal/history/hashes.json` stores SHA-256 content hashes by source path. `go generate ./...` reads history from the fetched upstream of local `main`, or `origin/main` if no upstream is configured. Generation fails if that ref is missing. The generator adds hashes for the embedded files in the working tree and replaces the output. Earlier local versions drop out unless the upstream history already contains their hashes. Releases build from the committed files.

The pre-commit hook runs the generator on a temporary copy of the staged files. It sets `GIT_DIR` to the original repository's Git directory so the generator can read the baseline history. The hook rejects the commit if the staged `hashes.json` is missing or differs from the generated file.

## Apply and diff

`internal/apply` builds the plan from the source files and their destinations under the home directory. Each planned copy records the source contents, destination, desired permissions, and action. The plan also lists retired files that qualify for removal.

1. Keep a file if its content and permissions match. Repair permissions if only those differ.
2. Write missing files and replace copies whose hashes match a version in history.
3. Report other differences as conflicts, skip those files, and exit with an error. Use `dot apply --force` to overwrite conflicts.

Retired skill files and fish functions qualify for removal if their hashes match history.

Apply uses atomic writes, so a failed write leaves the old file in place. It also creates private paths and sets their permissions separately from the plan. Diff previews the planned copies and removals without writing.

### Diff output

Both formats use the same plan for copied files and removals. They share the code that renders each file as a unified diff, a patch format with file headers and changed lines. Creates use `/dev/null` as the old path. Removals use it as the new path. Permission changes on existing copies add a `mode` line before the file headers, even when the content matches.

Text output skips unchanged copies, labels conflicts, and ends with a summary. It can use terminal colors. JSON output uses plain text for each diff and writes one array followed by a newline. The array includes one entry per planned copy or removal, including unchanged copies.

| Field | Value |
| --- | --- |
| `kind` | `copy` or `remove`. |
| `action` | `keep`, `create`, `update`, or `conflict` for copies. `remove` for removals. |
| `src` | Source path relative to the source directory. Present for copies only. |
| `dst` | Destination path relative to the home directory. |
| `diff` | Unified diff text for changed and conflicting copies and for removals. |

JSON output replaces invalid UTF-8 bytes in diff text with U+FFFD.

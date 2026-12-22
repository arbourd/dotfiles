# Architecture

## Source and history

`embed.go` adds `config/` to the binary at build time. For apply, diff, and install, `internal/source` extracts the files to a temporary directory and cleans up after the command. `DOT_DIR` sets the source directory for these commands.

`internal/history/hashes.json` stores SHA-256 content hashes by source path. `go generate ./...` reads history from the fetched upstream of local `main`, or `origin/main` if no upstream is configured. Generation fails if that ref is missing. The generator adds hashes for the embedded files in the working tree and replaces the output. Earlier local versions drop out unless the upstream history already contains their hashes. Releases build from the committed files.

The pre-commit hook runs the generator on a temporary copy of the staged files. It sets `GIT_DIR` to the original repository's Git directory so the generator can read the baseline history. The hook rejects the commit if the staged `hashes.json` is missing or differs from the generated file.

## Apply and diff

`internal/apply` builds the plan from the source files and their destinations under the home directory. Each planned copy records the source contents, destination, desired permissions, and action. Planned conflicts also record a reason. The plan lists retired files that qualify for removal.

For copied files, the plan follows these rules.

1. Keep a file if its content and permissions match. Repair permissions if only those differ.
2. Write missing files and replace copies whose hashes match a version in history.
3. Report other differences as conflicts, skip those files, and exit with an error. Review conflicts with `dot diff`. Use `dot apply --force` to overwrite conflicts.

Retired skill files and fish functions qualify for removal if their hashes match history. Sage installs the retired skills listed in `sageSkills`, so stale cleanup skips their paths under `~/.agents/skills`.

Apply uses atomic writes, so a failed write leaves the old file in place. It also creates private paths and sets their permissions separately from the plan. Diff previews the plan without writing.

### Merged files

Apply and the audit preview use the file list in `internal/apply/files.go`. A missing live file counts as empty.

Antigravity and Claude use JSON Merge Patch (RFC 7396). The patch preserves omitted live keys and deletes keys set to `null`. Codex merges nested tables and keeps live keys that the repository omits.

Sage replaces matching top-level keys and preserves omitted live keys. It merges the `skills` list by name and keeps live-only skills. A repository skill replaces the live skill with the same name. It keeps the live skill's profile list if the repository omits that list. An empty profile list clears it.

Apply compares encoded values, so key order alone does not cause a write. The plan updates a regular file if its permissions differ from the mode in the file list. Apply must be able to read the live configuration before it can update the file.

If the destination file is a symlink, apply reads the live values through that link. It replaces the link with a regular file of the listed mode even when the values match. The target file stays intact. Apply follows symlinks in parent directories.

A parse error in a merge stops apply before any writes. If apply changes plugin or marketplace keys, it prints one notice to run `dot install plugins`. If it changes Sage skills, it prints one notice to run `sage sync`.

### Diff output

Both formats use the same plan for copies, merges, and removals. Both render changes as a unified diff, a patch format with file headers and changed lines. Copy creates use `/dev/null` as the old path. Removals use it as the new path. If an existing regular file has different permissions from the desired mode, the diff adds a `mode` line before the file headers. For a merged symlink, the diff adds a replacement line before the file headers. These lines appear even when the content matches.

Merge diffs show key paths that the repository sets, including keys that a JSON patch deletes with `null`. The diff shows the full live value when the merge replaces it. Both sides use the same encoder.

Apply and diff report conflict reasons for modified files, directories, symlinks, and other file types. For modified conflicts, they count the lines that the patch adds and removes. The patch goes from the live file to the source, so apply swaps the counts to report local edits.

For symlink conflicts, the reason and diff body shorten home directory targets with `~/` and escape control characters.

Text output skips unchanged files, labels changed merges and each conflict with its reason, and ends with a summary. The summary counts writes to existing merged files as updates. Text output can use terminal colors.

JSON output uses plain text for each diff and writes one array followed by a newline. The array includes one entry per planned copy, merge, or removal, including unchanged files.

| Field | Value |
| --- | --- |
| `kind` | `copy`, `merge`, or `remove`. |
| `action` | `keep`, `create`, `update`, or `conflict` for copies. `keep`, `create`, or `update` for merges. `remove` for removals. |
| `src` | Source path relative to the source directory. Present for copies and merges. |
| `dst` | Destination path relative to the home directory. |
| `reason` | Conflict reason. Present only for conflicts. |
| `added`, `removed` | Line counts in the diff direction. Present only for modified conflicts. |
| `diff` | Unified diff text for changed and conflicting copies, changed merges, and removals. |

JSON output replaces invalid UTF-8 bytes in diff text with U+FFFD.

The dot-audit skill uses `cmd/merge-preview` to read the full repository, live, and merged values. The preview program reads `DOT_DIR` and `HOME` and accepts `antigravity`, `claude`, `codex`, or `sage`. It shares the merge code with apply and writes its results to standard output.

## Plugin marketplaces

`dot install plugins` runs `claude plugin marketplace update` and `codex plugin marketplace upgrade`. It skips missing tools and warns if an update fails.

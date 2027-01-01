# Architecture

## Source and history

`embed.go` adds `config/` to the binary at build time. `internal/source` extracts files for apply, diff, and install into a temporary directory and removes it after the command. `DOT_DIR` overrides the source directory.

`internal/history/hashes.json` stores SHA-256 content hashes by source path. `go generate ./...` reads history from the fetched upstream of local `main`, or `origin/main` if no upstream is configured. Generation fails if the ref is missing. The generator adds current embedded file hashes to that baseline. Local hashes absent from the baseline and working tree drop out.

The pre-commit hook runs the generator on a temporary copy of the staged files. It sets `GIT_DIR` to the original repository's Git directory so the generator can read the baseline history. The hook rejects the commit if the staged `hashes.json` is missing or differs from the generated file.

## Apply and diff

`internal/apply` builds the plan from the source files and their destinations under the home directory. The plan records file contents, actions, permissions, conflict reasons, and eligible removals.

For copied files, the plan follows these rules.

1. Keep a file if its content and permissions match. Repair permissions if only those differ.
2. Write missing files and replace copies whose hashes match a version in history.
3. Report other differences as conflicts, skip those files, and exit with an error. Review conflicts with `dot diff`. Use `dot apply --force` to overwrite conflicts.

Apply removes retired skills and fish functions whose content matches history. Each parent below the home directory must be a real directory. The `sageSkills` list protects skills that Sage manages under `~/.agents/skills`.

Apply uses atomic writes and creates private paths separately from the plan. Diff previews the plan without writes.

If apply writes a file that lists Fish, Vim, or Neovim plugins, it prints one notice with the command that updates them. Neovim installs missing plugins on startup. Vim does so only when vim-plug itself is missing.

### Merged files

Apply and the audit preview use the file list in `internal/apply/files.go`. A missing live file counts as empty.

Antigravity and Claude use JSON Merge Patch (RFC 7396). The patch preserves omitted live keys and deletes keys set to `null`. Codex merges nested tables and keeps live keys that the repository omits.

Sage merges YAML mappings recursively. Setting `profiles: {}` keeps local profiles. At the top level, `profiles: null` deletes the field. Lists replace the live list except for `skills`.

Sage merges skills by exact name, keeps live skills in order, and appends new skills in repository order. `skills: null` keeps live skills and creates an empty list if the field was absent. A matching repository skill replaces the live entry. Within a skill, omitted or null `profiles` keep the live profiles. Use `profiles: []` to clear them.

[Lean](proofs/README.md) proves which settings a merge keeps, replaces, or deletes and when Sage skill lists can merge. Repeating a successful merge leaves the result unchanged. The `proofs` CI job compares Go with Lean on sample inputs, including whole Sage manifests. Go tests cover file round trips.

Apply compares encoded values, so key order alone does not cause a write. The plan updates a regular file if its permissions differ from the mode in the file list. Apply must be able to read the live configuration before it can update the file.

If the destination file is a symlink, apply reads the live values through that link. It replaces the link with a regular file of the listed mode even when the values match. The target file stays intact. Apply follows symlinks in parent directories.

A parse error in a merge stops apply before any writes. If apply changes plugin or marketplace keys, it prints one notice per app to run `claude plugin marketplace update` or `codex plugin marketplace upgrade`. If it changes Sage skills, it prints one notice to run `sage sync`.

### Diff output

Text and JSON output use the same unified diff format, with file headers and changed lines. Copy creates use `/dev/null` as the old path. Removals use it as the new path. If an existing regular file has different permissions from the desired mode, the diff adds a `mode` line before the file headers. For a merged symlink, the diff adds a replacement line before the file headers. These lines appear even when the content matches.

Merge diffs show key paths that the repository sets, including keys that a JSON patch deletes with `null`. The diff shows the full live value when the merge replaces it.

Apply and diff report conflict reasons for modified files, directories, symlinks, and other file types. For modified conflicts, they count the lines that the patch adds and removes. Diff counts changes from live file to source. Apply reverses the counts to show local edits.

For symlink conflicts, the reason and diff body shorten home directory targets with `~/` and escape control characters.

Text output skips unchanged files and labels merges and conflicts. It shows conflict reasons, totals by action, and optional terminal colors.

JSON output writes one array with an entry per planned change, including unchanged files. Each diff uses plain text.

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

The dot-audit skill calls `cmd/merge-preview` for complete repository, live, and merged values. The command shares apply's merge code.

# AGENTS.md

## Commits

Before pushing, make sure that `git config --local --get core.hooksPath` returns `.githooks`.

Use `<scope>: ` for commit subjects, with the primary directory, app, or component as the scope. Use `git:` for `config/git/`, `agents:` for shared agent changes, and `claude:` for Claude-specific changes.

## dot

Keep `dot` compatible with macOS. Test local changes with a binary built from `cmd/dot` and `DOT_DIR` set to the checkout.

- For source, embedding, and history changes, read [Source and history](ARCHITECTURE.md#source-and-history).
- For apply and diff changes, read [Apply and diff](ARCHITECTURE.md#apply-and-diff).
- For command or target behavior, read the Cobra definitions in `internal/cli` or [the target table](internal/cli/targets.go).

### Install targets

Add a `dot install` target for preferences set with `defaults write`. Register each target in `internal/cli/targets.go` and implement it in `internal/install`.

Wrap external install commands with `ui.SpinCmd` or `ui.Spin` to support full output with `-v`.

### Dotfiles

- Put runtime files under `config/`.
- Register configuration that apps rewrite as [merged files](ARCHITECTURE.md#merged-files) in `internal/apply/files.go`.
- Register each new fish function in `fishFunctions` in `internal/apply/files.go`.
- Keep `config/sh/fish_plugins` to one plugin per line, without comments or blank lines. Fisher drops comments and blank lines when it rewrites the file.
- Add new packages to `config/homebrew/Brewfile`. Run its bundle with `HOMEBREW_BUNDLE_NO_LOCK=1`.

## GitHub Release

Include changes that downstream users notice: changes to dot commands, behavior, or output, and changes to installed or linked configuration.
Skip test-only edits, internal refactors, and routine CI maintenance.
When several commits update the same dependency pin, include only the last one. If the pin matches the previous release, include none.

Dotfile changes ship in the release binary. GoReleaser builds releases from `v*` tags through the `release` job in `.github/workflows/ci.yml`. Agents never push tags or publish releases.

## AI agents

Put global instructions in `config/agents/AGENTS.md` and project instructions in each project's `AGENTS.md`.

Keep repository skills under `.agents/skills`. Force-add `.claude/skills` if its symlink changes, because the global gitignore excludes `.claude`.

For configuration or skill drift audits, read [dot-audit](.agents/skills/dot-audit/SKILL.md).

### Agent configuration

Preview Antigravity, Claude, Codex, and Sage configuration changes with `dot diff`.

The Antigravity `~/.gemini/GEMINI.md` path comes from Gemini CLI and remains unverified.

For Claude, record only chosen values and note each default. Keep hooks local because repository hook arrays replace live arrays for the same event. Put global keys such as `copyOnSelect` in `config.jsonc`. Claude reads these keys only from `~/.claude.json`.

Pin plugin marketplaces with `ref`. For Renovate matching, put `"repo"` before `"ref"` in JSON. In TOML, put `source = "https://github.com/<owner>/<repo>.git"` before `ref`.

### Agent skills

Pin installed skills in `config/agents/sage.yaml` to a tag or commit. After `dot apply` changes the manifest, the user runs `sage sync`.

To retire a skill, remove its manifest entry. The user then runs `sage skills remove NAME` on each machine.

When migrating a skill from `dot` to Sage, register its `NAME/SKILL.md` path in `sageSkills` in `internal/apply/files.go` to protect the Sage copy from cleanup.

## Shell

Put Fish and Nushell configuration in `config/sh/config.fish` and `config/sh/config.nu`. Put Bash and Zsh fallbacks in `config/sh/.bashrc` and `config/sh/.zshrc`.

Keep private environment variables in `~/.config/fish/private.fish` and private Git configuration in `~/.config/git/private`. Keep both files untracked.

## Testing

| Change | Required command |
| --- | --- |
| Embedded files | `go generate ./...` |
| Code | `go test ./...` and `tests/run` |
| Sage skill merge logic, model tests, or Lean code | [Check the proofs](proofs/README.md#check-the-proofs) and [compare Go with Lean](proofs/README.md#compare-go-with-lean) |
| `.github/workflows` | `actionlint` |
| `.github/renovate.json` | `bunx --package renovate renovate-config-validator --strict` |

Commit generated `internal/history/hashes.json` changes with the embedded files.

To compare Diff performance, run `scripts/bench-diff HEAD` from the updated checkout. The script accepts a Git ref or checkout path. Both versions must contain `BenchmarkDiff`.

For Nushell tests, define `@test` commands in `tests/*_test.nu`. Use only letters, digits, spaces, or `, . : / - _` in test names because the runner calls commands by bare name. Keep test files in the scratch home that `@before-each` passes as `$in`. Tests run in separate parallel `nu -n` processes. Use `@after-each` to remove the scratch home. The runner calls it even if a test fails.

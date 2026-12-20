# AGENTS.md

## Commits

Before pushing, make sure that `git config --local --get core.hooksPath` returns `.githooks`.

Start each commit subject with `<scope>: `, using the directory, app, or component the change primarily affects. Use `git:` for changes under `config/git/`, `agents:` for shared agent changes, and `claude:` for Claude-specific changes such as merge settings.

## dot

When testing local changes, use the Go binary built from `cmd/dot` with `DOT_DIR` set to your checkout. Keep `dot` compatible with macOS.

For source or history changes, read [Source and history](ARCHITECTURE.md#source-and-history).
For apply or diff changes, read [Apply and diff](ARCHITECTURE.md#apply-and-diff).

Dotfile changes ship in the release binary. GoReleaser builds releases from `v*` tags through the `release` job in `.github/workflows/ci.yml`. Agents never push tags or publish releases.

### Commands and targets

For command behavior, read the Cobra definitions in `internal/cli`. For target behavior, read [the target table](internal/cli/targets.go).

For app preferences that `defaults write` sets, add a `dot install` target.

When adding or changing an install target, update `internal/cli/targets.go` and its implementation in `internal/install`. Wrap external install commands with `ui.SpinCmd` or `ui.Spin`. Use `-v` to see their full output.

Install pins live in `internal/install/pins.go`, which Renovate updates. Keep each `// renovate:` comment directly above its version const, with the commit const on the next line.

### Dotfiles

For configuration files that apps rewrite, register them as [merged files](ARCHITECTURE.md#merged-files) in `internal/apply/files.go`.

Put runtime files under `config/`. Add each new skill file and fish function to its list in `internal/apply/files.go`.

Keep `config/sh/fish_plugins` to one plugin per line. Omit comments and blank lines. Fisher drops them when it rewrites the file, so apply reports a conflict on each run.

Add new packages to `config/homebrew/Brewfile`. Run its bundle with `HOMEBREW_BUNDLE_NO_LOCK=1` to prevent a lockfile.

## GitHub Release

Include changes that downstream users notice: changes to dot commands, behavior, or output, and changes to installed or linked configuration.
Skip test-only edits, internal refactors, and routine CI or Renovate maintenance.

## AI agents

The Antigravity `~/.gemini` paths come from Gemini CLI and remain unverified.

Put global instructions in `config/agents/AGENTS.md` and project instructions in each project's `AGENTS.md`.

Keep skills for work on this repository in `.agents/skills`. The checked-in `.claude/skills` points there. The global gitignore excludes `.claude`, so Git needs a force-add for that entry.

### Agent configuration

For Claude or Codex configuration changes, preview the merge with `dot diff`. For a full configuration audit, use the [dot-audit skill](.agents/skills/dot-audit/SKILL.md).

For Claude configuration, record only chosen values and note each default. Keep Claude hooks local because repository hook arrays replace live arrays for the same event.

Put Claude global keys such as `copyOnSelect` in `config.jsonc`, because Claude reads them only from `~/.claude.json`.

Pin plugin marketplaces with `ref`. For Renovate matching, keep `"repo"` before `"ref"` in JSON. In TOML, keep `source = "https://github.com/<owner>/<repo>.git"` before `ref`, including the `.git` suffix.

### Vendored skills

Change vendored skills upstream or through their pins in `scripts/vendor-skills.json`. `scripts/vendor-skills` overwrites `config/skills/*` from each pinned `source` (`github.com/<owner>/<repo>/<path>@<commit>`).

A skill in `config/skills/` without a `vendor-skills.json` entry is local. Edit it in place.

Keep manual review for Renovate's grouped `vendored skills` PR. If the PR adds or removes a skill file, update `skillFiles` in `internal/apply/files.go`. Preserve the `.github/workflows/generate.yml` guard: commit regenerated files only on PRs that Renovate opens.

## Shell

Put primary shell configuration in `config/sh/config.fish` and Nushell configuration in `config/sh/config.nu`. Put Bash fallback code in `config/sh/.bashrc` and Zsh fallback code in `config/sh/.zshrc`.

Keep private environment variables in `~/.config/fish/private.fish` and private Git configuration in `~/.config/git/private`. Keep both files untracked.

## Testing

After editing embedded files, run `go generate ./...`. Commit any changes to `internal/history/hashes.json` with the embedded file changes. See [Source and history](ARCHITECTURE.md#source-and-history) for how the generator selects its baseline.

After changing code, run `go test ./...` and `tests/run`.

To compare local Diff changes with the latest commit, run `scripts/bench-diff HEAD` from the updated checkout.
You can pass any Git ref or checkout path. Both versions must contain `BenchmarkDiff`.
The Nushell script runs each version ten times in alternating order and prints the `benchstat` comparison.

When adding nu tests, use `@test` commands in `tests/*_test.nu`. Limit names to letters, digits, spaces, and `, . : / - _`. The runner calls tests by bare name. Keep each test's files in the scratch `home` passed from `@before-each` as `$in`. Tests run in parallel in separate `nu -n` processes. `@after-each` removes the scratch home even on failure.

After changing `.github/workflows`, run `actionlint`.

After changing `.github/renovate.json`, run this validator command on Node:

```bash
bunx --package renovate renovate-config-validator --strict
```

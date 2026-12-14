# AGENTS.md

This repository automates a macOS environment. For configuration that an app rewrites, add a `dot merge` target.

## Commits

Start each commit subject with `<scope>: `, using the directory, app, or component the change primarily affects. Use `git:` for changes under `config/git/`, `agents:` for shared agent changes, and `claude:` for Claude-specific changes such as merge settings.

## dot

When testing local changes, use the Go binary built from `cmd/dot` with `DOT_DIR` set to your checkout. Keep `dot` compatible with macOS.

When changing the source, history, or apply rules, read [ARCHITECTURE.md](ARCHITECTURE.md).

Dotfile changes ship in the release binary. GoReleaser builds releases from `v*` tags through the `release` job in `.github/workflows/ci.yml`. Agents never push tags or publish releases.

### Commands and targets

For command behavior, read the Cobra definitions in `internal/cli`. For target behavior, read [the target table](internal/cli/targets.go).

When testing a Claude or Codex merge, use `dot merge claude --dry-run` or `dot merge codex --dry-run` to preview the result.

When adding or changing a target, update `internal/cli/targets.go` and its implementation in `internal/install` or `internal/merge`. Wrap external install commands with `ui.SpinCmd` or `ui.Spin`. Use `-v` to see their full output.

Install pins live in `internal/install/pins.go`, which Renovate updates. Keep each `// renovate:` comment directly above its version const, with the commit const on the next line.

### Dotfiles

Put runtime files under `config/`. Add each new skill file and fish function to its list in `internal/apply/files.go`.

Keep `config/sh/fish_plugins` to one plugin per line. Omit comments and blank lines. Fisher drops them when it rewrites the file, so apply reports a conflict on each run.

Add new packages to `config/homebrew/Brewfile`. Run its bundle with `HOMEBREW_BUNDLE_NO_LOCK=1` to prevent a lockfile.

## AI agents

The Antigravity `~/.gemini` paths come from Gemini CLI and remain unverified.

Put global instructions in `config/agents/AGENTS.md` and project instructions in each project's `AGENTS.md`.

Keep skills for work on this repository in `.agents/skills`. The checked-in `.claude/skills` points there. The global gitignore excludes `.claude`, so Git needs a force-add for that entry.

### Agent configuration

For Claude configuration, record only chosen values and note each default. Keep hooks local: merge replaces arrays, so a repository `hooks` key replaces installed hooks for each named event.

Put Claude global keys such as `copyOnSelect` in `config.jsonc`, because Claude reads them only from `~/.claude.json`.

Codex configuration is merged in Go, with repository values taking precedence. Codex writes machine paths and trust hashes into the live file.

Pin plugin marketplaces with `ref`. For Renovate matching, keep `"repo"` before `"ref"` in JSON. In TOML, keep `source = "https://github.com/<owner>/<repo>.git"` before `ref`, including the `.git` suffix.

### Vendored skills

Change vendored skills upstream or through their pins in `scripts/vendor-skills.json`. `scripts/vendor-skills` overwrites `config/skills/*` from each pinned `source` (`github.com/<owner>/<repo>/<path>@<commit>`).

A skill in `config/skills/` without a `vendor-skills.json` entry is local. Edit it in place.

Keep manual review for Renovate's grouped `vendored skills` PR. If the PR adds or removes a skill file, update `skillFiles` in `internal/apply/files.go`. Preserve the `.github/workflows/generate.yml` guard: commit regenerated files only on PRs that Renovate opens.

## Shell

Put primary shell configuration in `config/sh/config.fish`, bash/zsh fallback code in `config/sh/.shrc`, and Nushell configuration in `config/sh/config.nu`. Keep shared fallback code POSIX. Guard shell-specific code with `$BASH_VERSION` or `$ZSH_VERSION`.

Keep private environment variables in `~/.config/fish/private.fish` and private Git configuration in `~/.config/git/private`. Keep both files untracked.

## Testing

Commit `go generate ./...` output with each embedded file change. `.githooks/pre-commit` rejects commits with stale hashes.

After changing code, run `go test ./...` and `tests/run`.

To compare Diff performance, use two checkouts that both contain `BenchmarkDiff`. Set `results` to the same absolute output directory in both shells.

1. In the baseline checkout, run `go test ./internal/apply -run '^$' -bench Diff -count 10 > "$results/old.txt"`.
2. In the updated checkout, run the same command with `> "$results/new.txt"`.
3. In a checkout that declares `benchstat` in `go.mod`, run `go tool benchstat "$results/old.txt" "$results/new.txt"`.

When adding nu tests, use `@test` commands in `tests/*_test.nu`. Limit names to letters, digits, spaces, and `, . : / - _`. The runner calls tests by bare name. Keep each test's files in the scratch `home` passed from `@before-each` as `$in`. Tests run in parallel in separate `nu -n` processes. `@after-each` removes the scratch home even on failure.

After changing `.github/workflows`, run `actionlint`.

After changing `.github/renovate.json`, run this validator command on Node:

```bash
bunx --package renovate renovate-config-validator --strict
```

---
name: homebrew-drift
description: Check config/homebrew/Brewfile against what Homebrew has installed, for formulae and casks.
disable-model-invocation: true
---

# homebrew-drift

Compare `config/homebrew/Brewfile` with installed formulae and casks.

## Rules

- Get approval before editing the Brewfile. The user runs commands that change installed packages.
- Scope is `brew` and `cask` lines. Taps, `mas`, `vscode` and outdated packages are out of scope.
- The repo is shared across machines: leave machine-specific installs (work tools, one-offs) out of the Brewfile.

## Procedure

1. Run the comparison. It is read-only and prints the Brewfile it read, then two sections of `formula <name>` / `cask <name>` lines. Dependencies don't count as drift: a formula only shows under Not in Brewfile if it is a leaf you installed on request. Brewfile aliases (`kubectl` for `kubernetes-cli`) are resolved.

   ```bash
   nu .agents/skills/homebrew-drift/scripts/compare.nu
   ```

2. Show one table per section: name, kind, suggestion, reason.
   - **Not in Brewfile:** suggest `add to Brewfile` (a tool or app the user plausibly wants on every machine) or `leave` (machine-specific, one-off, or a dependency). Look up unfamiliar names with `brew info` rather than guessing. Note `claude-code` vs `claude-code@latest`-style cases, where a different variant of a listed package is installed.
   - **Not installed:** suggest `brew bundle install --file config/homebrew/Brewfile` (never installed yet) or `remove from Brewfile` (obsolete, renamed, or replaced by an installed variant).

3. The user decides each row. Only on approval, edit the Brewfile (keep its existing ordering and quote style). Suggest the user runs `brew bundle --file config/homebrew/Brewfile`; don't run it. If you edited anything, run `tests/run`, then rerun step 1.

## Known limits

Names match on the last path segment, so `arbourd/tap/go` and a core `go` count as the same package.

## Report

Skip empty sections.

```text
Not in Brewfile: <n>; recommend adding <list>, leaving <list>
Not installed:   <n>; recommend installing <list>, removing from Brewfile <list>
```

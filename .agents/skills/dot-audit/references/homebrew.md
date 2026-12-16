# Homebrew drift audit

Compare `config/homebrew/Brewfile` with installed formulae and casks.

## Rules

- Scope is `brew` and `cask` lines. Taps, `mas`, `vscode` and outdated packages are out of scope.

## Procedure

1. Run the comparison. It is read-only and prints the Brewfile it read, then two sections of `formula <name>` / `cask <name>` lines. Dependencies don't count as drift: a formula only shows under Not in Brewfile if it is a leaf you installed on request. Brewfile aliases (`kubectl` for `kubernetes-cli`) are resolved.

   ```bash
   nu .agents/skills/dot-audit/scripts/homebrew.nu
   ```

2. Show one table per section: name, kind, suggestion, reason.
   - **Not in Brewfile:** suggest `add to Brewfile` (a tool or app the user plausibly wants on every machine) or `leave` (machine-specific, one-off, or a dependency). Look up unfamiliar names with `brew info` rather than guessing. Note `claude-code` vs `claude-code@latest`-style cases, where a different variant of a listed package is installed.
   - **Not installed:** suggest `brew bundle install --file config/homebrew/Brewfile` (never installed yet) or `remove from Brewfile` (obsolete, renamed, or replaced by an installed variant).

3. After the user approves Brewfile changes, edit the approved entries.
   Keep the existing order and quote style.
4. After the approved changes, rerun the comparison. Report any approved
   additions, removals, or installs that still appear as differences.

## Known limits

Names match on the last path segment, so `arbourd/tap/go` and a core `go` count as the same package.

## Report

```text
Not in Brewfile: <n>; recommend adding <list>, leaving <list>
Not installed:   <n>; recommend installing <list>, removing from Brewfile <list>
Follow-up:       <pending user actions and the command to rerun the comparison>
```

---
name: codex-settings-audit
description: Check Codex settings for live drift, stale defaults, and unapplied changes.
disable-model-invocation: true
---

# codex-settings-audit

Compare `config/agents/codex/config.toml` with `~/.codex/config.toml` and the installed release defaults.

## Rules

- Get approval before editing repo settings. The user runs `dot merge codex`.
- Read live settings through `compare.nu`. It masks by key name, so check commands, arguments, and URLs for secrets before reporting. Ask the user for any masked value you need.
- Keep secrets and machine-specific settings out of the shared repo.
- The repo file holds only non-default values. Put `# Default: <value>` directly above each key. For an unset default, write `unset`. Exceptions: `approval_policy`, `approvals_reviewer`, and `sandbox_mode` stay together for auto mode, and `tui.status_line_use_colors` is kept by choice.
- Marketplace and plugin tables need no default comment. Keep a marketplace's `source`, including `.git`, directly before `ref` for Renovate.

## Procedure

1. Run the comparison with Nushell and Go from the checkout you want to audit. The script calls the checkout’s `go run ./cmd/dot merge codex --dry-run` and prints two sections.
   - Unapplied: repo values the live file does not match yet, as ours and live.
   - Live drift: live keys the repo file lacks, including nested entries.

   ```bash
   nu .agents/skills/codex-settings-audit/scripts/compare.nu
   ```

2. **Drift.** For each Live drift line, show a table of key, live value, default, and machine-specific. Add only the ones the user wants, with a `# Default: ...` comment. Flag auth, local paths, and anything holding a secret or token as machine-specific and recommend leaving it out. When unsure, ask.

3. **Defaults.** Run `codex --version`. For each repo key and each drift key, read its default in these docs:
   - https://learn.chatgpt.com/docs/config-file/config-reference.md
   - https://learn.chatgpt.com/docs/config-file/config-sample.md

   Compare each default with the source or settings schema in https://github.com/openai/codex at the installed release tag. The docs lag releases. If the docs disagree with the source or say nothing, use the source.
   - Fix a `# Default: ...` comment that does not match.
   - Drop a key whose value equals its default, except the deliberate ones in Rules.
   - If a key is deprecated, removed, or renamed, ask before switching to the replacement the docs name. Tell the user to delete the old key from the live file too.
   - If a default stays unresolved, keep the key and say what evidence is missing.

4. **Applied.** Each Unapplied line is a change `dot merge codex` has not made yet. If there are any, or if you edited the repo file, run `tests/run`. Then give the user these steps:
   1. Delete the live keys marked for removal.
   2. Run `dot merge codex`.
   3. Rerun step 1.

   When Unapplied is empty and the user decided every drift line, the audit is done.

## Merge model

- **Live file:** Codex writes to it too (project trust, notices, model choices). `compare.nu` hides those keys from Live drift through `LOCAL_KEYS`. Extend that set only for keys that never belong in the repo.
- **Merge:** `dot merge codex` parses TOML in Go and deep merges it, with the repo winning. The audit uses the read-only preview from the same Go merge code. Tables merge key by key. Arrays and scalars replace wholesale. The merge strips all comments from the live file. There is no null-delete, so removing a key from the repo leaves it live, including entries inside marketplace and plugin tables.

## Known limits

The JSON preview represents TOML dates and times as strings, and the report compares them as strings. The preview fails on `inf` and `nan`, and it can't tell `1` from `1.0`.

## Report

Skip empty sections.

```text
Drift:     <n> live keys not in the repo (table above); recommend adding <list>
Defaults:  <fixed comments, dropped keys, deprecated keys, unresolved defaults, with source links>
Unapplied: <n> changes; run `dot merge codex`, then rerun the comparison
Removals:  <live keys the user must delete by hand>
```

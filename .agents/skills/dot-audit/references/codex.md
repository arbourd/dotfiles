# Codex settings audit

Compare `config/agents/codex/config.toml` with `~/.codex/config.toml` and the installed release defaults.

## Rules

- If you need a masked value, ask the user.
- The repo file holds only non-default values. Put `# Default: <value>` directly above each key. For an unset default, write `unset`. Exceptions: `approval_policy`, `approvals_reviewer`, and `sandbox_mode` stay together for auto mode, and `tui.status_line_use_colors` is kept by choice.
- Marketplace and plugin tables need no default comment. Keep a marketplace's `source`, including `.git`, directly before `ref` for Renovate.

## Procedure

1. Run the comparison with Nushell and Go from the checkout you want to audit. The script calls the checkout’s `go run ./cmd/dot merge codex --dry-run` and prints three sections.
   - Unapplied: every change the merge would make, as live → merged.
   - Live drift: live keys the repo file lacks, including nested entries.
   - Merge risks: the Unapplied lines that lose live data.

   ```bash
   nu .agents/skills/dot-audit/scripts/codex.nu
   ```

2. List each Live drift key in a table with its live value, default, and whether it is machine-specific.
   Add only the keys the user wants, with a `# Default: ...` comment.
   Flag auth, local paths, secrets, and tokens as machine-specific.
   Recommend leaving those keys out of the repo.
   When unsure, ask the user.

3. List the live entries that each Merge risks line removes or replaces.
   Ask the user to decide each risk before you recommend the merge.

4. Run `codex --version` to identify the release for the defaults review.
   For each repo key and each drift key, read its default in these docs:
   - https://learn.chatgpt.com/docs/config-file/config-reference.md
   - https://learn.chatgpt.com/docs/config-file/config-sample.md

   Compare each default with the source or settings schema in https://github.com/openai/codex at the installed release tag. The docs lag releases. If the docs disagree with the source or say nothing, use the source.
   - Fix a `# Default: ...` comment that does not match.
   - Drop a key whose value equals its default, except the deliberate ones in Rules.
   - If a key is deprecated, removed, or renamed, ask before switching to the replacement the docs name. Tell the user to delete the old key from the live file too.
   - If a default stays unresolved, keep the key and say what evidence is missing.

5. If the report calls for live changes, give the user these steps:
   1. Delete the live keys marked for removal.
   2. Apply the [Merge risks rule](../SKILL.md#merge-risks) before recommending `dot merge codex` for Unapplied entries or repository configuration edits.
   3. Rerun the comparison.

   After the user applies changes, report any remaining Unapplied and Merge risks entries. List requested removals that still appear in Live drift.

## Merge model

- **Live file:** Codex writes to it too (project trust, notices, model choices). `scripts/codex.nu` hides those keys from Live drift through `LOCAL_KEYS`. Extend that set only for keys that never belong in the repo.
- **Merge:** `dot merge codex` parses TOML in Go and deep merges it, with the repo winning. The audit uses the read-only preview from the same Go merge code. Tables merge key by key. Arrays and scalars replace wholesale. The merge strips all comments from the live file. There is no null-delete, so removing a key from the repo leaves it live, including entries inside marketplace and plugin tables.

## Known limits

The JSON preview represents TOML dates and times as strings, and the report compares them as strings. The preview fails on `inf` and `nan`, and it can't tell `1` from `1.0`.

## Report

```text
Live drift:  <count and keys, with recommendations>
Merge risks: <count and what each change removes or replaces>
Defaults:    <findings and sources from the defaults review>
Unapplied:   <count and remaining changes>
Follow-up:   <pending user actions and the command to rerun the comparison>
```

---
name: orca-settings
description: Check Orca settings for live drift, stale defaults, and unapplied changes.
disable-model-invocation: true
---

# orca-settings

Compare `orca/settings.jsonc` with the live profile database and the installed Orca defaults.

## Rules

- The repo file holds only non-default values. Comment each key `// Default: <value>.`, or `// Default: unset.`
- Add live or new default settings only when the user wants them. Resolve differences between repo and live values with the user before applying.
- The user runs `dot merge orca` from a terminal outside Orca after quitting Orca. The merge skips while Orca runs because Orca overwrites settings on quit, and skips inside Orca's terminal.

## Procedure

1. Run the comparison. It is read-only and safe while Orca runs. It prints Our keys, Live drift, and new default keys absent from the database.

   ```bash
   bun .agents/skills/orca-settings/scripts/compare.js
   ```

2. **Defaults.** Check each `// Default: ...` comment against the default shown under Our keys and fix mismatches; the script can't read comments. Act on the flags:
   - `equals default`: drop the key.
   - `not in defaults`: determine whether the key is unset by default (e.g. `terminalColorOverrides`) or was removed or renamed. For a removed or renamed key, set it to `null` so the merge deletes it from the db.
   - `null still has a value`: either not applied yet, or Orca repopulated the key. Rerun after the user applies (step 5); if it persists, drop the key, but first ask the user whether the repopulated entries are intentional.
   - `db differs`: the edit may be unapplied, or the user may have changed it in Orca's UI. Show each key, repository value, and live value and ask which is intended. If the live value wins, update `settings.jsonc`, or drop the key if it equals the default; otherwise the user applies it in step 5. Resolve changes to `settings.jsonc` made during the session with the user too.

3. **Drift.** Show settings absent from `settings.jsonc` as a table of key, live value, and default. Add only the ones the user wants.
   Dotted keys (`voice.enabled`) nest as objects. If a live key sits under one of our `null` keys (`agentDefaultArgs.antigravity`), replace the `null` with the value.

4. **New defaults.** Show default keys absent from the database as a table of key and default, adding only the ones the user wants.

5. **Applied.** If there are `db differs` or `null still has a value` flags, or you edited `settings.jsonc`, run `tests/run`, then ask the user to apply the merge and rerun step 1. Resolve remaining flags with the user. The audit is done when every drift and new default line has been decided and the repo values are applied.

## Merge model

- **Live database:** Orca writes to it too. `compare.js` hides Orca-managed state from Live drift through `INTERNAL_KEY`; extend it if more such noise appears.
- **Merge:** JSON merge patch, repo winning. Objects merge key by key. Arrays and scalars replace wholesale. A `null` in the repo deletes the live key; removing a key from the repo leaves it live.

## Known limits

The comparison truncates values to 70 characters. Inspect the full values before asking the user to resolve a difference. Orca's defaults come from its bundled JS; if `scripts/defaults.js` fails because a default depends on a stub, update the script to supply the real module.

## Report

Skip empty sections.

```text
Drift:        <n> live keys not in the repo (table above); recommend adding <list>
Defaults:     <fixed comments, dropped keys, removed or renamed keys, new defaults>
Unapplied:    <n> differences; run `dot merge orca`, then rerun the comparison
```

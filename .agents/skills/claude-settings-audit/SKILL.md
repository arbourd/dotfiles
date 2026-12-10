---
name: claude-settings-audit
description: Check Claude settings for live drift, bad merges, and unapplied changes.
disable-model-invocation: true
---

# claude-settings-audit

Compare `config/agents/claude/settings.jsonc` with `~/.claude/settings.json` and `config/agents/claude/config.jsonc` with `~/.claude.json`.

## Rules

- Get approval before editing repo settings. The user runs `dot merge claude`.
- Read live settings through `compare.nu`. It masks by key name, so check commands, arguments, and URLs for secrets before reporting. Ask the user for any masked value you need.
- Keep secrets and machine-specific settings out of the shared repo.
- The repo files hold only settings we chose to set, each with a `// Default: ...` comment. A key equal to its default is deliberate; leave it.
- A key goes in `config.jsonc` if the docs list it under "Global config settings" (https://code.claude.com/docs/en/settings-reference), since Claude Code reads those only from `~/.claude.json` and ignores them in `settings.json`. Every other key goes in `settings.jsonc`.

## Procedure

1. Run the comparison with Nushell and Go from the checkout you want to audit. The script calls the checkout’s `go run ./cmd/dot merge claude --dry-run` and prints these sections for each file pair.
   - Unapplied: every change the merge would make, as live → merged.
   - Live drift: live keys the repo file lacks.
   - Merge risks: the Unapplied lines that lose live data.

   ```bash
   nu .agents/skills/claude-settings-audit/scripts/compare.nu
   ```

2. **Drift.** For each live key the repo file lacks, including entries nested under keys we set (a plugin the repo dropped stays enabled, since the merge never deletes), show a table of key, live value, default, and machine-specific. Add only the ones the user wants. Flag these as likely machine-specific and recommend leaving them out:
   - status lines installed by other tools;
   - auth and endpoints: `awsAuthRefresh`, `otelHeadersHelper`, and `env` entries such as `ANTHROPIC_BASE_URL`, `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, proxy and `CLAUDE_CODE_USE_*` variables;
   - model pins tied to an account or gateway: `ANTHROPIC_DEFAULT_*_MODEL`, `modelSettings`;
   - local paths, and anything holding a secret or token.

   A top-level key that is app state or machine-specific, not a setting, belongs in that file's list in `scripts/denylist.json`, not the repo file. Suggest each such key to the user and add it on approval. When unsure, ask. Comment each key you add `// Default: <value>.`, or `// Default: unset.`

3. **Merge safety.** Every Merge risks line is live data the merge would lose: an array that drops live entries, a `null` that deletes a live key, or a type change that replaces an object or array. For each, ask whether the user wants the loss. Usually the fix is to add the live entries to the repo array, or drop the `null`. A risk under `hooks` is always a bug: remove the key (see Merge model).

4. **Applied.** Each Unapplied line is a change `dot merge claude` hasn't made yet. If there are any, or if you edited a repo file, run `tests/run`, then tell the user to run `dot merge claude` and rerun step 1. A running Claude Code can overwrite a live file from memory, so a key may reappear as Unapplied after merging: rerun the merge. The audit is done when Unapplied and Merge risks are `(none)` in both blocks and the user has decided every drift line.

5. **Docs check (optional, after a Claude Code upgrade).** For each key in both repo files, read its **Default** line in https://code.claude.com/docs/en/settings-reference. Claude Code ships no defaults file.
   - Fix a `// Default: ...` comment that doesn't match (`unset` for anything the docs call unset). Check nested keys the docs default separately, such as `autoUpdate` under `extraKnownMarketplaces`.
   - If a key is deprecated, removed or renamed, ask before switching to the replacement the docs name. Removing a key from the repo doesn't remove it from the live file, so tell the user to delete it there too.

   If the fetch truncates the page, read it in chunks.

## Merge model

- **Live files:** Claude Code writes to them too (`/config`, `/model`, `/plugin`), and other tools install `hooks` in `settings.json`. `~/.claude.json` is mostly app state (history, counters, per-project data), which `compare.nu` hides from Live drift.
- **Merge:** `dot merge claude` parses JSONC and applies JSON Merge Patch (RFC 7396), with the repo winning. The audit uses the read-only preview from the same Go merge code. Objects merge key by key. Arrays and scalars replace wholesale. A `null` in the repo deletes the live key, but removing a key from the repo leaves it live.
- **Why `hooks` never goes in `settings.jsonc`:** the merge would replace the live array and wipe hooks installed by other tools. A test in `tests/repo_config_test.nu` enforces this.

## Known limits

The Go preview preserves JSON number literals. Nushell can lose precision when reporting integers outside the signed 64-bit range and can treat equivalent numeric forms such as `1` and `1.0` as equal.

## Report

Skip empty sections.

```text
Drift:       <n> live keys not in the repo (table above); recommend adding <list>
Merge risks: <n> (what each would lose)
Unapplied:   <n> changes; run `dot merge claude`, then rerun the comparison
Docs check:  <fixed comments, deprecated keys, or "not run">
```

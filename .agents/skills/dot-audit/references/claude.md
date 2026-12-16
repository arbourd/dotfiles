# Claude settings audit

Compare `config/agents/claude/settings.jsonc` with `~/.claude/settings.json` and `config/agents/claude/config.jsonc` with `~/.claude.json`.

## Rules

- If you need a masked value, ask the user.
- The repo files hold only settings we chose to set, each with a `// Default: ...` comment. A key equal to its default is deliberate; leave it.
- A key goes in `config.jsonc` if the docs list it under "Global config settings" (https://code.claude.com/docs/en/settings-reference), since Claude Code reads those only from `~/.claude.json` and ignores them in `settings.json`. Every other key goes in `settings.jsonc`.

## Procedure

1. Run the comparison with Nushell and Go from the checkout you want to audit. The script calls the checkout’s `go run ./cmd/dot merge claude --dry-run` and prints these sections for each file pair.
   - Unapplied: every change the merge would make, as live → merged.
   - Live drift: live keys the repo file lacks.
   - Merge risks: the Unapplied lines that lose live data.

   ```bash
   nu .agents/skills/dot-audit/scripts/claude.nu
   ```

2. List each Live drift key in a table, including nested keys.
   Include the live value, default, and whether the key is machine-specific.
   Removing a key from the repo leaves its live value in place.
   Add only the keys the user wants. Flag these as likely machine-specific and recommend leaving them out:
   - status lines installed by other tools;
   - auth and endpoints: `awsAuthRefresh`, `otelHeadersHelper`, and `env` entries such as `ANTHROPIC_BASE_URL`, `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN`, proxy and `CLAUDE_CODE_USE_*` variables;
   - model pins tied to an account or gateway: `ANTHROPIC_DEFAULT_*_MODEL`, `modelSettings`;
   - local paths, and anything holding a secret or token.

   A top-level key that is app state or machine-specific, not a setting, belongs in that file's list in `scripts/claude-denylist.json`, not the repo file. Suggest each such key to the user and add it on approval. When unsure, ask. Comment each key you add `// Default: <value>.`, or `// Default: unset.`

3. Ask whether the user accepts the loss in each Merge risks line.
   The merge can drop array entries, delete a key with `null`, or replace an object or array.
   To preserve live data, add the live entries to the repo array or remove the repo's `null`.
   If a risk affects `hooks`, remove the key from the repo file with approval (see Merge model).

4. After a Claude Code upgrade, offer to review defaults.
   If the user opts in, read the Default line for each key in both repo files in https://code.claude.com/docs/en/settings-reference.
   Claude Code ships no defaults file.
   - Fix a `// Default: ...` comment that doesn't match (`unset` for anything the docs call unset). Check nested keys the docs default separately, such as `autoUpdate` under `extraKnownMarketplaces`.
   - If a key is deprecated, removed or renamed, ask before switching to the replacement the docs name. Removing a key from the repo doesn't remove it from the live file, so tell the user to delete it there too.

   If the fetch truncates the page, read it in chunks.

5. Follow the [Merge risks rule](../SKILL.md#merge-risks) before you recommend `dot merge claude`.
   Recommend it for Unapplied entries or repository configuration edits only when the rule permits it.
   After the user applies changes, rerun the comparison.
   Report any remaining Unapplied or Merge risks entries in either block.
   A running Claude Code can restore live values from memory. If a key reappears as Unapplied, repeat step 5.

## Merge model

- **Live files:** Claude Code writes to them too (`/config`, `/model`, `/plugin`), and other tools install `hooks` in `settings.json`. `~/.claude.json` is mostly app state (history, counters, per-project data), which `scripts/claude.nu` hides from Live drift.
- **Merge:** `dot merge claude` parses JSONC and applies JSON Merge Patch (RFC 7396), with the repo winning. The audit uses the read-only preview from the same Go merge code. Objects merge key by key. Arrays and scalars replace wholesale. A `null` in the repo deletes the live key, but removing a key from the repo leaves it live.
- **Why `hooks` never goes in `settings.jsonc`:** the merge would replace the live array and wipe hooks installed by other tools. A test in `tests/repo_config_test.nu` enforces this.

## Known limits

The Go preview preserves JSON number literals. Nushell can lose precision when reporting integers outside the signed 64-bit range and can treat equivalent numeric forms such as `1` and `1.0` as equal.

## Report

```text
Live drift:  <count and keys, with recommendations>
Merge risks: <count and what each change removes or replaces>
Defaults:    <findings and sources from the defaults review>
Unapplied:   <count and remaining changes>
Follow-up:   <pending user actions and the command to rerun the comparison>
```

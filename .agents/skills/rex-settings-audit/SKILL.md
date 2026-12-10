---
name: rex-settings-audit
description: Check Rex preferences for drift, unapplied changes, and stale defaults.
disable-model-invocation: true
---

# Rex settings audit

Run the read-only comparison from the repo root.

```bash
nu .agents/skills/rex-settings-audit/scripts/compare.nu
```

- **Unapplied.** Ask whether to keep the repo or live value for each key. If the user picks the live value, update the repo after approval.
- **Live drift.** List each key in a table with its live value, default, and whether it is machine-specific. Recommend leaving out data blobs, IDs, window frames, keyboard layouts, server routes, and machine-specific paths. Ask when unsure. Add only the keys the user approves.
- **Missing defaults.** Check these keys along with every other repo key and every drift key.

## Check defaults

Read the installed version with `defaults read /Applications/Rex.app/Contents/Info.plist CFBundleShortVersionString`. Match keys to settings in the [Mac settings reference](https://www.superlogical.com/rex/docs/reference/mac-settings.md) or search `https://www.superlogical.com/rex/docs/search.json?q=<setting>`. The docs use setting names and may omit defaults.

Use a default only if the docs state it or the user confirms it in a fresh install. If neither source confirms it, keep the repo line and its comment and say what evidence is missing.

Get approval before editing `config/rex/defaults.sh`. Fix missing or stale comments, drop values that match their defaults, and ask before replacing deprecated, removed, or renamed keys. Keep one `defaults write` line per key, sorted by key, with `# Default: <value>` directly above it. Use `unset` if the default is unset. Match the live type with `-string`, `-bool`, `-int`, or `-float`.

## Report and apply

Summarize which values to keep, which drift keys to add, and what changed in the repo. Cite the sources for confirmed defaults, list unresolved defaults and live keys to remove, and skip empty sections.

Run `tests/run` if the comparison shows unapplied values or you edited the repo. Read live preferences through the comparison script and leave all live changes to the user.

1. Quit Rex so it cannot rewrite preferences on exit.
2. For each key marked for removal, run `defaults delete com.superlogical.rex <key>`. Removing a repo line leaves the live key in place.
3. Run `dot merge rex` to apply the repo values.
4. Rerun the comparison. The audit is done when Unapplied and Missing defaults are empty and the user has decided every drift key.

# Rex settings audit

Run the read-only comparison from the repo root.

```bash
nu .agents/skills/dot-audit/scripts/rex.nu
```

- Ask which value to keep for each Unapplied key. Update the repo if the user approves keeping the live value.
- List Live drift keys with their live value, default, and whether they are machine-specific.
  Recommend leaving out data blobs, IDs, window frames, keyboard layouts, server routes, and machine-specific paths.
  Ask when unsure. Add only approved keys.

## Check defaults

Read the installed version with `defaults read /Applications/Rex.app/Contents/Info.plist CFBundleShortVersionString`.
Look up each repo and Live drift key by setting name in the [Mac settings reference](https://www.superlogical.com/rex/docs/reference/mac-settings.md).
If needed, search `https://www.superlogical.com/rex/docs/search.json?q=<setting>`.

Use defaults from the docs or a fresh install that the user checked.
If a default is unknown, keep the repo line and comment.
Report the missing evidence.

In `config/rex/defaults.sh`, fix missing or stale comments and drop values that match their defaults.
Ask before replacing deprecated, removed, or renamed keys.
Keep one `defaults write` line per key and sort the lines by key.
Put `# Default: <value>` above each line.
Use `unset` for an unset default.
Match the live type with `-string`, `-bool`, `-int`, or `-float`.

## Report and apply

1. After repo edits or live changes by the user, rerun the comparison.
2. Report repo edits, cite confirmed defaults, and list remaining Unapplied values and Missing defaults.
   Flag decisions that still need the user's input.
   List approved removals that still appear in Live drift.
3. If the user approved live key removals, ask them to quit Rex before deleting keys.
   Give them `defaults delete com.superlogical.rex <key>` for each approved removal.
   Removing a repo line leaves the live key in place.
4. If Unapplied contains entries and the user approved them all, tell the user to run `dot install rex`.
   If the command reports that Rex has no preferences yet, tell the user to launch Rex once.
   Then ask them to run `dot install rex` again.

# Skills drift audit

Compare `config/agents/sage.yaml` with `~/.agents/sage.yaml`, `~/.agents/skills` and `~/.claude/skills`.

## Rules

- Before recommending `dot apply`, follow [Merge risks](../SKILL.md#merge-risks). The merge replaces live entries by name and preserves live-only skills. The user runs `sage sync` to install the resulting manifest.
- Pin new entries to a tag or commit. List upstream tags with `git ls-remote --tags <repo>`. If the repository has no tags, use the latest commit on `main`.

## Procedure

1. Run the read-only comparison from the checkout root.

   ```bash
   nu .agents/skills/dot-audit/scripts/skills.nu
   ```

2. Show one table per nonempty section with the name, suggestion and reason. Account for every row.
   - **Not in repo:** the skill appears only in the live manifest. Suggest `add to sage.yaml` with a pin for shared skills, or `sage skills remove <name>` for retired skills.
   - **Not installed:** the skill appears only in the repository manifest. Suggest `dot apply` and `sage sync`, or `remove from sage.yaml` for retired skills.
   - **Different:** the source repository, local source, path or ref differs. A remote entry with `(no ref)` follows the default branch. Suggest `dot apply` and `sage sync` to restore the repository pin, or update the repository pin to the intended version.
   - **Unmanaged:** a real skill directory exists outside Sage management. In `~/.claude/skills`, a real directory blocks a Sage link of the same name. Suggest `leave` for skills managed by another tool, such as `rex`. Otherwise suggest adding a pinned entry to the repository or moving the directory to the trash.

3. After the user approves changes to `sage.yaml`, edit the approved entries.
   Keep the existing order and indentation. Run `go generate ./...` and `tests/run`.
4. After the approved changes, rerun the comparison. Report each approved change that still appears as drift and the live actions required to resolve it.

## Known limits

The first three sections compare manifest entries. Use directory evidence when reporting actual installation status.

## Report

```text
Not in repo:   <n>; recommend adding <list>, removing <list>
Not installed: <n>; recommend installing <list>, removing from sage.yaml <list>
Different:     <n>; recommend <action> for <list>
Unmanaged:     <n>; recommend leaving <list>, trashing <list>, adding <list>
Follow-up:     <pending user actions and the command to rerun the comparison>
```

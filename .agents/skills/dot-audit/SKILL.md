---
name: dot-audit
description: Audit drift between this repository and the live machine.
argument-hint: <claude|codex|homebrew|rex|skills>
disable-model-invocation: true
---

# dot-audit

Invoke as `$dot-audit <target>`. Audit one target per run.
If the target is missing or invalid, ask the user to pick one.
Read the selected reference. Follow its procedure from the checkout root.

- [`claude`](references/claude.md)
- [`codex`](references/codex.md)
- [`rex`](references/rex.md)
- [`homebrew`](references/homebrew.md)
- [`skills`](references/skills.md)

## Shared rules

- Get approval before editing repository files.
- Do not change the live machine. Give the user the commands for recommended live changes.
- Read live values through the comparison script. The Claude and Codex scripts use the read-only `cmd/merge-preview` program. Review commands, arguments, and URLs for secrets before reporting.
- Keep secrets and machine-specific values out of the repository.
- If you edit a repository file, run `tests/run`.
- In the report, skip empty sections.

## Merge risks

`dot apply` merges the Antigravity, Claude, Codex, and Sage configuration together.
Before you recommend it, run both `scripts/claude.nu` and `scripts/codex.nu`, even if the audit covers one app.
Run `scripts/skills.nu` and compare matching live and repository skill entries for fields that the repository replaces.
If you edited the repository configuration, rerun all three comparisons.
Ask the user to preview the full apply plan with `dot diff`.
Recommend `dot apply` only if the user accepted every loss in the latest comparisons, including Sage skill changes.
If any risk lacks acceptance, list the open risks as blockers.

## Finish the report

Account for every finding in the selected reference. For each finding, record
the decision, the recommendation that needs a decision, or the missing evidence.
List pending user actions and give the command for a follow-up comparison.
Return the report when it covers every finding.

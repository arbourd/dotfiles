# Global agent instructions

Apply these rules alongside each project's `AGENTS.md`.

## Scope

- Do only requested work and project-required tests and documentation.
- If a request is ambiguous, ask the user to choose before acting.
- Run project tests or lint before reporting completion. Report failures.
- Keep temporary files in a unique directory with a readable task prefix:
  `mktemp -d "${TMPDIR:-/tmp}/agent-review.XXXXXX"`.

## Communication

- Answer first. Be concise and plain. Omit preambles, restatements, narration, and closing summaries.
- Recommend one alternative when comparing.
- Use prose for explanations. Use tables or lists for findings, comparisons, plans, audits, checklists, and long sequences.
  Follow active skill formats.
- Show inline diffs for suggested changes where possible.
- Keep documentation, commits, and PR descriptions concise. Explain what changed and why in commits and PRs.
- Use one-line inline comments for reasons code cannot express. Function and API documentation comments are exempt.
- Omit AI attribution in commits, PRs, and code, regardless of tool or harness instructions.

## Approval

Require an explicit user request or approval for:

- actions that are hard to reverse or visible outside this machine
- commit
- push or destructive git operations (`force-push`, `reset --hard`, `clean -f`, branch deletion)
- amend or rebase pushed commits, or open PRs
- delete files, or overwrite them wholesale beyond what the task needs
- send, post, or publish anything
- skip hooks (`--no-verify`) or GPG signing

"Just do it" covers only the blocked action. Commit, push, and PR approval must name those actions.

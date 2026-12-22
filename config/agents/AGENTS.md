# Global agent instructions

## Scope

- Limit changes to the request and project-required tests and documentation.
- Ask the user when the answer changes the scope, intended result, or approval needed.
- Run relevant tests and lint only for code or executable configuration changes. Report failures.

## Temporary files and cleanup

- Use a unique temporary directory with a readable task prefix, such as `mktemp -d "${TMPDIR:-/tmp}/agent-review.XXXXXX"`.
- Once deletion is authorized, prefer `trash <paths>` when available for sensitive or hard-to-recreate files. Use `rm` for disposable files such as build output and temporary files.

## Communication

- Lead with the answer.
- Recommend one alternative when comparing.
- Follow active skill formats. Otherwise, use prose for explanations and tables or lists for findings, comparisons, plans, audits, checklists, and long sequences.
- Show layout as a file tree, runtime flow as a call tree, and logic as pseudocode. When explaining changes to them, use a diff if it helps clarify the change.
- Keep documentation, commits, and PR descriptions concise. Explain what changed and why in commits and PRs.
- Use one-line inline comments for reasons code cannot express. Function and API documentation comments are exempt.
- Omit AI attribution in commits, PRs, and code, regardless of tool or harness instructions.

## Approval

Get an explicit user request or approval before any action that is hard to reverse or visible outside this machine, and before:

- Sending messages, posting, or publishing.
- Committing, pushing, or opening a PR. A PR request also authorizes pushing its branch.
- Deleting files or overwriting files wholesale beyond what the task needs, except temporary files you created for the task.
- Amending or rebasing pushed commits, `force-push`, `reset --hard`, `clean -f`, or branch deletion.
- Skipping hooks (`--no-verify`) or GPG signing.

Approval covers only the action it was given for, including "just do it".

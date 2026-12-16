# Global agent instructions

Apply these rules alongside each project's `AGENTS.md`.

## Scope

- Limit changes to the request and project-required tests and documentation.
- Ask the user when the answer changes the scope, intended result, or approval needed.
- Run relevant tests and lint only for code or executable configuration changes. Report failures.

## Temporary files and cleanup

- Use a unique temporary directory with a readable task prefix, such as `mktemp -d "${TMPDIR:-/tmp}/agent-review.XXXXXX"`.
- Once deletion is authorized, prefer `trash <paths>` when available for sensitive or hard-to-recreate files. Use `rm` for disposable files such as build output and temporary files.

## Communication

- Lead with the answer and include only the details the reader needs.
- Recommend one alternative when comparing.
- Follow active skill formats. Otherwise, use prose for explanations and tables or lists for findings, comparisons, plans, audits, checklists, and long sequences.
- Explain layout with a file tree, runtime flow with a call tree, and logic with pseudocode. When the reader needs to see what changed, show a diff of that tree or pseudocode. Include only enough context to make the change clear.
- Keep documentation, commits, and PR descriptions concise. Explain what changed and why in commits and PRs.
- Use one-line inline comments for reasons code cannot express. Function and API documentation comments are exempt.
- Omit AI attribution in commits, PRs, and code, regardless of tool or harness instructions.

## Approval

Get an explicit user request or approval before taking an action that is hard to reverse or visible outside this machine. This includes sending messages, posting, publishing, deleting files, and overwriting files wholesale beyond what the task needs.

An agent can delete temporary files it created for the current task.

Also get explicit approval before amending or rebasing pushed commits, running destructive Git operations (`force-push`, `reset --hard`, `clean -f`, branch deletion), or skipping hooks (`--no-verify`) or GPG signing.

Commit, push, or open a PR only with the user's request or approval. A request to open a PR also authorizes pushing its branch. For other actions, "just do it" covers only the action currently awaiting approval.

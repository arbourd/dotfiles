---
name: git-tmp
description: Use git tmp when writing, finding, handing off, or cleaning up working documents, or choosing where to put scratch files in a Git worktree.
---

# git-tmp

`git tmp` manages a local `.tmp/` store for each Git worktree. Use the worktree that owns the work for writes, pins, and cleanup.

## Write

1. Group each piece of work in its own folder named for the work, such as `auth-refactor/` or `pr-412-review/`. Keep one writer per file and put responses in a separate file.
2. Run `git tmp path <folder>/<file>` and write to the absolute path it prints. If path resolution fails, give the user the error and ask where to write.
3. Tell the user the absolute path after saving the document. If sharing it as a handoff, follow [Hand off](#hand-off) before sending the path.

| File | Contents |
| --- | --- |
| `spec.md` | What to build and why |
| `plan.md` | Ordered steps |
| `todo.md` | Checklist using `- [ ]` |
| `review-<who>.md` | One reviewer's findings, such as `review-claude.md` or `review-lint.md` |
| `notes.md` | Other working notes |

## Read

Open the absolute path from the handoff. If you need to find it, run `git tmp ls --all` or inspect a known worktree with `git -C <worktree> tmp ls`. Open the document in the store where you found it. Leave the store and pins untouched when reading.

## Hand off

Run `git tmp pin <folder>` before sending the reader the absolute document path. The agent that pins the folder owns its release. The pin owner can run `git tmp unpin <folder>` after all intended readers confirm they no longer need the documents or when the user directs it. Otherwise, leave the pin for the user to release.

## Close

Save durable documents in their intended repository locations before cleanup. Run `git tmp rm <folder>` for the unpinned work folder. Leave a pinned folder available until its pin owner or the user releases it.

## Choose a scratch location

Use the worktree store for material a person might review, including logs, small downloads, and scratch scripts. Use a unique system temporary directory for the cases below, for example `mktemp -d "${TMPDIR:-/tmp}/git-tmp.XXXXXX"`.

| Use a system temporary directory for | Reason |
| --- | --- |
| Work outside a Git repository | There is no worktree store |
| Secrets such as tokens, keys, or decrypted files | People and agents can read working documents in the store |
| Sockets, pipes, lock files, and PID files | These are runtime files, and macOS limits socket path length |
| Untrusted code or bulk output such as cloned repositories, extracted archives, build output, or large downloads | Untrusted trees can contain instructions agents load, and bulk output enlarges worktrees and backups |

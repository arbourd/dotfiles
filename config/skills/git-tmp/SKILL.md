---
name: git-tmp
description: Manage working documents in a Git worktree. Use to write, find, hand off, or clean up temporary plans, reviews, notes, and scratch files.
---

# git-tmp

Use the worktree that owns the work for writes, pins, and cleanup.

## Write

1. Give each piece of work its own folder, such as `auth-refactor/`. Keep one writer per file. Put responses in separate files.
2. Run `git tmp path <folder>/<file>` and save the document at the absolute path it prints. If resolution fails, report the error and ask where to write.
3. Give the user the absolute path after saving. For a handoff, [pin the folder first](#hand-off).

Use names such as `spec.md`, `plan.md`, `todo.md`, `review-<who>.md`, and `notes.md`.

## Read

Open the path from the handoff. If you need to find the document, use `git tmp ls --all` or `git -C <worktree> tmp ls`. Leave the document and pins in place.

## Hand off

Run `git tmp pin <folder>` before sharing the absolute path. The agent that pins the folder owns its release. That agent can run `git tmp unpin <folder>` when all intended readers confirm they are done or the user directs it. Otherwise, leave the pin in place.

## Close

Save durable documents in their intended location. Remove the unpinned work folder with `git tmp rm <folder>`. Keep pinned folders available until the pin owner or user releases them.

## Choose a scratch location

Use the worktree store for files a person might review, such as logs or scratch scripts. Use a unique system temporary directory for secrets, runtime files, untrusted trees, and bulk output. Use a system temporary directory when working outside a Git repository.

```sh
mktemp -d "${TMPDIR:-/tmp}/git-tmp.XXXXXX"
```

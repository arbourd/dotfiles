---
name: git-sync
description: Sync all local Git branches with their remotes or prune merged branches whose upstream is gone. Use when the user asks to update all local branches or prune merged branches.
---

# git-sync

## Run sync

Git can overwrite ignored untracked files during a fast-forward.

1. Select the target repository. Use `git sync` there or `git -C <dir> sync` from another directory.
2. Add `--prune` only when the user explicitly asks to delete merged branches. Pruning takes effect immediately and has no dry run.
3. Report updated and deleted branches, relevant warnings, and any error that stopped the run. A successful exit can include warnings. An error can follow changes to earlier branches.

## Handle warnings and errors

- If a remote fetch fails, report the remote and which branches could not update.
- If an update is skipped, report the branch and the reason. Include the worktree path when the warning names one.
- If Git warns about unpushed commits, compare the branch's upstream and push target. For a fork branch that tracks the base repository, suggest tracking its matching fork branch if that branch exists.
- If the main remote is missing or ambiguous, inspect remote HEADs and local default-branch tracking. If the intended remote is `origin` and its HEAD is missing or stale, suggest `git remote set-head origin -a`.

## Handle changes and recovery

Use `--autostash` when the user asks to save and reapply tracked changes in the current worktree. Use `--no-autostash` to override configured autostash. If reapplying a stash conflicts, use `git stash list` to identify the retained entry and report it with the branch and worktree.

If the user asks to recover a pruned branch, use the SHA after `was` in the deletion output with `git branch <name> <sha>`.

For pruning or recovery details, read `man git-sync`.

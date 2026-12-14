---
name: git-sync
description: Use when the user asks to sync, update, refresh, or pull all local branches, or to prune merged local branches.
---

# git-sync

## Run sync

1. Use `--prune` only if the user explicitly asks to prune or delete merged branches.
2. Run `git sync` with the selected flags in the target repository. From another directory, use `git -C <dir> sync`.
3. Report updated and deleted branches, actionable warnings, and any error that stops sync.

Sync writes warnings to stdout and errors to stderr. Exit status 0 can include warnings.
If sync exits 1, report any changes it already made. The first error stops the run.

## Handle warnings and errors

- If sync reports `could not find a remote with a HEAD ref that matches default branch tracking`, inspect each remote's HEAD ref and its default branch's local tracking configuration. If the intended main remote is `origin` and `origin/HEAD` is missing or points to a deleted branch, suggest `git remote set-head origin -a`.
- If sync reports `multiple remotes are tracked by their default branches`, report the matching remotes and their local branches.
- If sync warns `could not fetch <remote>`, report the fetch error and list the local branches that track that remote.
- If sync skips a branch with unpushed commits or diverged history, report the branch and the reason.
- If a worktree blocks an update, report the branch, worktree, and reason from the warning.
- Git can overwrite ignored untracked files during a fast-forward. Git blocks overwrites of other untracked files.

## Autostash

Use `--autostash` to save and reapply tracked changes in the current worktree.
Use `--no-autostash` to disable it. Without either flag, sync uses `merge.autoStash`, which defaults to off.

If Git reports an autostash conflict, the branch stays updated and Git keeps the stash entry.
Run `git stash list` in the target repository to identify the entry.
Report the entry, branch, and worktree.

## Pruning

`--prune` force-deletes branches whose upstream is gone from their tracked remote and whose changes are in the main remote's default branch.
Deletion takes effect immediately. There is no dry run.
To restore a branch, use `git branch <name> <sha>` with the `was <sha>` from the deletion output.

If remote selection fails or you need pruning or recovery details, read `git sync --help`.
For the supported flags, run `git sync -h`.

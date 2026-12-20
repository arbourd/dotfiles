---
name: git-get
description: Clone a Git repository from a URL or host/owner/repo into the standard clone root when the user gives no destination. Use even if the user says git clone.
---

# git-get

## Clone

1. Use the URL or `host/owner/repo`. If the host is missing, ask which host to use. If the user names a destination or needs clone options such as `--depth`, use `git clone`.
2. Run `git get -- "<repo>"` and check the exit status before using the result. The local path is the only stdout output. Progress and verbose output go to stderr.
3. Report the path or use it for the next task. If the repository already exists, `git get` prints its path without fetching or updating it.

```sh
dir=$(git get -- "github.com/owner/repo") && cd "$dir"
```

A host and path without a scheme use HTTPS unless Git rewrites the URL. Use `git@host:owner/repo` when the user needs SSH.

## Handle errors

Report clone errors. Leave existing destination files and Git configuration in place.

If `git get` is unavailable, resolve the clone root from `GETPATH`, then `git config --global --get get.path`, then `~/src`. Expand `~` and use the `<root>/<host>/<path>` layout with the trailing `.git` removed. Run `git clone -- "<url>" "<destination>"`.

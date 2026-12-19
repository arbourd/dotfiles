---
name: git-open
description: Get a link or permalink to a Git repository, file, folder, line, commit, pull request, merge request, or issue. Open the page if the user asks for a browser.
---

# git-open

## Get a link

1. Run in the target repository or use `git -C <dir> open`. Add `-R <name>` if the user names a remote.
2. Select one target from the table.
3. Pass `-n` and return the printed URL verbatim. Launch the browser only if the user asks and the workspace permits it.

| Target | Arguments |
| --- | --- |
| Repository home | No target or ref |
| File or folder | `--path <path>` |
| Line or range | `--path main.go:42` or `--path main.go:42-50` |
| File at a fixed revision | `--path <file> -r <sha>` |
| Commit | `--commit <sha>` |
| Pull request or merge request | `--pr <number>` |
| Issue | `--issue <number>` |

Use explicit targets because an existing path can take precedence over a positional number or hash. For pull requests and issues, pass digits without a leading zero. Use `-r` only for file and tree URLs.

## Choose a ref

For a permalink to the current file revision, run:

```sh
git open -n --path main.go:42 -r "$(git rev-parse HEAD)"
```

Without `-r`, file and tree links use the current branch or the detached HEAD commit. Use the ref as it appears on the remote. Unpushed refs or paths can return a 404. Line numbers refer to the file at the selected ref.

A literal path such as `main.go:42` takes precedence over a line suffix. An outside path or the repository root selects the tree at the ref.

## Handle errors

Report the command error. If a self-hosted remote needs provider configuration, read the configuration section of `man git-open` before suggesting keys.

---
name: orchestrate
description: Use when the user asks to spin up a Codex, Claude, or other interactive agent, either on its own or to do a task. Use Rex to launch the agent.
---

## Select the Rex target

Read the `$rex` skill and load the guide from the installed Rex CLI. Use the host and layout the user requests. If the user names a remote host, put `-S HOST` before each Rex command.

In a Codex background session, `REX_BLOCK` and `rex whoami` can identify another pane. List sessions with `rex ls --json`. Inspect the matching session with `rex session inspect "$session_id" --json`. If the request refers to that session's focused pane, use the active window's `focused_block_id`. If several targets fit, ask the user. Pass the full session ID with `-s` and the full pane ID with `-b` wherever the command takes a pane.

If the user gives the agent a task, [prepare the handoff](#prepare-delegation) before launch.

## Launch

Use the requested agent CLI and project directory. If the layout is unspecified, open a tab. Name it after the CLI for a standalone launch or after the task for delegation.

```sh
rex window new -s "$session_id" "$tab_name" -c "$project_dir" --focus=false --json -- "$agent_cli"
rex split -s "$session_id" -b "$anchor_pane" --split="$direction" -c "$project_dir" --focus=false --json -- "$agent_cli"
```

Use the command for the requested layout. If the user asks to focus the new pane, use `--focus=true`. For a floating pane, inspect `session.new_layer` on the connected server and follow the Rex guide. If the server lacks that method, ask whether a tab works.

For tabs and splits, save the new pane ID from `.block_ids[0]`. If launch times out, inspect the session before retrying. For a standalone launch, report the session and pane once the agent opens. For delegation, record the pane ID in the run log.

## Prepare delegation

Choose an unused folder name that describes the work, such as `auth-refactor/` or `pr-412-review/`. In a Git worktree, read `$git-tmp`. Create the run directory with `git tmp path <folder>/`. If path resolution fails, follow the error guidance in `$git-tmp`.

Outside a Git worktree, use `mktemp -d "${TMPDIR:-/tmp}/orchestrate.XXXXXX"`. Use a location that both the controller and the workers can access. For a remote host, confirm that the project and handoff paths are accessible before launching.

In `run.md`, record the project path, Rex host and session ID, and each task's ID, dependencies, and absolute result path. Pin the work folder before handing off any paths from `git tmp`.

## Assign and monitor tasks

Wait for the agent's input prompt. If startup pauses for sign-in, trust, or approval, report the prompt. Send the task ID, scope, expected outcome, and any file ownership limits. Include the absolute paths to input notes and the assigned result, plus the [worker handoff](#worker-handoff) instructions.

Save the assignment text to `<task-id>.assignment.md` in the run directory. Set `assignment_file` to that path.

```sh
rex send -s "$session_id" -b "$worker_pane" < "$assignment_file" &&
  rex send-key -s "$session_id" -b "$worker_pane" enter
rex capture -s "$session_id" -b "$worker_pane" --trim --unwrap | tail -n 60
```

Look for the submitted message or signs that the agent started work. If the complete assignment remains in the input box, press Enter again and capture the pane. If submission is uncertain, inspect the pane before sending any more input. Record submission status in the run log.

Assign each independent task before waiting for its result. Assign dependent tasks once their required outputs exist. Poll outstanding result paths together and record each task's outcome. If a worker stalls, capture its pane. If a worker exits without a result, record and report the missing handoff.

## Follow up or finish

For a follow-up, reuse the worker pane with a fresh task ID and result path. On resume, read the run log and existing results. Inspect the pane before retrying an uncertain submission.

Report task outcomes, blockers, and the run directory. Leave worker panes open. Keep the run files if interrupted. Once the user authorizes cleanup, account for all handoffs and remove only this run's directory. For a directory from `git tmp`, follow the unpin and removal rules in `$git-tmp`.

## Worker handoff

When the task finishes or is blocked, write `<task-id>.draft.md` beside the assigned result path. Include the status, outcome, changed paths, verification results, and any blocker. Rename the draft to the assigned `<task-id>.result.md` path. Wait for follow-up.

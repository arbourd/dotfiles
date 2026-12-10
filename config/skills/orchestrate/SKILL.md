---
name: orchestrate
description: Launch interactive agent sessions in Rex or delegate tasks to them.
---

Read the `$rex` skill for terminal operations. Find the Rex session and any window or anchor pane that the requested layout needs. The anchor pane is the pane to split. If a required target is ambiguous, ask the user. Use explicit session and pane IDs for pane commands.

If the user only asks to launch an agent, follow [Launch](#launch). Name the tab after the CLI. Report the pane once it opens.

## Prepare delegation

If the project is a Git worktree, read the `$git-tmp` skill. Create an `orchestrate-<run-name>/` folder in the project store. Pin the folder before sending workers any path in it.

If the project is outside a Git worktree or `git tmp` fails, use `mktemp -d "${TMPDIR:-/tmp}/orchestrate.XXXXXX"`.

Keep a run log in the run directory. Record the project path, session ID, and run directory. Before launching workers, record each planned task's unique ID, scope, and dependencies.

## Launch

Use the interactive CLI that the user requests, such as `codex`, `agy`, or `claude`. For delegation, default to a tab named for the task. Leave focus where it is.

```sh
rex window new -s "$session_id" "$task_id" -c "$project_dir" --focus=false --json -- "$agent_cli"
```

For a split, use `rex split -s "$session_id" -b "$anchor_pane"` with the requested direction. Pass the same working directory, focus, JSON, and command arguments as for a tab. Both commands return the worker pane ID in `block_ids[0]`.

For a floating pane, use the connected server's `session.new_layer` API as described in the Rex guide. If the server lacks support for floating panes, tell the user. Use tabs in that case.

If you delegate tasks, record each worker's pane ID in the run log when it opens.

## Assign tasks

Include the task ID, scope, and expected outcome. Specify who can edit each shared file, if applicable. Give the worker the absolute result path and the [handoff instructions](#worker-handoff). Give other workers the absolute paths to any notes they need.

Record the result path in the run log. Record the assignment text. When the pane shows a ready prompt, send the assignment with `rex send`. Submit it with `rex send-key enter`. Capture the pane. If the text is still in the input box, press Enter again. Capture the pane again. Record each submission in the run log.

Launch and assign every independent task before waiting for results. If a task depends on other tasks, assign it once all required outputs exist.

## Collect results

Poll all outstanding result paths together. Read each result as soon as it appears. Record whether the task finished or is blocked. If a worker stalls, inspect its pane with `rex capture`. If a worker exits without a result, record the task as blocked. Report the missing handoff.

For a follow-up, use the same terminal with a fresh task ID and result path. Use the same steps to record and submit the new assignment. Report every task's outcome and any remaining blockers.

## Resume or clean up

If interrupted, report the run directory. Keep its files for resumption. On resume, read the run log and existing results. If a submission is uncertain, inspect the worker pane before resending the assignment.

Leave worker panes open. If cleanup is authorized, remove only this run's scratch directory. Do this after you account for all handoffs and follow-ups and report the durable outcomes. For a `git tmp` run directory, unpin and remove its folder as the `$git-tmp` skill describes.

## Worker handoff

When the task finishes or is blocked, write `<task-id>.draft.md` in the run directory. State whether the task finished or is blocked. Summarize the outcome. List the changed paths, the checks you ran, their results, and any blocker.

Rename the draft to the assigned `<task-id>.result.md` path in the same directory. The orchestrator reads the result as soon as it appears. Wait for a follow-up.

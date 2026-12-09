---
name: orchestrate
description: Launch interactive Codex, Antigravity, or Claude sessions in Rex, with optional task delegation.
---

If the user only asks to launch an agent, read `$rex` and use the Launch step. Use the CLI name as the tab name. Report the pane once it opens.

1. **Prepare.** Read the `$rex` skill for terminal operations. Resolve the Rex session and any window or anchor pane the requested layout needs. Use explicit session and pane IDs for pane commands. Ask if a required target is ambiguous. Create a run directory with `mktemp -d "${TMPDIR:-/tmp}/orchestrate.XXXXXX"`. Save the project path, session ID, and run directory in a run log. Before launching workers, log each planned task’s unique ID, scope, and dependencies.
2. **Launch.** Start each worker's interactive CLI (`codex`, `agy`, or `claude`). Default to a tab named for the task and leave focus where it is.

   ```sh
   rex window new -s "$session_id" "$task_id" -c "$project_dir" --focus=false --json -- "$agent_cli"
   ```

   For splits, use `rex split -s "$session_id" -b "$anchor_pane"` with the requested direction and the same working directory, focus, JSON, and command arguments. Both commands report the worker pane in `block_ids[0]`. For floating panes, use the connected server's `session.new_layer` API as described in the Rex guide. If unsupported, tell the user and use tabs. If you are delegating tasks, record each worker's pane ID in the run log when it launches.
3. **Assign.** Write one Markdown assignment per task with its scope, expected outcome, ownership of any shared files, task ID, absolute result path, and the worker handoff instructions below. Record the assignment and result paths in the run log. When the CLI is ready for input, use `rex send` to ask the worker to read the assignment at its absolute path and carry it out, then submit with `rex send-key enter`. Record each submission in the run log. Give peers absolute paths to any notes they need. Launch and assign every independent task before waiting for results. Assign dependent tasks once their prerequisites are available.
4. **Collect.** Poll all outstanding result paths together. Read each result as soon as it appears and record whether the task finished or is blocked. Use `rex capture` to inspect a stalled worker. If a worker exits without publishing a result, report the missing handoff as a blocker. For follow-ups, use the same terminal with a fresh task ID, assignment, and result path. Report each task's outcome and any remaining blockers.
5. **Resume or clean up.** If interrupted, report the run directory and leave its files for resumption. On resume, read the run log and existing results. Check the worker pane before resending any assignment whose submission is uncertain. Once all handoffs and follow-ups are accounted for and durable outcomes have been reported, remove only this run's scratch directory if cleanup is authorized. Leave worker panes open.

## Worker handoff

When the task finishes or is blocked, write `<task-id>.draft.md` in the run directory. State whether the task finished or is blocked, summarize the outcome, and include changed paths, checks and their results, and any blocker. Rename the draft to the assigned `<task-id>.result.md` path in the same directory so the orchestrator can read it as soon as it appears. Then reply with this standalone line, substituting the task ID, and wait for follow-up.

```text
ORCHESTRATE_DONE <task-id>
```

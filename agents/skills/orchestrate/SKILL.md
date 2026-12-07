---
name: orchestrate
description: Delegate tasks to interactive Codex, Antigravity, or Claude terminals and collect their handoffs.
disable-model-invocation: true
---

1. **Prepare.** Read `$rex` for terminal operations. Resolve the session ID and any pane or window IDs required by the chosen layout. Ask if a required target is ambiguous. Create a unique run directory with `mktemp -d "$project_dir/.tmp/orchestrate/run.XXXXXX"` after creating its parent. Give each task a unique ID within the run.
2. **Launch.** Start all requested workers before collecting results. Default to one tab per worker, named for its task. Start `codex`, `agy`, or `claude` in interactive mode so the same terminal accepts follow-ups. Record each worker's block ID alongside its task ID.

   ```sh
   rex window new -s "$session_id" "$task_id" -c "$project_dir" --focus=false --json -- "$agent_cli"
   ```

   For requested splits, use `rex split -s "$session_id" -b "$anchor_pane"` with the same working directory, focus, JSON, and command arguments. Both commands return the worker ID in `block_ids[0]`. For floating panes, use the connected server's `session.new_layer` API to create an interactive terminal in the requested window. Inspect its arguments and terminal block types as shown in `$rex`. If unsupported, tell the user and use tabs.
3. **Assign.** Write a Markdown assignment with the task scope, expected outcome, task ID, absolute result path, and worker handoff below. Once each CLI is ready, send its assignment path with `rex send` and submit it with `rex send-key enter`. Target both commands with the session and worker block IDs. Give peers absolute paths to notes they need. Use a separate file for each writer and keep scratch files out of commits.
4. **Collect.** Poll the result files for all outstanding tasks together. The published result file signals completion. Read it and mark that task collected as soon as it appears. Use `rex capture` with explicit targets to check on a worker or look for its completion line. If a worker exits before publishing, report the missing handoff as a blocker. Send follow-ups to the same terminal with a fresh task ID and result path.
5. **Retire.** After collecting all handoffs, finishing follow-ups that need the notes, and surfacing durable outcomes, remove only this run's directory. Keep interrupted runs until you resume collection or explicitly abandon them. Leave the panes open for the user.

## Worker handoff

When the task finishes or is blocked, write the outcome, relevant paths and checks, and any blocker to a draft in the run directory. Rename the draft to the assigned `<task-id>.result.md` path in that directory. Then reply with the following standalone line, substituting the task ID, and wait for follow-up.

```text
ORCHESTRATE_DONE <task-id>
```

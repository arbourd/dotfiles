---
name: release
description: Plan a dot release, curate release notes, and create a GitHub draft.
disable-model-invocation: true
---

# Release dot

Invoke as `$release [major|minor|patch]`.

1. Plan with the supplied bump or use `patch` for the preview. Ask the user to correct an invalid argument.

   ```bash
   nu .agents/skills/release/scripts/release.nu plan <major|minor|patch>
   ```

2. Review the plan's first-parent commits and read linked PRs with `gh pr view N`. Use the supplied bump and flag any mismatch with the changes. If omitted, recommend a bump in one sentence based on the reviewed changes. Offer Patch, Minor, and Major in a dialog with the recommended option first and each option's version and a brief description. Use chat if needed. Wait for the user's choice.

3. Start the release notes with `## Changelog`, followed by one Markdown bullet list using PR titles with `#N` or commit subjects with the short SHA, each prefixed with the changed area and lowercased, like `git: ignore .tmp dirs abc1234`. Never use parentheses. Include each reference once. Include changes downstream users will notice, including changes to dot commands, behavior, or output and changes to installed or linked configuration. Skip changes with no downstream effect, such as test-only edits, internal refactors, and routine CI or Renovate maintenance. End with a blank line and `**Full Changelog**: https://github.com/<owner>/<repo>/compare/<current>...<next>`.

4. Show the chosen version and changelog. After explicit approval to create the GitHub draft, save the notes under `mktemp -d "${TMPDIR:-/tmp}/release-notes.XXXXXX"` and create the draft with the reviewed plan's `sha`.

   ```bash
   nu .agents/skills/release/scripts/release.nu create <vX.Y.Z> <notes-file> <sha>
   ```

5. Report the version change, changelog entry and reviewed commit counts, and draft URL. Leave tagging and publishing to the user in GitHub. Ask before deleting the notes directory.

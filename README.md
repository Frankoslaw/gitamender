# Gitamender

A terminal picker for reviewing commits and editing their message, author name,
author email, or author date/time. Run it from a Git repository:

```sh
go run cmd/main.go
```
Use `↑`/`↓` to choose a commit, then press `e` to select its fields. Use
`←`/`→` to choose a field and press `Space` to open it in your editor.
The hash is read only. The editor follows Git's order: `GIT_EDITOR`,
`core.editor`, `VISUAL`, then `EDITOR`; if none is set, it uses `nano`.

Save and exit the editor to load the field into the picker. Exit the editor
without saving to leave the field unchanged. `Esc` then returns to row
selection; press `Esc` there to exit.

Press `s` on a commit row to add `Signed-off-by` using your Git committer
identity. If the message already contains a sign-off, confirm before replacing
it. The sign-off is staged with other edits until you confirm the amend on exit.

If changes are pending on exit, press `y` to amend the affected commits and
descendants, or `n` to discard edits and exit. `Esc` cancels the prompt. Nothing
is written to Git before `y` is chosen. The
rewrite moves affected refs, including unsigned annotated tags. Signed tags
that would need rewriting block the operation because their signatures cannot
be preserved. Rewritten signed commits lose their old signatures. The date/time
editor expects RFC3339, such as `2026-12-08T12:00:00+01:00`.

With no pending changes, `Esc` exits immediately from row selection.

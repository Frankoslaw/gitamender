# Gitamender

A terminal picker for reviewing commits and editing their message, author name,
author email, or author date/time. Run it from a Git repository:

```sh
go run cmd/main.go
```
Use `↑`/`↓` to choose a commit, then press `e` to select its fields. Use
`←`/`→` to choose a field and press `e` to open it in your editor.
The hash is read only. The editor follows Git's order: `GIT_EDITOR`,
`core.editor`, `VISUAL`, then `EDITOR`; if none is set, it uses `nano`.

Save and exit the editor to load the field into the picker. Exit the editor
without saving to leave the field unchanged. `Esc` then returns to row
selection; press `Esc` there to exit.

Press `x` while a field is selected, then choose `e` for a built-in expression
or `s` for a shell pipeline. The editor opens after this choice. Built-in
expressions start with a reference to the selected field. References are `{msg}`,
`{author}`, `{email}`, `{date}`, and `{hash}`. Join references and double-quoted
strings with `+`, for example `{msg} + " test: " + {author}`. `{now}` is the
current date and time when the expression is saved. Shift an RFC3339 date
with `+` or `-` and a number followed by `w`, `d`, `h`, or `m`, for example
`{date} + 1d - 2h` or `{now} - 3d`. Expressions use the selected commit's staged
values when the editor opens. On editor save, the result becomes the staged
field value.

In shell mode, enter a command such as
`echo '{msg}' | grep frano | tr '[a-z]' '[A-Z]'`. The command runs in the
repository directory when the editor closes. Its standard output becomes the
staged field value. References work inside or outside single and double quotes
and are shell quoted before insertion. Commands are executed by `sh`, so use
this form only for commands you intend to run. A failed command leaves the
field unchanged and displays an error. Commands have a 30-second limit.

Press `s` on a commit row to add `Signed-off-by` using your Git committer
identity. If the message already contains a sign-off, `s` offers `y` to
replace it or `r` to remove it. Only sign-offs in the trailer block are
removed. The change is staged with other edits until you confirm the amend on
exit.

If changes are pending on exit, press `y` to amend the affected commits and
descendants, or `n` to discard edits and exit. `Esc` cancels the prompt. Nothing
is written to Git before `y` is chosen. The
rewrite moves affected refs, including unsigned annotated tags. Signed tags
that would need rewriting block the operation because their signatures cannot
be preserved. Rewritten signed commits lose their old signatures. The date/time
editor expects RFC3339, such as `2026-12-08T12:00:00+01:00`.

With no pending changes, `Esc` exits immediately from row selection.

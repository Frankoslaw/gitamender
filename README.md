# Gitamender

Gitamender is a terminal interface for amending Git commit metadata. Review
commits, edit messages and author details, and apply the changes after a final
confirmation.

## Build and run

Requires Go 1.27.4 or newer and Git. From the project directory:

```sh
go build -o gitamender ./cmd
./gitamender
```

Run the binary from the Git repository whose history you want to edit. It
reads commits reachable from every ref in that repository.

## Using the picker

| Context | Key | Action |
| --- | --- | --- |
| Commit list | `↑` / `↓` | Select a commit |
| Commit list | `e` | Select a field |
| Commit list | `s` | Add a sign-off, or manage an existing one |
| Field selection | `←` / `→` | Select a field |
| Field selection | `e` | Edit the field in your editor |
| Field selection | `x` | Choose an expression type |
| Any selection | `Esc` | Go back or exit |

You can edit the message, author name, author email, and author date/time. The
hash is read-only. Dates must use RFC3339, for example
`2026-12-08T12:00:00+01:00`.

The external editor follows Git's order: `GIT_EDITOR`, `core.editor`, `VISUAL`,
then `EDITOR`. If none is set, Gitamender uses `nano`. Save and close the editor
to stage the new value; close it without saving to leave the field unchanged.

### Expressions

Press `x` on a field, then choose `e` for a built-in expression or `s` for a
shell command. The editor opens after you choose the type. Saving the editor
evaluates the expression and stages its result.

Built-in expressions can reference `{msg}`, `{author}`, `{email}`, `{date}`, and
`{hash}`. `{now}` is the current date and time at evaluation. Use `+` to join
fields and double-quoted strings, or shift a date by weeks (`w`), days (`d`),
hours (`h`), or minutes (`m`):

```text
{msg} + " test: " + {author}
{date} + 1d - 2h
{now} - 3d
```

Shell mode runs a command in the repository directory and uses its standard
output as the field value. References are safely quoted when inserted, including
inside shell quotes. For example:

```sh
echo '{msg}' | grep frano | tr '[a-z]' '[A-Z]'
```

Shell commands have a 30-second limit. If evaluation fails, the field stays
unchanged and the expression is kept for correction. Run only commands you
intend to execute.

### Sign-offs

Press `s` on a commit to add `Signed-off-by` using your Git committer identity.
If the commit already has a sign-off, choose `y` to replace it, `r` to remove
it, or `n`/`Esc` to cancel. Removal affects sign-offs in the trailer block;
text in the message body and other trailers remains intact.

## Applying changes

Edits stay in the picker until you exit and confirm with `y`. Choose `n` to
discard them or `Esc` to return to the picker. With no pending edits, `Esc`
exits immediately.

Applying an edit rewrites the affected commit and its descendants and updates
refs. The worktree is untouched. Unsigned annotated tags are updated; signed
tags that would need rewriting block the operation. Rewritten signed commits
lose their signatures.

## License

Gitamender is available under the [MIT License](LICENSE-MIT) or the
[Apache License 2.0](LICENSE-APACHE), at your option. See [LICENSE](LICENSE).

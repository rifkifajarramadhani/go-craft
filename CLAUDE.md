# CLAUDE.md

This file provides guidance for Claude Code when working in this repository.

`go-craft` is an offline generator for Clean Architecture Go services. It
embeds a snapshot of the `golang-clean-architecture` Template Source and emits
only the adapters a user selects.

Read these before substantial work; do not duplicate them here:

- [AGENTS.md](AGENTS.md): project structure, commands, generator invariants,
  template maintenance, and the full checkpoint commit workflow.
- [README.md](README.md): CLI behavior, options, template maintenance, and
  verification.

## Load-bearing rules

- **Commit each checkpoint without being asked.** This is the user's standing
  request to commit. List checkpoints with their `type(scope): summary`
  subjects before editing; approving the plan approves those commits. Commit
  on the current branch, including `main`. Get explicit authorization before
  pushing, force-pushing, or rewriting published history.
- Per checkpoint: run the focused checks, stage only its files or hunks with
  `git add <paths>` or `git add -p`, run `git commit`, and only then start the
  next one. Never batch checkpoints into one commit at the end, amend earlier
  checkpoints, or bypass hooks with `--no-verify`.
- A checkpoint is not done until it is committed. Before the final reply,
  confirm with `git status` and list the commits you created.
- Run `make check` for generator or embedded-template changes. For
  documentation-only changes, review the diff, verify links and paths, and run
  `git diff --check`.
- Every valid adapter combination must generate, build, and pass its tests.
  When a template file or choice changes, update the affected overlay
  `.remove` lists and the renderers in `internal/scaffold/project_files.go`.
- `make update-template` replaces the embedded snapshot wholesale. Mirror
  direct snapshot edits in the Template Source, or explain the divergence in
  the commit body.
- The starter guides under `internal/scaffold/_assets/template/` ship to every
  Generated Project. Keep them accurate for any selection, and keep their
  commit workflow aligned with [AGENTS.md](AGENTS.md) and the Template Source.
- Update [README.md](README.md) in the same change when CLI behavior, options,
  defaults, or template maintenance change.

Update the matching task checkbox or status only in the commit that completes
that task.

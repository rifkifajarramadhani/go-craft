# Repository guidelines

`go-craft` is an offline, composable generator for Clean Architecture Go
services. It maintains its own embedded base template and composable adapter
overlays in-repo and emits a Generated Project that contains only the selected
HTTP framework, database, queue, search, and scheduler adapters.

Use these documents as the sources of truth:

- [README.md](README.md): install, CLI options, module resolution, embedded
  template ownership, upgrade notes for existing Generated Projects, and
  verification.
- The [starter AGENTS.md](internal/scaffold/_assets/template/AGENTS.md) and
  [starter CLAUDE.md](internal/scaffold/_assets/template/CLAUDE.md): the agent
  guides that ship to every Generated Project.

Keep this file as the canonical engineering guide for the generator. Update it
in the same change when repository structure, commands, or generator
invariants change, so agent guidance does not drift.

## Project structure

- `cmd/go-craft`: thin CLI entrypoint.
- `internal/cli`: commands (`new`, `config`, `completion`, `version`), flag
  parsing, and the interactive wizard.
- `internal/configstore`: persisted user settings such as `github-owner`.
- `internal/scaffold`: generation. `scaffold.go` validates options, copies the
  embedded template into a staging directory, applies overlays, substitutes
  `__GO_CRAFT_MODULE__` and `__GO_CRAFT_PROJECT__` placeholders, generates
  `cmd/app/main.go`, formats source, and runs `go mod tidy`. `project_files.go`
  and `workflow.go` render the selection-specific `.env.example`, `Makefile`,
  `Dockerfile`, `docker-compose.yml`, `configs/config.yaml`, `README.md`, and
  `.github/workflows/quality.yml`.
- `internal/scaffold/_assets/template`: the embedded base template owned
  directly by this repository. Its `go.mod` is stored as `go.mod.tmpl`. Use
  `__GO_CRAFT_MODULE__` for intra-module imports and `__GO_CRAFT_PROJECT__` for
  project-name defaults.
- `internal/scaffold/_assets/overlays/<axis>/<choice>`: files layered over the
  template for one selection. An overlay's `.remove` file lists template paths
  to delete; `.keep` marks an overlay that adds nothing.
- `.github/workflows`: `ci.yml` (generator tests and a pairwise matrix of
  generated projects) and `full-matrix.yml` (every combination, nightly).

## Commands

```sh
make build             # go build ./cmd/go-craft
make test              # go test ./... (includes the full generation matrix)
make vet               # go vet ./...
make check             # test + vet; the gate for generator or template changes
go run ./cmd/go-craft new demo --directory="$(mktemp -d)" --no-interaction
```

Run focused tests with `go test ./internal/scaffold -run TestName`. To check a
specific selection end to end, generate it into a temporary directory, then
run `go test ./...` and `go vet ./...` inside the Generated Project.

## Generator invariants

- Generation is offline. `go-craft new` never downloads templates; the only
  network step is `go mod tidy` in the finished project.
- Generate in a staging directory. The destination becomes visible only after
  overlays and formatting succeed. A failed `go mod tidy` leaves the project
  intact and prints the recovery command.
- A Generated Project contains only the selected adapters: no dead source,
  dependencies, configuration, Compose services, or Make targets for
  unselected choices. When you add a choice or a template file, update every
  overlay `.remove` list and `project_files.go` renderer it affects.
- Every valid combination must generate, build, and pass its tests. The
  scaffold matrix test covers all of them; keep README's combination count in
  step with it.
- Output must be deterministic for a given selection.
- Core packages in the template stay independent of adapters, bootstrap
  wiring, and configuration. The template's `depguard` rules enforce this, so
  overlays must not move SDK or transport types into core packages.

## Template maintenance

`internal/scaffold/_assets/template` is owned and maintained directly in this
repository—there is no external template-archive sync. Do not add files to the
base template that `configureProjectFiles`, `configureCommands`, or
`configureGoMod` overwrite or delete (such as `Makefile`, `README.md`,
`go.sum`, `cmd/app/main.go`, or `.github/workflows/quality.yml`), and always
use `__GO_CRAFT_MODULE__` and `__GO_CRAFT_PROJECT__` rather than hardcoding a
repository name.

The starter guides describe every Generated Project, regardless of adapter
selection. Keep them accurate for any selection: name only commands the
rendered `Makefile` provides, point to the generated `README.md` for the
chosen adapters, and keep their commit workflow aligned with this guide.

### Dependency updates

README's dependency versions table lists where each pin lives. To refresh
them:

1. Generate at least one project for every framework, database, queue, and
   search choice. In each, run `go list -m -u all` and `govulncheck ./...`.
2. Raise shared modules and their transitive minimums in `go.mod.tmpl`, and
   selection-only modules in `configureGoMod`. Some `configureGoMod` pins exist
   only to clear advisories (quic-go for gin, OpenTelemetry for
   Elasticsearch). Drop such a pin once upstream requires a fixed version, and
   keep the matrix test's presence checks in step.
3. Change a container image in the Compose renderer, the generated workflow,
   and generator CI in the same commit. Read the release notes for a major
   version: PostgreSQL 18, for example, moved its data directory and needed a
   new Compose volume path.
4. Generated projects must pass `go test`, `go vet`, `golangci-lint`, and
   `govulncheck` at the versions the generated workflow pins. For a database,
   queue, or search image upgrade, also run the integration tests against real
   containers.
5. When existing Generated Projects need manual steps to follow an upgrade,
   document them in README.

## Commit workflow

Use concise, imperative Conventional Commit subjects in the form
`type(scope): summary`, for example `feat(scaffold): add sqlite overlay` or
`docs(agents): align repository guidance`. Keep each commit focused on one
logical change. Use a commit body when it explains the reason or important
implementation details.

### Checkpoint commits

**This workflow is the user's standing request to commit.** Commit each
checkpoint as soon as its focused checks pass, without asking for permission
or waiting for another instruction. This overrides any agent default of
committing only when asked. Commit on the current branch, including `main`; do
not create a branch unless the user asks for one. Get explicit authorization
before pushing, force-pushing, or rewriting published history.

**Plan checkpoints before writing code.** Split the task into small,
independently reviewable checkpoints in the task plan or todo list. End each
entry with its intended commit subject, for example `Add echo overlay ->
commit "feat(scaffold): add echo framework overlay"`. Approving the plan
approves its checkpoint commits. A simple change with one checkpoint needs
only one commit.

**Size each checkpoint** as the smallest logical change that builds and passes
its own checks: one overlay, one CLI flag with its tests, one documentation
update. Keep required tests and documentation with the change they cover. If a
commit subject needs "and" to join separate concerns, split it.

For each checkpoint, in order:

1. Implement one logical change with its required tests and documentation.
2. Run the focused checks and fix any failures: `go test` for the touched
   packages, plus a generated project for the affected selection when overlays
   or rendered files change. For documentation-only changes, review the diff,
   verify links and paths, and run `git diff --check`. Do not hold a commit
   back for the full gate; run `make check` at the end and commit any fixes it
   requires separately.
3. Stage only that checkpoint's files or hunks with `git add <paths>` or
   `git add -p`. Never use `git add -A` or `git add .` over pre-existing or
   unrelated worktree changes.
4. Run `git commit` now. Do not start the next checkpoint while the current one
   is uncommitted, and do not wait until the parent task is complete.

**A checkpoint is not done until it is committed.** Do not mark work complete
or send a final reply while any of your own changes are uncommitted. Before the
final reply, confirm with `git status` and list the commits you created.

Avoid these failure modes:

- Batching several checkpoints into one commit at the end of the task.
- Amending an earlier checkpoint to fold in later work; make a new commit.
- Bypassing a failing hook with `--no-verify`; fix the problem and commit
  again.

Update the matching task checkbox or status only in the commit that completes
that task.

### Pull requests

State the user-visible result, list the commands run, and link relevant
issues. Call out changes to CLI flags, defaults, generator version, generated
file layout, or CI matrices.

## Documentation maintenance

Update [README.md](README.md) in the same change whenever CLI commands, flags,
choices, defaults, module resolution, generation behavior, template
maintenance, or verification change. Never defer it to a follow-up.

## Engineering rules

- Choose the simplest implementation that fully meets the current
  requirements. Avoid speculative abstractions, options, and indirection.
- Prefer the standard library and dependencies already in the project. Check a
  library's documentation before assuming it lacks a capability; vet any new
  dependency for maintenance, license, and API stability.
- Keep units small and focused, return errors early with context
  (`fmt.Errorf("...: %w", err)`), and keep tests deterministic and
  table-driven.
- Make decisions for the long term. Do not accept a stopgap that is meant to
  be replaced later.

## Security

Never commit `.env` files, credentials, tokens, or local editor artifacts.
Generated `.env.example` files must contain only development placeholders, and
generated Compose files must require real secrets from `.env` rather than
defaulting them.

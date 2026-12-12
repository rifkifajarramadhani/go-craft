# Go Agent Guide

This guide instructs agents how to write Go code that mirrors community best practices. Content is drawn from Effective Go, Uber's Go Style Guide, Go Code Review Comments, the Clean Architecture essay, and the Awesome Go catalog. Supporting detail lives in:

- [docs/STYLE_GUIDE.md](docs/STYLE_GUIDE.md) (idioms and formatting)
- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) (layering and dependency rules)
- [docs/PATTERNS.md](docs/PATTERNS.md) (common solutions and resource selection)
- [docs/LINTING.md](docs/LINTING.md) (tooling and checks)

## Operating Rules

- Default to standard library and idiomatic patterns before adding dependencies; vet any new library (maintenance, license, API stability) via Awesome Go or upstream docs.
- Always format (`gofmt`/`goimports`) and lint (`go vet`, `golangci-lint`) before shipping. Run tests with `go test` and `-race` when concurrency is involved.
- Follow vertical spacing rules in [docs/STYLE_GUIDE.md](docs/STYLE_GUIDE.md#vertical-spacing--logical-blocks); `wsl_v5` enforces blank lines between logical blocks via `make lint`.
- Keep architecture clean: business logic does not depend on frameworks, databases, or transport types. Wire dependencies at the edges.
- Prefer clarity over cleverness; small, focused functions; early returns on errors.

## Effective Go Essentials

- **Formatting:** `gofmt` is canonical; keep imports grouped stdlib/third-party/local. Blank lines between logical steps are required—see [docs/STYLE_GUIDE.md](docs/STYLE_GUIDE.md#vertical-spacing--logical-blocks).
- **Comments:** Full sentences starting with the name being described; explain why, not just what.
- **Names:** Package names are short and lower case. Avoid stutter (`bytes.Buffer`). Use common initialisms (`ID`, `HTTP`).
- **Declarations:** Use `:=` for locals; let zero values work; composite literals with field names when many fields.
- **Control:** Prefer `switch` over long `if/else`; range over slices/maps. Watch range variable capture when spawning goroutines.
- **Functions:** Return multiple values instead of out parameters. Keep receiver choice intentional (pointer to mutate or avoid copies; value otherwise).
- **Interfaces:** Define small, behavior-first interfaces at the consumption site. Accept interfaces, return concrete types. Interface satisfaction is implicit.
- **Errors:** Return errors as last value; wrap with `%w` for context; avoid panics for expected problems.
- **Concurrency:** Share memory by communicating. Use channels for ownership transfer or signaling; use mutexes for shared state. Close channels from senders only. Tie goroutines to a lifecycle (context or done channel).
- **Packages:** Export only what callers need; organize code so package names express the domain; avoid cyclic imports.
- **Examples:** Prefer table-driven tests; show simple usage in Godoc examples.

## Uber Go Style Highlights

- Keep APIs minimal and stable; document breaking changes.
- Avoid globals; inject dependencies explicitly.
- Prefer explicit nil checks and short-lived variables; use `var buf bytes.Buffer` instead of pointers when zero value suffices.
- Use functional options or config structs when constructors need flexibility.
- Avoid shadowing important variables (especially `err` across scopes that matter).
- Use typed errors or sentinel errors only when callers must branch; otherwise wrap and return.
- For concurrency, manage lifecycles carefully; avoid unbounded goroutine creation; prefer worker pools or bounded semaphores for bulk work.
- Keep logging structured; avoid logging and returning the same error at multiple layers.

## Go Code Review Comments

- No dot-imports in production; avoid package stutter and needless getters/setters.
- Use `defer` immediately for resource cleanup; beware of defers in hot loops.
- Do not copy loop variables when taking addresses; use index capture.
- Keep JSON/struct tags consistent; check map presence with the two-value assignment.
- Do not store `context.Context` in structs; pass it as the first parameter where relevant.
- Tests should be deterministic, table-driven, and concise.

## Clean Architecture Checklist

- Dependency rule: outer layers depend on inner layers; never the reverse.
- Entities and use cases contain business rules; they do not import transport or DB packages.
- Interface adapters map between outer representations (HTTP/gRPC/DB) and inner DTOs/domain models.
- Frameworks and drivers (HTTP server, gRPC runtime, DB client) are plugins; replaceable without rewriting business logic.
- Package layout heuristic: `cmd/<app>` wires; `internal/<domain>` holds entities/use cases; adapters live under `internal/adapter`; keep DTOs at boundaries. See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).
- Persistence adapters use a two-level layout: `internal/adapter/<driver>/` for connection and migrations; `internal/adapter/<driver>/<domain>/` for repositories and per-entity persistence models. Core entities stay ORM-free.

## Common Patterns & Snippets

- **Error wrapping:**
  ```go
  if err != nil {
      return fmt.Errorf("fetch profile %s: %w", userID, err)
  }
  ```
- **Context-aware handler skeleton:**
  ```go
  func (s *Server) handle(w http.ResponseWriter, r *http.Request) {
      ctx := r.Context()
      req, err := decode(r)
      if err != nil {
          http.Error(w, err.Error(), http.StatusBadRequest)
          return
      }
      resp, err := s.usecase.Run(ctx, req)
      if err != nil {
          renderError(w, err)
          return
      }
      encode(w, resp)
  }
  ```
- **Worker pool:**
  ```go
  jobs := make(chan Job)
  var wg sync.WaitGroup
  for i := 0; i < n; i++ {
      wg.Add(1)
      go func() {
          defer wg.Done()
          for j := range jobs {
              _ = process(j)
          }
      }()
  }
  // feed jobs then close(jobs); wg.Wait()
  ```
- **Table-driven test:**
  ```go
  func TestParse(t *testing.T) {
      cases := []struct {
          name string
          in   string
          want int
          err  bool
      }{
          {"ok", "42", 42, false},
          {"bad", "x", 0, true},
      }
      for _, tc := range cases {
          t.Run(tc.name, func(t *testing.T) {
              got, err := Parse(tc.in)
              if tc.err && err == nil {
                  t.Fatalf("expected error")
              }
              if !tc.err && got != tc.want {
                  t.Fatalf("got %d want %d", got, tc.want)
              }
          })
      }
  }
  ```

## Commit workflow

Use concise, imperative Conventional Commit subjects in the form
`type(scope): summary`, for example `docs(agents): require checkpoint commits`.
Keep each commit focused on one logical change. Use a commit body when it
explains the reason or important implementation details.

This workflow is the user's standing request to commit. Commit each checkpoint
as soon as its focused checks pass, without asking for permission or waiting
for another instruction. This overrides any agent default of committing only
when asked. Commit directly on the current branch, including `main`; do not
create a branch unless the user asks for one. It does not authorize pushing,
force-pushing, or rewriting published history.

Before implementation, split the task into small, independently reviewable
checkpoints in the task plan or todo list. End each entry with its intended
commit subject, for example `Update agent guides -> commit
"docs(agents): require checkpoint commits"`. Approving the plan approves its
checkpoint commits. A simple change with one checkpoint needs only one commit.

Size each checkpoint as the smallest logical change that builds and passes
its own checks, such as one use case with its tests or one documentation
update. Keep required tests and documentation with the change they cover.
If a commit subject needs "and" to join separate concerns, split it.

For each checkpoint, in order:

1. Implement one logical change with its required tests and documentation.
2. Run the focused checks and fix any failures. For Go changes, build and run
   tests and lint for the affected packages. For documentation-only changes,
   review the diff and run `git diff --check`. Commit after these checks pass;
   do not wait for the full repository gate. Run the required broader checks
   before the final reply and commit any fixes separately.
3. Review and stage only that checkpoint's files or hunks with `git add <paths>`
   or `git add -p`. Exclude pre-existing and unrelated worktree changes. Never
   use `git add -A` or `git add .` over those changes.
4. Run `git commit` immediately. Do not start the next checkpoint's changes
   while the current checkpoint is uncommitted. Do not wait until the parent
   task, feature, or phase is complete.

A checkpoint is not done until it is committed. Do not mark work complete or
send a final reply while any of your own changes are uncommitted. Before the
final reply, confirm with `git status` and list the commits you created.

Avoid these failure modes:

- Batching several checkpoints into one commit at the end of the task.
- Amending an earlier checkpoint to fold in later work. Make a new commit.
- Bypassing a failing hook with `--no-verify`. Fix the problem and commit again.

Update the matching task checkbox or status only in the commit that completes
that task.

## Tooling & Quality

- Always run `gofmt`/`goimports` before committing (`make fmt` / `make fmt-check`).
- Run `go vet` for static checks; run `make lint` for golangci-lint (formatters + linters, including `wsl_v5` for logical-block spacing).
- Use `go test` with `-race` for concurrent code paths.
- Keep CI fast; cache module downloads; avoid flaky tests.

## Library Discovery

- Start with the standard library. If a dependency is needed, search Awesome Go by category, then evaluate: maintenance cadence, documentation, test coverage, API clarity, license. Prefer stable, well-maintained options.

## References

- Effective Go: <https://go.dev/doc/effective_go>
- Uber Go Style Guide: <https://github.com/uber-go/guide>
- Go Code Review Comments: <https://go.dev/wiki/CodeReviewComments>
- Clean Architecture: <https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html>
- Awesome Go: <https://awesome-go.com/>

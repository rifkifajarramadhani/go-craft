# go-craft

`go-craft` is an offline, composable generator for clean-architecture Go services. It embeds its base template and adapter overlays directly in the binary and emits only the selected HTTP, database, queue, search, and scheduler adapters.

## Install

```sh
go install github.com/rifkifajarramadhani/go-craft/cmd/go-craft@latest
```

## Create a project

Run the interactive wizard:

```sh
go-craft new my-service
```

Or specify the complete selection non-interactively:

```sh
go-craft new my-service \
  --module=github.com/acme/my-service \
  --framework=gin \
  --database=postgres \
  --queue=redis \
  --search=elasticsearch \
  --scheduler \
  --no-interaction
```

Choices are `nethttp|fiber|gin|echo`, `mysql|postgres|sqlite`, `none|database|redis` for queues, and `none|elasticsearch` for search. Fiber, MySQL, and the database queue are the defaults; search defaults to none. A queue adds `worker`, `queue`, and `all`; `--scheduler` additionally adds `scheduler` and `schedule`.

The module path resolves from `--module`, then `--owner`, then the saved GitHub owner:

```sh
go-craft config set github-owner acme
go-craft config get github-owner
```

Shell completions and version information are available through `go-craft completion <shell>` and `go-craft version`.

Generation happens in a staging directory. Source is formatted before the destination becomes visible, then `go mod tidy` runs in the finished project. If tidy fails, the project remains intact and the CLI prints the recovery command.

Each project also gets a GitHub Actions `quality` workflow: unit, race, vet, lint, vulnerability, and Docker build checks, plus integration jobs only for selections that ship integration tests (MySQL, the PostgreSQL database queue, and Elasticsearch).

Generated projects target Go 1.27 and run their Compose and CI services on MySQL 9.7 LTS, PostgreSQL 18, Redis 8.12, Elasticsearch 9.6, and Mailpit, with production images on Alpine 3.25.

## Template maintenance

`go-craft` owns and maintains its embedded base template (`internal/scaffold/_assets/template`) and composable adapter overlays (`internal/scaffold/_assets/overlays`) directly in this repository, so `go-craft new` performs no template downloads.

### Dependency versions

| Pin | Location |
| --- | --- |
| Go toolchain | `go.mod`, `internal/scaffold/_assets/template/go.mod.tmpl`, `.github/workflows/`, `GO_VERSION` in `internal/scaffold/workflow.go`, and the Dockerfile build image in `internal/scaffold/project_files.go` |
| Shared Go modules and their minimum versions | `internal/scaffold/_assets/template/go.mod.tmpl` |
| Go modules for one selection | `configureGoMod` in `internal/scaffold/scaffold.go` |
| Container images | Compose services and Dockerfile in `project_files.go`, generated integration services in `workflow.go`, and generator CI in `.github/workflows/ci.yml` |
| golangci-lint, govulncheck, golang-migrate, Air, and GitHub Actions | `workflow.go`, `project_files.go`, and `.github/workflows/` |

See [AGENTS.md](AGENTS.md#dependency-updates) for the update procedure.

### Upgrading existing projects to Elasticsearch 9

New projects use Elasticsearch 9.6 and `github.com/elastic/go-elasticsearch/v9`.
Projects generated with the 8.x adapter should upgrade before Elasticsearch 8.x
maintenance ends on January 15, 2027.
[Elastic lifecycle dates](https://www.elastic.co/support/eol)

Upgrade the server before the client: the 8.x client works with a 9.x server in
REST compatibility mode, but the 9.x client supports only 9.x servers.

1. Bring a staging cluster to the latest 8.19 patch. Take a snapshot and
   verify that it restores to an 8.19 cluster. Resolve Upgrade Assistant
   blockers, including any indices that need reindexing.
   [Elastic upgrade preparation](https://www.elastic.co/docs/deploy-manage/upgrade/prepare-to-upgrade)
2. Upgrade the cluster to 9.x. Run the service with
   `ELASTIC_CLIENT_APIVERSIONING=true` so the 8.x client sends REST
   compatibility headers, and run the adapter integration tests against it.
   [Elastic REST compatibility](https://www.elastic.co/docs/reference/elasticsearch/rest-apis/compatibility)
3. Switch the adapter to the 9.x client: change the import path to
   `github.com/elastic/go-elasticsearch/v9`, replace the deprecated
   `elasticsearch.NewClient(elasticsearch.Config{...})` with `elasticsearch.New`
   and its `With...` options, then run `go get
   github.com/elastic/go-elasticsearch/v9@v9.6.0 && go mod tidy`. Compare with
   `internal/adapter/elasticsearch/client.go` in a newly generated project.
4. Update the Compose and CI integration images to
   `docker.elastic.co/elasticsearch/elasticsearch:9.6.0` in the same change,
   then remove the compatibility variable.

## Verification

```sh
make check
```

The scaffold test generates and structurally validates all 120 valid combinations. CI also compiles a pairwise matrix on every change and the full matrix nightly.

package scaffold

import "strings"

// qualityWorkflow renders the generated GitHub Actions workflow. Integration
// jobs exist only for selections that ship integration tests, and they
// reference only the migrations and packages that selection generates.
func qualityWorkflow(options Options) string {
	var workflow strings.Builder

	workflow.WriteString(qualityWorkflowBase)
	workflow.WriteString(databaseIntegrationJob(options))

	if options.Search == "elasticsearch" {
		workflow.WriteString(searchIntegrationJob)
	}

	workflow.WriteString(dockerJob)

	return workflow.String()
}

func databaseIntegrationJob(options Options) string {
	switch {
	case options.Database == "mysql":
		steps := mysqlIntegrationSteps
		if options.Queue == "database" {
			steps += mysqlQueueIntegrationStep
		}

		return "  database-integration:\n" + mysqlIntegrationServices + steps + "\n"
	case options.Database == "postgres" && options.Queue == "database":
		return "  database-integration:\n" + postgresIntegrationServices + postgresQueueIntegrationSteps + "\n"
	default:
		return ""
	}
}

const qualityWorkflowBase = `name: quality

on:
  push:
    branches: [main]
  pull_request:

permissions:
  contents: read

env:
  GO_VERSION: "1.27.5"
  GOLANGCI_LINT_VERSION: v2.16.0

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v6
      - uses: actions/setup-go@v6
        with:
          go-version: ${{ env.GO_VERSION }}
          cache: true
      - run: go test ./...
      - run: go test -race ./...
      - run: go vet ./...

  lint:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v6
      - uses: actions/setup-go@v6
        with:
          go-version: ${{ env.GO_VERSION }}
          cache: true
      - uses: golangci/golangci-lint-action@v9
        with:
          version: ${{ env.GOLANGCI_LINT_VERSION }}

  vulnerability:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v6
      - uses: actions/setup-go@v6
        with:
          go-version: ${{ env.GO_VERSION }}
          cache: true
      - run: go install golang.org/x/vuln/cmd/govulncheck@v1.11.0
      - run: govulncheck ./...

`

const integrationSetupSteps = `    steps:
      - uses: actions/checkout@v6
      - uses: actions/setup-go@v6
        with:
          go-version: ${{ env.GO_VERSION }}
          cache: true
`

const mysqlIntegrationServices = `    runs-on: ubuntu-latest
    services:
      mysql:
        image: mysql:8.4
        env:
          MYSQL_ROOT_PASSWORD: test-password
          MYSQL_DATABASE: db_name
        ports:
          - 3306:3306
        options: >-
          --health-cmd "mysqladmin ping -h localhost -ptest-password"
          --health-interval 5s --health-timeout 5s --health-retries 20
`

const mysqlIntegrationSteps = integrationSetupSteps + `      - run: go install -tags mysql github.com/golang-migrate/migrate/v4/cmd/migrate@v4.20.1
      - run: migrate -database 'mysql://root:test-password@tcp(localhost:3306)/db_name' -path internal/adapter/mysql/migrations up
      - run: go test ./internal/adapter/mysql/identity -run UserSecurity -count=1
        env:
          USER_TEST_MYSQL_DSN: root:test-password@tcp(localhost:3306)/db_name?parseTime=true
`

const mysqlQueueIntegrationStep = `      - run: go test ./internal/adapter/queue -run DatabaseQueue -count=1
        env:
          QUEUE_TEST_MYSQL_DSN: root:test-password@tcp(localhost:3306)/db_name?parseTime=true
`

const postgresIntegrationServices = `    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgres:17-alpine
        env:
          POSTGRES_USER: postgres
          POSTGRES_PASSWORD: test-password
          POSTGRES_DB: db_name
        ports:
          - 5432:5432
        options: >-
          --health-cmd "pg_isready -U postgres -d db_name"
          --health-interval 5s --health-timeout 5s --health-retries 20
`

const postgresQueueIntegrationSteps = integrationSetupSteps + `      - run: go install -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@v4.20.1
      - run: migrate -database 'postgres://postgres:test-password@localhost:5432/db_name?sslmode=disable' -path internal/adapter/postgres/migrations up
      - run: go test ./internal/adapter/queue -run PostgresDatabaseQueue -count=1
        env:
          QUEUE_TEST_POSTGRES_DSN: host=localhost port=5432 user=postgres password=test-password dbname=db_name sslmode=disable
`

const searchIntegrationJob = `  search-integration:
    runs-on: ubuntu-latest
    services:
      elasticsearch:
        image: docker.elastic.co/elasticsearch/elasticsearch:8.19.25
        env:
          discovery.type: single-node
          xpack.security.enabled: "false"
          xpack.security.http.ssl.enabled: "false"
        ports:
          - 9200:9200
        options: >-
          --health-cmd "curl -fsS 'http://localhost:9200/_cluster/health?wait_for_status=yellow&timeout=5s' >/dev/null"
          --health-interval 5s --health-timeout 5s --health-retries 30
` + integrationSetupSteps + `      - run: go test ./internal/adapter/elasticsearch -run Integration -count=1
        env:
          ELASTICSEARCH_TEST_URL: http://localhost:9200

`

const dockerJob = `  docker:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v6
      - uses: docker/setup-buildx-action@v4
      - uses: docker/build-push-action@v7
        with:
          context: .
          push: false
`

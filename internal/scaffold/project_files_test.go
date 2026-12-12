package scaffold

import (
	"context"
	"os/exec"
	"strings"
	"testing"
)

// TestMakeMigrateTargetsConfiguredDatabase dry-runs the generated `make
// migrate` target and checks that it reaches the database the application is
// configured to use.
func TestMakeMigrateTargetsConfiguredDatabase(t *testing.T) {
	makePath, err := exec.LookPath("make")
	if err != nil {
		t.Skip("make is not installed")
	}

	tests := []struct {
		database string
		want     []string
	}{
		{
			database: "mysql",
			want: []string{
				"docker compose exec server migrate -database 'mysql://root:secret@tcp(db:3306)/db_name' -path internal/adapter/mysql/migrations up",
			},
		},
		{
			database: "postgres",
			want: []string{
				"docker compose exec server migrate -database 'postgres://postgres:secret@db:5432/db_name?sslmode=disable' -path internal/adapter/postgres/migrations up",
			},
		},
		{
			database: "sqlite",
			want: []string{
				"docker compose exec server mkdir -p data/",
				"docker compose exec server migrate -database 'sqlite://data/app.db' -path internal/adapter/sqlite/migrations up",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.database, func(t *testing.T) {
			result, err := Generate(context.Background(), Options{
				Name: "migrate-" + test.database, Module: "example.com/migrate-" + test.database,
				Directory: t.TempDir(), Framework: "nethttp", Database: test.database,
				Queue: "none", Search: "none", SkipTidy: true,
			})
			if err != nil {
				t.Fatal(err)
			}

			command := exec.Command(makePath, "--no-print-directory", "-n", "migrate", "args=up")
			command.Dir = result.Destination
			// Isolate the dry run from DATABASE_* variables in the caller's
			// environment; .env supplies the password in a real project.
			command.Env = []string{"DATABASE_PASSWORD=secret"}

			output, err := command.CombinedOutput()
			if err != nil {
				t.Fatalf("make -n migrate: %v\n%s", err, output)
			}

			if got, want := strings.TrimSpace(string(output)), strings.Join(test.want, "\n"); got != want {
				t.Errorf("make migrate commands:\n got: %s\nwant: %s", got, want)
			}
		})
	}
}

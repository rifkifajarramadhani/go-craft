package cli

import (
	"bytes"
	"fmt"
	"runtime"
	"testing"

	"github.com/rifkifajarramadhani/go-craft/internal/scaffold"
)

func TestVersionCommandPrintsGeneratorVersion(t *testing.T) {
	cmd := NewRootCommand()

	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetArgs([]string{"version"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute version: %v", err)
	}

	want := fmt.Sprintf("go-craft %s (%s/%s)\n", scaffold.GeneratorVersion, runtime.GOOS, runtime.GOARCH)
	if stdout.String() != want {
		t.Fatalf("version output = %q, want %q", stdout.String(), want)
	}
}

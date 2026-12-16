package command

import (
	"bytes"
	"context"
	"fmt"
	"maps"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tsoniclang/gotots/internal/config"
)

func TestExecutionImplementationBindsOneCheckedProgram(t *testing.T) {
	root := t.TempDir()
	const source = "package main\nfunc child() {}\nfunc main() { go child() }\n"
	writeCommandFixture(t, filepath.Join(root, "go.mod"), "module example.org/work\n\ngo 1.28\n")
	writeCommandFixture(t, filepath.Join(root, "main.go"), source)
	path := filepath.Join(root, "gotots.json")
	writeCommandFixture(t, path, fmt.Sprintf(`{
  "schemaVersion": 6,
  "distribution": {"root": %q},
  "source": {"root": ".", "package": ".", "mode": "main"}
}`, repositoryRoot(t)))
	ctx := context.Background()
	project, err := config.Load(config.Request{ConfigPath: path})
	if err != nil {
		t.Fatal(err)
	}
	program, err := loadProgram(ctx, project)
	if err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) error {
		var log bytes.Buffer
		return Run(ctx, root, append([]string{"build"}, args...), &log, &log)
	}
	if err := run(); err == nil || !strings.Contains(err.Error(), "GoStmt") {
		t.Fatalf("unrestricted goroutine: %v", err)
	}
	const name = "execution.json"
	writeCommandFixture(t, filepath.Join(root, name), fmt.Sprintf(`{
  "sourceProgramDigest": %q, "package": ".", "mode": "main",
  "boundedIntegers": "none", "goroutines": "inline"
}`, program.SourceDigest()))
	if err := run("--execution-implementation", name); err != nil {
		t.Fatal(err)
	}
	generated := filepath.Join(root, "generated")
	if !strings.Contains(readGeneratedTypeScript(t, generated), "goSpawn(") {
		t.Fatal("inline extension did not select the execution operation")
	}
	before := readGeneratedTree(t, generated)
	writeCommandFixture(t, filepath.Join(root, "main.go"), source+"func more() {}\n")
	if err := run("--execution-implementation", name); err == nil ||
		!strings.Contains(err.Error(), "sourceProgramDigest mismatch") {
		t.Fatalf("stale execution assumption: %v", err)
	}
	if !maps.Equal(before, readGeneratedTree(t, generated)) {
		t.Fatal("stale extension changed published files")
	}
}

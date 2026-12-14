package command

import (
	"bytes"
	"context"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/tsoniclang/gotots/internal/contracts/tsoniccore"
	"github.com/tsoniclang/gotots/internal/emit/callableimplementation"
)

func overrideProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	boolean, err := tsoniccore.Resolve(tsoniccore.SymbolBool)
	if err != nil {
		t.Fatal(err)
	}
	writeCommandFixture(t, filepath.Join(root, "core.d.ts"),
		`declare module "`+boolean.Module()+`" { export type `+boolean.Export()+` = boolean; }`+"\n")
	writeCommandFixture(t, filepath.Join(root, "go.mod"), "module example.test/override\n\ngo 1.28\n")
	writeCommandFixture(t, filepath.Join(root, "source.go"), `package example
import "example.test/override/other"
func Flip(value bool) bool { return value == false }
func New() other.Box { return other.Box{} }
`)
	writeCommandFixture(t, filepath.Join(root, "other", "box.go"), `package other
type Box struct{}
type Wrapped struct { Box }
func (box *Box) Flip(value bool) bool { return negate(box.read(value)) }
func (box *Box) read(value bool) bool { return value }
func negate(value bool) bool { return !value }
`)
	writeCommandFixture(t, filepath.Join(root, "gotots.json"), `{
  "schemaVersion": 4,
  "distribution": {"root": "`+filepath.ToSlash(repositoryRoot(t))+`"},
  "source": {"root": ".", "package": ".", "mode": "exported"},
  "go": {"goos": "`+runtime.GOOS+`", "goarch": "`+runtime.GOARCH+`", "cgo": false, "tags": []},
  "semantics": {"integers": "number", "evaluationOrder": "direct"},
  "providers": {"standardLibrary": false, "externals": false},
  "tools": {"cache": "`+filepath.ToSlash(t.TempDir())+`"},
  "output": {"directory": "generated"}
}
`)
	writeCommandFixture(t, filepath.Join(root, "implementations", "flip.ts"),
		"export function Flip(input: boolean): boolean { return !input; }\n")
	return root
}

func TestOverrideCommandAuthorsOnlyTheSelectedCheckedBody(t *testing.T) {
	root := overrideProject(t)
	var log bytes.Buffer
	run := func(args ...string) error {
		return Run(context.Background(), root, args, &log, &log)
	}
	contract := "implementations/flip.json"
	implementation := "implementations/flip.ts"
	before := readGeneratedTree(t, root)
	if err := run("override", "Flip", implementation); err != nil {
		t.Fatal(err)
	}
	after := readGeneratedTree(t, root)
	delete(after, contract)
	if !maps.Equal(before, after) || !strings.Contains(log.String(), contract) {
		t.Fatalf("unexpected authoring changes or missing next step: %s", log.String())
	}
	snapshot := readGeneratedTree(t, root)
	if err := run("override", "Flip=other", implementation); err == nil || !maps.Equal(snapshot, readGeneratedTree(t, root)) {
		t.Fatal("authoring replaced an existing contract")
	}
	build := func() error {
		return run("build", "--callable-implementation", contract, "--implementation-certification-source", "core.d.ts")
	}
	if err := build(); err != nil {
		t.Fatal(err)
	}
	generated := filepath.Join(root, "generated")
	output := readGeneratedTypeScript(t, generated)
	if !strings.Contains(output, "implementations/flip.js") ||
		!strings.Contains(output, "return !input") || strings.Contains(output, "value === false") {
		t.Fatal("the authored export did not replace the original body")
	}
	published := readGeneratedTree(t, generated)
	writeCommandFixture(t, filepath.Join(root, implementation), "export function Flip(input: string): string { return input; }\n")
	if err := build(); err == nil || !strings.Contains(err.Error(), "callable") {
		t.Fatalf("crossed signature error = %v", err)
	}
	writeCommandFixture(t, filepath.Join(root, implementation), before[implementation])
	writeCommandFixture(t, filepath.Join(root, "source.go"), "package example\nfunc Flip(value bool) bool { return value }\n")
	if err := build(); err == nil || !strings.Contains(err.Error(), "selected source snapshot differs") {
		t.Fatalf("stale override error = %v", err)
	}
	if !maps.Equal(published, readGeneratedTree(t, generated)) {
		t.Fatal("failed override replaced the last published output")
	}
}

func TestOverrideCommandSelectsDeclaredMethodsAndDependencies(t *testing.T) {
	root := overrideProject(t)
	var log bytes.Buffer
	run := func(args ...string) error {
		base := []string{"override", "-c", filepath.Join(root, "gotots.json"), "--from", "example.test/override/other"}
		return Run(context.Background(), filepath.Dir(root), append(base, args...), &log, &log)
	}
	source := "implementations/flip.ts"
	for _, args := range [][]string{
		{"Wrapped.Flip", source}, {"Flip", source}, {"Box.Flip", "other/flip.ts"},
		{"Box.Flip", "implementations/absent.ts"}, {"--uses", "missing", "Box.Flip", source},
		{"--uses", "Box.Flip", "Box.Flip", source}, {"--uses", "negate", "--uses", "negate", "Box.Flip", source},
		{"Box.Flip=", source}, {"--kernel", "Box.Flip", source},
	} {
		if err := run(args...); err == nil {
			t.Fatalf("invalid command accepted: %v", args)
		}
	}
	if err := run("--uses", "negate", "--uses", "Box.read", "Box.Flip=flipBox", source); err != nil {
		t.Fatal(err)
	}
	payload, err := os.ReadFile(filepath.Join(root, "implementations", "flip.json"))
	if err != nil {
		t.Fatal(err)
	}
	var actual callableimplementation.Document
	if err := json.Unmarshal(payload, &actual); err != nil || len(actual.Callables) != 1 {
		t.Fatalf("expected one callable: %v", err)
	}
	claim := actual.Callables[0]
	if claim.Export != "flipBox" || !strings.HasSuffix(claim.SourceIdentity, "|receiver=*example.test/override/other.Box|name=Flip") ||
		len(claim.SourceDependencies) != 2 || !strings.HasSuffix(claim.SourceDependencies[0], "|name=read") ||
		!strings.HasSuffix(claim.SourceDependencies[1], "|name=negate") {
		t.Fatalf("method claim = %+v", claim)
	}
}

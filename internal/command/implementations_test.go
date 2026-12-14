package command

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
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
  "schemaVersion": 5,
  "implementations":{"root":"implementations","certificationSources":["core.d.ts"]},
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
		"/** @go example.test/override#Flip */\nexport function Flip(input: boolean): boolean { return !input; }\n")
	return root
}

func TestImplementationDirectory(t *testing.T) {
	root := overrideProject(t)
	var log bytes.Buffer
	run := func(args ...string) error {
		return Run(context.Background(), root, args, &log, &log)
	}
	contract := "implementations/implementations.lock.json"
	implementation := "implementations/flip.ts"
	before := readGeneratedTree(t, root)
	if err := run("implementations", "update"); err != nil {
		t.Fatal(err)
	}
	after := readGeneratedTree(t, root)
	delete(after, contract)
	if !maps.Equal(before, after) || !strings.Contains(log.String(), "Flip") {
		t.Fatalf("unexpected authoring changes or missing report: %s", log.String())
	}
	snapshot := readGeneratedTree(t, root)
	if err := run("implementations", "check"); err != nil || !maps.Equal(snapshot, readGeneratedTree(t, root)) {
		t.Fatalf("verification changed an existing contract: %v", err)
	}
	build := func() error { return run("build") }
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
	writeCommandFixture(t, filepath.Join(root, implementation), "/** @go example.test/override#Flip */\nexport function Flip(input: string): string { return input; }\n")
	if err := build(); err == nil || !strings.Contains(err.Error(), "stale or missing implementation lock") {
		t.Fatalf("unlocked mutation: %v", err)
	}
	if err := run("implementations", "update"); err != nil {
		t.Fatal(err)
	}
	if err := build(); err == nil || !strings.Contains(err.Error(), "callable") {
		t.Fatalf("crossed signature error = %v", err)
	}
	writeCommandFixture(t, filepath.Join(root, implementation), before[implementation])
	if err := run("implementations", "update"); err != nil {
		t.Fatal(err)
	}
	writeCommandFixture(t, filepath.Join(root, "source.go"), strings.Replace(before["source.go"], "value == false", "value", 1))
	log.Reset()
	if err := run("implementations", "check"); err == nil || !strings.Contains(log.String(), "body:") {
		t.Fatalf("missed change %s %v", log.String(), err)
	}
	if err := build(); err == nil || !strings.Contains(err.Error(), "stale or missing implementation lock") {
		t.Fatalf("stale override error = %v", err)
	}
	if !maps.Equal(published, readGeneratedTree(t, generated)) {
		t.Fatal("failed override replaced the last published output")
	}
}

func TestDirectoryScaleAndOwnership(t *testing.T) {
	root := overrideProject(t)
	run := func(action string) error {
		return Run(context.Background(), root, []string{"implementations", action}, io.Discard, io.Discard)
	}
	var source strings.Builder
	source.WriteString("package example\n")
	dir := filepath.Join(root, "implementations")
	for group := range 10 {
		var module strings.Builder
		for offset := range 100 {
			number := group*100 + offset
			fmt.Fprintf(&source, "func Value%d() bool{return true}\n", number)
			fmt.Fprintf(&module, "/** @go example.test/override#Value%d */\nexport function fast%d():boolean{return true}\n", number, number)
		}
		writeCommandFixture(t, filepath.Join(dir, "nested", fmt.Sprintf("part%d.ts", group)), module.String())
	}
	writeCommandFixture(t, filepath.Join(root, "more.go"), source.String())
	if err := run("update"); err != nil {
		t.Fatal(err)
	}
	lock, err := callableimplementation.ReadLock(dir)
	if err != nil || len(lock.Modules) != 11 {
		t.Fatalf("lock modules=%d: %v", len(lock.Modules), err)
	}
	for _, module := range lock.Modules[1:] {
		if len(module.Callables) != 100 {
			t.Fatalf("claims: %d", len(module.Callables))
		}
	}
	if err := run("check"); err != nil {
		t.Fatal(err)
	}
	if err := Run(context.Background(), root, []string{"build"}, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	output := readGeneratedTypeScript(t, filepath.Join(root, "generated"))
	if !strings.Contains(output, "implementations/nested/part9.js") || !strings.Contains(output, "fast999") {
		t.Fatal("last replacement absent from generated output")
	}
	extra := filepath.Join(dir, "extra.ts")
	writeCommandFixture(t, extra, "/** @go example.test/override#Flip */\nexport function duplicate(){}")
	if err := run("update"); err == nil || !strings.Contains(err.Error(), "multiple implementation owners") {
		t.Fatalf("duplicate: %v", err)
	}
	writeCommandFixture(t, extra, "export function unclaimed(){}")
	if err := run("update"); err == nil || !strings.Contains(err.Error(), "@go") {
		t.Fatalf("unclaimed: %v", err)
	}
	if err := os.Remove(extra); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, "nested", "part0.ts")); err != nil {
		t.Fatal(err)
	}
	if err := run("check"); err == nil {
		t.Fatal("removed module was not detected")
	}
	if err := lock.Check(dir); err != nil {
		t.Fatal("failed request changed lock")
	}
}

func TestQualifiedMethodSelection(t *testing.T) {
	root := overrideProject(t)
	var log bytes.Buffer
	const pkg = "example.test/override/other#"
	run := func(tags string) error {
		writeCommandFixture(t, filepath.Join(root, "implementations", "flip.ts"), "/** @go "+tags+" */\nexport function flipBox() {}\n")
		return Run(context.Background(), root, []string{"implementations", "update"}, &log, &log)
	}
	if err := run(pkg + "(*Box).Flip\n * @goUses " + pkg + "negate\n * @goUses " + pkg + "(*Box).read"); err != nil {
		t.Fatal(err)
	}
	lockPath := filepath.Join(root, "implementations", callableimplementation.LockName)
	payload, err := os.ReadFile(lockPath)
	if err != nil {
		t.Fatal(err)
	}
	var actual callableimplementation.Lock
	if err := json.Unmarshal(payload, &actual); err != nil || len(actual.Modules) != 1 || len(actual.Modules[0].Callables) != 1 {
		t.Fatalf("missing contract: %v", err)
	}
	claim := actual.Modules[0].Callables[0]
	if claim.Export != "flipBox" || !strings.HasSuffix(claim.SourceIdentity, "|receiver=*example.test/override/other.Box|name=Flip") || len(claim.SourceDependencies) != 2 || !strings.HasSuffix(claim.SourceDependencies[0], "|name=read") || !strings.HasSuffix(claim.SourceDependencies[1], "|name=negate") {
		t.Fatalf("method claim=%+v", claim)
	}
	for _, tags := range []string{"Flip", "Box.Flip", pkg + "Box.Flip", pkg + "(*Wrapped).Flip", pkg + "(*Box).Flip kernel", pkg + "(*Box).Flip @goUses negate", pkg + "(*Box).Flip @goUses " + pkg + "(*Box).Flip", pkg + "(*Box).Flip @goUses " + pkg + "negate @goUses " + pkg + "negate", pkg + "(*Box).Flip @goUses example.test/override#Flip", pkg + "negate @go " + pkg + "negate"} {
		if err := run(tags); err == nil {
			t.Fatalf("invalid target %q accepted", tags)
		}
	}
	after, err := os.ReadFile(lockPath)
	if err != nil || !bytes.Equal(after, payload) {
		t.Fatal("failed request replaced prior lock")
	}
}

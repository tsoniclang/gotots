package command

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"maps"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tsoniclang/gotots/internal/config"
	corefixture "github.com/tsoniclang/gotots/internal/testfixture/tsoniccore"
)

func TestEnclosingIndexExecutionImplementation(t *testing.T) {
	root := t.TempDir()
	if err := corefixture.InstallResolutionOnly(root); err != nil {
		t.Fatal(err)
	}
	writeCommandFixture(t, filepath.Join(root, "go.mod"), "module example.com/anchors\n\ngo 1.28\n")
	writeCommandFixture(t, filepath.Join(root, "main.go"), `package main

import "unsafe"

type Key struct{ Tag int32 }
type Middle struct{ Key }

func main() {
	item := &Owner{}
	key := &item.Key
	middle := (*Middle)(unsafe.Pointer(key))
	owner := (*Owner)(unsafe.Pointer(key))
	if owner != item || middle != &item.Middle { panic("wrong owner") }
}
`)
	writeCommandFixture(t, filepath.Join(root, "owner.go"), "package main\n\ntype Owner struct{ Middle; Seen bool }\n")
	const module = `export function createEnclosingIndexes() {
    return function index<Key extends object, Parent>() {
        return new WeakMap<Key, Parent>();
    };
}
`
	const selection = `{
  "schemaVersion": 6,
  "distribution": {"root": %q},
  "source": {"root": ".", "package": ".", "mode": "main"}
}`
	writeCommandFixture(t, filepath.Join(root, "gotots.json"), fmt.Sprintf(selection, repositoryRoot(t)))
	ctx := context.Background()
	run := func(args ...string) error {
		var log bytes.Buffer
		return Run(ctx, root, append([]string{"build"}, args...), &log, &log)
	}
	generated := filepath.Join(root, "generated")
	if err := run(); err != nil {
		t.Fatal(err)
	}
	ordinary := readGeneratedTypeScript(t, generated)
	if !strings.Contains(ordinary, "new WeakMap<Key$Storage,") || strings.Contains(ordinary, "createEnclosingIndexes") ||
		readGeneratedTree(t, generated)["support/enclosing-index.ts"] != "" {
		t.Fatal("ordinary enclosing storage lost the native index")
	}
	setContract := func(source string) {
		t.Helper()
		project, err := config.Load(config.Request{ConfigPath: filepath.Join(root, "gotots.json")})
		if err != nil {
			t.Fatal(err)
		}
		program, err := loadProgram(ctx, project)
		if err != nil {
			t.Fatal(err)
		}
		writeCommandFixture(t, filepath.Join(root, "binding.ts"), source)
		writeCommandFixture(t, filepath.Join(root, "binding.json"), fmt.Sprintf(`{
  "package": ".", "mode": "main", "sourceProgramDigest": %q,
  "boundedIntegers":"none", "goroutines":"reject",
  "enclosingIndex":{"source":"binding.ts","sourceDigest":"%x"}
}`, program.SourceDigest(), sha256.Sum256([]byte(source))))
	}
	writeCommandFixture(t, filepath.Join(root, "shared.d.ts"), "declare module \"@fixture/dependency\" {}\n")
	selected := func() error {
		return run("--execution-implementation", "binding.json", "--implementation-certification-source", "shared.d.ts")
	}
	setContract(module)
	if err := selected(); err != nil {
		t.Fatal(err)
	}
	printed := readGeneratedTypeScript(t, generated)
	prior := readGeneratedTree(t, generated)
	if !strings.Contains(prior["support/enclosing-index.ts"], "export const enclosingIndex:") ||
		strings.Count(printed, "= createEnclosingIndexes();") != 1 ||
		strings.Count(printed, "support/enclosing-index.js") != 2 ||
		!strings.Contains(printed, "= enclosingIndex<Key$Storage, Pointer<Middle>>();") ||
		!strings.Contains(printed, "= enclosingIndex<Key__from_main$Storage, Pointer<Owner>>();") ||
		strings.Contains(printed, "new WeakMap<Key$Storage,") {
		t.Fatal("expected one selected factory shared across two files and two independent enclosing views")
	}
	refuse := func(part string) {
		t.Helper()
		if err := selected(); err == nil || !strings.Contains(err.Error(), part) {
			t.Fatalf("expected refusal containing %q, received %v", part, err)
		}
		if !maps.Equal(prior, readGeneratedTree(t, generated)) {
			t.Fatal("failed selection replaced accepted output")
		}
	}
	writeCommandFixture(t, filepath.Join(root, "binding.ts"), module+"\n")
	refuse("digest")
	setContract(module + "export function extra() {}\n")
	refuse("exports")
	setContract("export function createEnclosingIndexes() { return 1; }\n")
	refuse("typecheck")
	setContract(strings.Replace(module, "return new WeakMap<Key, Parent>();", "return new WeakMap<Key, Parent>() as WeakMap<Key, Parent>;", 1))
	refuse("unchecked-type-assertion")
	setContract("Symbol();\n" + module)
	refuse("executable-top-level")
	setContract(strings.Replace(module, "new WeakMap<Key, Parent>()", "new WeakMap<Key, boolean>()", 1))
	refuse("typecheck")
	writeCommandFixture(t, filepath.Join(root, "main.go"), "package main\nfunc main() {}\n")
	writeCommandFixture(t, filepath.Join(root, "owner.go"), "package main\n")
	setContract(module)
	refuse("no enclosing")
}

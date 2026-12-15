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

	"github.com/tsoniclang/gotots/internal/config"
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
  "schemaVersion": 6,
  "implementations":{"root":"implementations","certificationSources":["core.d.ts"]},
  "distribution": {"root": "`+filepath.ToSlash(repositoryRoot(t))+`"},
  "source": {"root": ".", "package": ".", "mode": "exported"},
  "go": {"goos": "`+runtime.GOOS+`", "goarch": "`+runtime.GOARCH+`", "cgo": false, "tags": []},
  "semantics": {"evaluationOrder": "direct"},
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

func TestWholeFileImplementation(t *testing.T) {
	root := overrideProject(t)
	run := func(args ...string) error {
		return Run(context.Background(), root, args, io.Discard, io.Discard)
	}
	update := func() error { return run("implementations", "update") }
	dir := filepath.Join(root, "implementations")
	path := filepath.Join(dir, "flip.ts")
	const source = `package example
type Flag struct{ Enabled bool }
const Enabled = true
var ready bool
func init() { ready = Enabled }
func Flip(value bool) bool { return invert(abandoned(value)) }
func (flag Flag) Verify(value bool) bool { go func(){}(); return value == false }
func Keep(value bool) bool { go func(){}(); return value }
func hidden(value bool) bool { return !value }
`
	writeCommandFixture(t, filepath.Join(root, "source.go"), source)
	writeCommandFixture(t, filepath.Join(root, "abandoned.go"), "package example\nfunc abandoned(value bool) bool { return leaf(value) }\n")
	writeCommandFixture(t, filepath.Join(root, "leaf.go"), "package example\nfunc leaf(value bool) bool { go func(){}(); return value }\n")
	writeCommandFixture(t, filepath.Join(root, "new.go"), "package example\nfunc newCallee(value bool) bool { return value }\n")
	writeCommandFixture(t, filepath.Join(root, "retained.go"), "package example\nfunc invert(value bool) bool { return !value }\nfunc (Flag) check(value bool) bool { return newCallee(value) }\nfunc (Flag) unused(value bool) bool { go func(){}();return value }\n")
	writeCommandFixture(t, filepath.Join(root, "other.go"), "package example\nfunc Other(value bool) bool { return ready && value }\nfunc Check(value bool) bool { return Flag{}.Verify(value) }\nfunc Capture(flag Flag) func(bool) bool { return flag.Verify }\nfunc Expression() func(Flag, bool) bool { return Flag.Verify }\n")
	writeCommandFixture(t, filepath.Join(root, "excluded.go"), "//go:build excluded\n\npackage example\nfunc Flip(value bool) bool {return value}\n")
	const implementation = `import { Flag } from "../modules/example.test/override/_root/source.js";
import { invert as original } from "../modules/example.test/override/_root/retained.js";
function normalize(value: boolean): boolean { return original(hidden(!value)); }
function shadow(Flag: { unused(value: boolean): boolean }, value: boolean): boolean { return Flag.unused(value); }
/** @goFile example.test/override#source.go */
export function Flip(value: boolean): boolean { return shadow({ unused: normalize }, value); }
/** @go example.test/override#Flag.Verify */
export function fastVerify(_receiver: Flag, value: boolean): boolean { return Flag.check(_receiver, !value); }
/** @go example.test/override#Keep */
export function fastKeep(value: boolean): boolean { return value; }
export function hidden(value: boolean): boolean { return !value; }
`
	writeCommandFixture(t, path, implementation)
	if err := update(); err != nil {
		t.Fatal(err)
	}
	original, err := callableimplementation.ReadLock(dir)
	if err != nil || len(original.Modules) != 1 || len(original.Modules[0].Callables) != 4 || original.Modules[0].GoFile != "source.go" {
		t.Fatalf("expected exactly the selected file: %v", err)
	}
	if err := run("build"); err != nil {
		t.Fatal(err)
	}
	output := readGeneratedTypeScript(t, filepath.Join(root, "generated"))
	for _, name := range []string{"fastKeep", "Flip", "Other", "$state.ready = Enabled", "hidden", "Flag.Verify(Flag.$copy(", "static readonly Verify:", "= fastVerify;", "= hidden", "const Keep:", "= fastKeep;"} {
		if !strings.Contains(output, name) {
			t.Fatalf("missing generated or authored binding %s", name)
		}
	}
	files := readGeneratedTree(t, filepath.Join(root, "generated"))
	const prefix = "modules/example.test/override/_root/"
	for _, filename := range []string{"abandoned", "leaf"} {
		if _, found := files[prefix+filename+".ts"]; found || strings.Contains(output, filename+".js") {
			t.Fatalf("retained dead original source dependency %s", filename)
		}
	}
	if !strings.Contains(files[prefix+"retained.ts"], "function invert(") {
		t.Fatal("import through a private implementation helper lost its Go binding")
	}
	if !strings.Contains(files[prefix+"new.ts"], "function newCallee(") {
		t.Fatal("a method used only by the replacement lost its transitive dependency")
	}
	for _, text := range []string{"function Keep(", "return fastVerify(", "return fastKeep(", "static Verify("} {
		if strings.Contains(output, text) {
			t.Fatalf("forwarding declaration survived: %s", text)
		}
	}
	writeCommandFixture(t, path, strings.NewReplacer("_receiver: Flag", "_receiver: object", "Flag.check(_receiver, !value)", "!value").Replace(implementation))
	if err := update(); err != nil {
		t.Fatal(err)
	}
	if err := run("build"); err == nil || !strings.Contains(err.Error(), "differs from implementation") {
		t.Fatalf("broad instance receiver was not rejected: %v", err)
	}
	writeCommandFixture(t, path, implementation)
	if err := update(); err != nil {
		t.Fatal(err)
	}
	project, err := config.Load(config.Request{ConfigPath: filepath.Join(root, "gotots.json")})
	if err != nil {
		t.Fatal(err)
	}
	program, err := loadProgram(context.Background(), project)
	if err != nil {
		t.Fatal(err)
	}
	for _, change := range []struct{ file, want string }{
		{"other.go", "outside"},
		{"missing.go", "selected"},
	} {
		wrong := original.Modules[0]
		wrong.GoFile = change.file
		prepared, err := callableimplementation.PrepareAll(callableimplementation.Config{
			TSGoTool: project.TSGoTool(), Root: dir, Documents: []callableimplementation.Document{wrong}, BuildProfile: program.BuildProfile(), Compilation: wrong.Compilation,
		})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := prepared.Join(program); err == nil || !strings.Contains(err.Error(), change.want) {
			t.Fatalf("accepted wrong file %s: %v", change.file, err)
		}
	}
	for _, change := range []struct{ from, to, want string }{
		{"#Keep", "#Other", "outside"},
		{"#source.go", "#excluded.go", "selected"},
		{"#source.go", "#../source.go", "basename"},
		{"example.test/override#source.go", "source.go", "import path"},
		{"@go example.test/override#Keep", "@goFile example.test/override#source.go", "@goFile"},
		{"#Keep", "#Flip", "duplicate"},
	} {
		writeCommandFixture(t, path, strings.Replace(implementation, change.from, change.to, 1))
		if err := update(); err == nil || !strings.Contains(err.Error(), change.want) {
			t.Fatalf("file mutation %s: %v", change.to, err)
		}
	}
	writeCommandFixture(t, path, implementation)
	writeCommandFixture(t, filepath.Join(root, "source.go"), source+"func missing(value bool) bool { return value }\n")
	for _, command := range [][]string{{"implementations", "update"}, {"implementations", "check"}, {"build"}} {
		if err := run(command...); err == nil || !strings.Contains(err.Error(), "missing") {
			t.Fatalf("%v failed to report new private declaration: %v", command, err)
		}
	}
	if err := original.Check(dir); err != nil {
		t.Fatal("failed selection overwrote the reviewed lock")
	}
}

func TestImplementationGraphExcludesUnusedPrivateHelpers(t *testing.T) {
	root := overrideProject(t)
	run := func(args ...string) error {
		return Run(context.Background(), root, args, io.Discard, io.Discard)
	}
	writeCommandFixture(t, filepath.Join(root, "source.go"), `package example
func Flip(value bool) bool { return old(value) }
`)
	writeCommandFixture(t, filepath.Join(root, "old.go"), `package example
func old(value bool) bool { go func(){}();return !value }
`)
	writeCommandFixture(t, filepath.Join(root, "extra.go"), `package example
func next(value bool) bool { go func(){}();return !value }
func orphan(value bool) bool { go func(){}();return value }
func relay(value bool) bool { go func(){}();return value }
`)
	writeCommandFixture(t, filepath.Join(root, "implementations", "flip.ts"), `import { old } from "../modules/example.test/override/_root/old.js";
import { next as second, orphan } from "../modules/example.test/override/_root/extra.js";
import { relayFast } from "./next.js";
function dormant(value: boolean): boolean { return recurse(old(value)); }
function recurse(value: boolean): boolean { return dormant(orphan(value)); }
function pass(fn: (value: boolean) => boolean, value: boolean): boolean { return fn(value); }
/** @go example.test/override#Flip */
export function flip(value: boolean): boolean { return relayFast(pass(second, value)); }
`)
	writeCommandFixture(t, filepath.Join(root, "implementations", "next.ts"), `/** @go example.test/override#next */
export function nextFast(value: boolean): boolean { return !value; }
/** @go example.test/override#relay */
export function relayFast(value: boolean): boolean { return value; }
`)
	if err := run("implementations", "update"); err != nil {
		t.Fatal(err)
	}
	if err := run("build"); err != nil {
		t.Fatal(err)
	}
	files := readGeneratedTree(t, filepath.Join(root, "generated"))
	const prefix = "modules/example.test/override/_root/"
	if _, ok := files[prefix+"old.ts"]; ok {
		t.Fatal("dead import emitted a Go file")
	}
	if !strings.Contains(files[prefix+"extra.ts"], "= nextFast;") || !strings.Contains(files[prefix+"extra.ts"], "= relayFast;") || strings.Contains(files[prefix+"extra.ts"], "function orphan(") {
		t.Fatal("incorrect replacement selection")
	}
	flip := files["implementations/flip.ts"]
	if !strings.Contains(flip, "pass(second, value)") || strings.Contains(flip, "orphan") || strings.Contains(flip, "old.js") || strings.Contains(flip, "dormant") {
		t.Fatalf("wrong live helper and import set: %q", flip)
	}
}

func TestKernelImplementationOperations(t *testing.T) {
	root := overrideProject(t)
	run := func(args ...string) error {
		return Run(context.Background(), root, args, io.Discard, io.Discard)
	}
	writeCommandFixture(t, filepath.Join(root, "generic.go"), `package example
func zero[T any](input T) T { go func(){}(); var zero T; return zero }
func CheckZero(input bool) bool { return zero(input) }
`)
	path := filepath.Join(root, "implementations", "generic.ts")
	const generic = `/** @go example.test/override#zero kernel zero:T */
export function fastZero<T>(zero: () => T, value: T): T { return zero(); }
`
	writeCommandFixture(t, path, generic)
	if err := run("implementations", "update"); err != nil {
		t.Fatal(err)
	}
	if err := run("build"); err != nil {
		t.Fatal(err)
	}
	output := readGeneratedTypeScript(t, filepath.Join(root, "generated"))
	if !strings.Contains(output, "const zero$kernel:") || !strings.Contains(output, "= fastZero;") ||
		strings.Contains(output, "return fastZero(") || strings.Contains(output, "function zero$kernel") {
		t.Fatal("kernel does not bind the selected implementation directly")
	}
	writeCommandFixture(t, filepath.Join(root, "store.go"), `package example
type Store[K comparable, V any] struct { entries map[K]*V }
func (s *Store[K,V]) Load(key K) *V { return s.entries[key] }
`)
	const store = `/** @go example.test/override#(*Store).Load kernel map_construct:s.entries zero:V */
export function load() {}
`
	writeCommandFixture(t, path, store)
	if err := run("implementations", "update"); err != nil {
		t.Fatal(err)
	}
	for _, change := range []string{
		"kernel", "kernel zero:T", "kernel zero:V zero:V", "kernel unknown:V",
		"kernel map_construct:other.entries", "kernel map_construct:s.missing",
		"kernel map_construct:key", "kernel map_construct:s", "kernel map_construct:s.",
		"zero:V",
	} {
		writeCommandFixture(t, path, strings.Replace(store, "kernel map_construct:s.entries zero:V", change, 1))
		if err := run("implementations", "update"); err == nil {
			t.Fatalf("invalid operation selection %q was accepted", change)
		}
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
	if err := run(pkg + "(*Box).Flip"); err != nil {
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
	if claim.Export != "flipBox" || !strings.HasSuffix(claim.SourceIdentity, "|receiver=*example.test/override/other.Box|name=Flip") {
		t.Fatalf("method claim=%+v", claim)
	}
	for _, tags := range []string{"Flip", "Box.Flip", pkg + "Box.Flip", pkg + "(*Wrapped).Flip", pkg + "(*Box).Flip kernel", pkg + "(*Box).Flip\n * @goUses " + pkg + "negate", pkg + "(*Box).Flip @goUses negate", pkg + "(*Box).Flip @goUses " + pkg + "(*Box).Flip", pkg + "(*Box).Flip @goUses " + pkg + "negate @goUses " + pkg + "negate", pkg + "(*Box).Flip @goUses example.test/override#Flip", pkg + "negate @go " + pkg + "negate"} {
		if err := run(tags); err == nil {
			t.Fatalf("invalid target %q accepted", tags)
		}
	}
	after, err := os.ReadFile(lockPath)
	if err != nil || !bytes.Equal(after, payload) {
		t.Fatal("failed request replaced prior lock")
	}
}

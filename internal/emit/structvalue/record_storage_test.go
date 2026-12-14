package structvalue_test

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

func TestDirectRecordStorage(t *testing.T) {
	emission, err := compileTemporaryStructProgram(t, `package boundary
type Flags uint32
type Record struct { Count Flags; Next *Record }
type Peer struct { Count Flags; Next *Record }
type WithMethod struct { Count Flags }
func (r WithMethod) Read() Flags { return r.Count }
type Composite struct { Part WithMethod }

func (r *Record) Increment() { r.Count++ }
type RecordPointer *Record
type PeerPointer *Peer
type MethodPointer *WithMethod
type CompositePointer *Composite
func Address() RecordPointer { value:=Record{Count: 3}; return RecordPointer(&value) }
func Other() PeerPointer { value:=Peer{}; return PeerPointer(&value) }
func Copy(r *Record) Record { return *r }
func Use(p *Record, q *Record) bool { *q = Copy(p); p.Increment(); return *q != *p }
func Method() MethodPointer { value:=WithMethod{Count: 4};return MethodPointer(&value) }
func Nested() CompositePointer { value:=Composite{}; return CompositePointer(&value) }
`)
	if err != nil {
		t.Fatal(err)
	}
	source := structTargetSource(t, emission)
	for _, name := range []string{"Record", "Peer"} {
		class := targetClass(t, source, name)
		assertErasedBrand(t, name, class.Members()[0])
		for _, member := range class.Members() {
			switch member.(type) {
			case tsgo.GetAccessorDeclaration, tsgo.SetAccessorDeclaration:
				t.Fatalf("%s reprojects a direct storage field", name)
			}
		}
		for _, method := range []string{"$storageOf", "$fromStorage"} {
			projection := targetMethod(t, class, method)
			statements := projection.Body().(tsgo.Block).Statements()
			if len(statements) != 1 {
				t.Fatalf("%s.%s is not a single return", name, method)
			}
			value := statements[0].(tsgo.ReturnStatement).Expression()
			if identifier, ok := value.(tsgo.Identifier); !ok || identifier.Text() != targetName(projection.Parameters()[0].Name()) {
				t.Fatalf("%s.%s must return the exact input, got %T", name, method, value)
			}
		}
	}
	for _, name := range []string{"WithMethod", "Composite"} {
		view := targetMethod(t, targetClass(t, source, name), "$fromStorage")
		result := view.Body().(tsgo.Block).Statements()[0].(tsgo.ReturnStatement).Expression()
		if _, ok := result.(tsgo.NewExpression); !ok {
			t.Fatalf("%s lost its required logical view", name)
		}
	}
	dir := t.TempDir()
	paths, module := materializeStructProgramWithGolden(t, dir, emission, false)
	writeProgramFile(t, filepath.Join(dir, "package.json"), "{\"type\":\"module\"}\n")
	compileStructTypeScript(t, dir, paths)
	mutation := filepath.Join(dir, "mutation.ts")
	writeProgramFile(t, mutation, `import type { Record, Peer } from "`+module+`";
declare const value: Record;
const crossed: Peer = value;
`)
	err = strictTypecheck(dir, append(paths, mutation))
	var compilerError *tsgo.CompilerError
	if !errors.As(err, &compilerError) || !strings.Contains(compilerError.Diagnostics, "TS2322") ||
		!strings.Contains(compilerError.Diagnostics, "$goType") {
		t.Fatalf("expected distinct nominal records, got %v", err)
	}
}

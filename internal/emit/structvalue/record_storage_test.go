package structvalue_test

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

func TestMutableRecordAndAggregateAppendTypes(t *testing.T) {
	emission, err := compileTemporaryStructProgram(t, `package boundary
type Record struct { Next *Record }
type List struct { Items []Record }
func Link(next *Record) Record {
    item := Record{}
    item.Next = next
    return item
}
func Declare(next *Record) Record {
    var item Record
    item.Next = next
    return item
}
func Extend(list *List, item Record, items []Record) {
    list.Items = append(list.Items, item)
    list.Items = append(list.Items, items...)
}
`)
	if err != nil {
		t.Fatal(err)
	}
	source := structTargetSource(t, emission)
	for _, name := range []string{"Link", "Declare"} {
		body := targetFunction(t, source, name).Body().(tsgo.Block)
		local := body.Statements()[0].(tsgo.VariableStatement).DeclarationList().Declarations()[0]
		reference, ok := local.Type().(tsgo.TypeReferenceNode)
		if !ok || targetName(reference.TypeName()) != "Record" {
			t.Errorf("%s infers a mutable Go record from its initial field values", name)
		}
	}
	receivers := 0
	for _, statement := range targetFunction(t, source, "Extend").Body().(tsgo.Block).Statements() {
		variable, ok := statement.(tsgo.VariableStatement)
		if !ok {
			continue
		}
		local := variable.DeclarationList().Declarations()[0]
		_, field := targetProperty(local.Initializer())
		if field != "Items" {
			continue
		}
		receivers++
		reference, ok := local.Type().(tsgo.TypeReferenceNode)
		if !ok || len(reference.TypeArguments()) != 1 {
			t.Errorf("aggregate receiver %d lacks its slice type", receivers)
			continue
		}
		element, ok := reference.TypeArguments()[0].(tsgo.TypeReferenceNode)
		if !ok || targetName(element.TypeName()) != "Record$Storage" {
			t.Errorf("aggregate receiver %d lost its canonical element type", receivers)
		}
	}
	if receivers != 2 {
		t.Fatalf("got %d field receivers, want single and spread append", receivers)
	}
	dir := t.TempDir()
	paths, _ := materializeStructProgramWithGolden(t, dir, emission, false)
	compileStructTypeScript(t, dir, paths)
}

func TestDirectRecordStorage(t *testing.T) {
	emission, err := compileTemporaryStructProgram(t, `package boundary
type Flags uint32
type Record struct { Count Flags; Next *Record }
type Peer struct { Count Flags; Next *Record }
type WithMethod struct { Count Flags; _ uint32 }
func (r WithMethod) Read() Flags { return r.Count }
type Composite struct { Part WithMethod }
type Entry = Record
type Pair struct { Left Entry; Right Record }
type Group struct { Pair; Next *Group }
type Mixed struct { Records Pair; Projected Composite }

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
func slot[T any](value T) *T { items:=[]T{value}; return &items[0] }
func DirectSlot() *Record { return slot(Record{}) }
func ProjectedSlot() *WithMethod { return slot(WithMethod{}) }
func DirectGroup() *Group { return slot(Group{}) }
func MixedGroup() *Mixed { return slot(Mixed{}) }
func Update(group *Group) bool {
    entry:=&group.Left
    other:=*group
    other.Left.Count++
    *group=other
    return entry==&group.Left && entry.Count==other.Left.Count
}
`)
	if err != nil {
		t.Fatal(err)
	}
	source := structTargetSource(t, emission)
	for _, name := range []string{"Record", "Peer", "Pair", "Group"} {
		class := targetClass(t, source, name)
		if len(class.HeritageClauses()) != 0 {
			t.Errorf("%s added an instance contract for identity storage", name)
		}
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
	heritage := targetClass(t, source, "WithMethod").HeritageClauses()
	if len(heritage) != 1 || heritage[0].Token() != tsgo.HeritageClauseTokenKindImplementsKeyword {
		t.Fatal("generic storage lost the contract for a nonidentity projection")
	}
	found := false
	for _, entry := range heritage[0].Types() {
		reference, ok := entry.(tsgo.TypeReferenceNode)
		if !ok || targetName(reference.TypeName()) != "GoContainerStoredValue" || len(reference.TypeArguments()) != 1 {
			continue
		}
		argument, ok := reference.TypeArguments()[0].(tsgo.TypeReferenceNode)
		found = ok && targetName(argument.TypeName()) == "WithMethod$Storage"
	}
	if !found {
		t.Fatal("nonidentity container element lost its exact associated storage type")
	}
	for _, name := range []string{"WithMethod", "Composite", "Mixed"} {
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

func TestConcreteMethodDoesNotRequireStorageView(t *testing.T) {
	project, emission := compileValueSourceProgram(t, `package valuesource

type Span struct { Start int32; End int32 }
func (span Span) Pos() int32 { return span.Start }
func (span Span) Move(delta int32) int32 {
	span.Start += delta
	return span.Start
}
type Node struct { Span }
func Position(node Node) int32 { return node.Start }
type reader interface { Pos() int32 }
func read(value reader) int32 { return value.Pos() }
func slot[T any](value T) *T { items := []T{value}; return &items[0] }
func Address(value Node) *Node { return slot(value) }
func Escape(value Span) *int32 { return &value.Start }
func Run(seed int32) int32 {
	node := Node{Span{seed+4, 9}}
	bound := node.Pos
	unbound := Span.Pos
	moved := node.Move(2)
	node.Start += 3
	return bound()*1000 + unbound(node.Span)*100 + read(node)*10 + moved
}
`)
	source := structTargetSource(t, emission)
	for _, name := range []string{"Span", "Node"} {
		class := targetClass(t, source, name)
		method := targetMethod(t, class, "$fromStorage")
		result := method.Body().(tsgo.Block).Statements()[0].(tsgo.ReturnStatement).Expression()
		if _, ok := result.(tsgo.Identifier); !ok {
			t.Errorf("%s allocates a logical wrapper on read", name)
		}
	}
	for _, name := range []string{"Pos", "Move"} {
		method := targetMethod(t, targetClass(t, source, "Span"), name)
		if !hasModifier(method.Modifiers(), tsgo.SyntaxKindStaticKeyword) || len(method.Parameters()) == 0 {
			t.Errorf("Span.%s does not take its value receiver explicitly", name)
		}
	}
	result := targetFunction(t, source, "Position").Body().(tsgo.Block).Statements()[0].(tsgo.ReturnStatement).Expression()
	outer, ok := result.(tsgo.PropertyAccessExpression)
	if !ok || targetName(outer.Name()) != "Start" {
		t.Fatalf("unexpected promoted read %T", result)
	}
	if base, field := targetProperty(outer.Expression()); base != "node" || field != "Span" {
		t.Fatalf("direct promoted receiver is %s.%s, want node.Span", base, field)
	}
	compareValueSourceRun(t, project, emission)
}

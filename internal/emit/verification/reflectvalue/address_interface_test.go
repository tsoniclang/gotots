package reflectvalue_test

import (
	"strings"
	"testing"
)

func TestReflectedGenericMethodSelection(t *testing.T) {
	verifyReflectCanonical(t, `package reflectvalue

import "reflect"

type Box[Value any] struct { item Value }
func (box *Box[Value]) Read() Value { return box.item }
func (box *Box[Value]) Take[Other any](input Other) Other { return input }
type Wrapper struct { Box[int] }
type reader interface{ Read() int }
type taker interface{ Take(int) int }

func Example() bool {
	var box Wrapper
	source := reflect.TypeOf(&box)
	return box.Take(9) == 9 && source.Implements(reflect.TypeOf((*reader)(nil)).Elem()) &&
		!source.Implements(reflect.TypeOf((*taker)(nil)).Elem())
}`, "Example", "reflectvalue", `console.log(Example());`, `package main
import ("fmt"; fixture "example.com/reflectvalue")
func main() {
	if !fixture.Example() { panic("wrong runtime method set") }
	fmt.Println(true)
}`)
}

func TestLexicalReflectedRecord(t *testing.T) {
	verifyReflectCanonical(t, `package reflectvalue
import "reflect"
func makeRecord(input int) any {
	type record struct { Number int }
	return &record{Number:input}
}
func read(input any) int {
	type record struct { Number int }
	if reflect.TypeOf(input) == reflect.TypeOf((*record)(nil)) { return -1 }
	value := reflect.ValueOf(input).Elem().Field(0)
	original := value.Int()
	value.SetInt(original+1)
	return int(original)
}
func localInterface() reflect.Type {
	type contract interface { Method() }
	return reflect.TypeFor[contract]()
}
func Example() bool {
	first := makeRecord(8)
	second := makeRecord(10)
	return localInterface() == localInterface() && reflect.TypeOf(first) == reflect.TypeOf(second) &&
		read(first) == 8 && read(second) == 10 && read(first) == 9
}`, "Example", "reflectvalue", `console.log(Example());`, `package main
import ("fmt"; fixture "example.com/reflectvalue")
func main() {
	if !fixture.Example() { panic("incorrect local reflection") }
	fmt.Println(true)
}`)
}

func TestReflectedFieldIteration(t *testing.T) {
	verifyReflectCanonical(t, `package reflectvalue
import "reflect"
type record struct { A int; B int; C int }
func Example() bool {
	item := record{1,2,3}
	view := reflect.ValueOf(&item).Elem()
	fields := view.Fields()
	seen := 0
	for descriptor, field := range fields {
		seen++
		if seen == 1 {
			if descriptor.Name != "A" || field.Int() != 1 { return false }
			item.B = 9
		} else {
			if descriptor.Name != "B" || field.Int() != 9 { return false }
			field.SetInt(7)
			break
		}
	}
	return seen == 2 && item.B == 7 && item.C == 3
}`, "Example", "reflectvalue", `console.log(Example());`, `package main
import ("fmt"; fixture "example.com/reflectvalue")
func main() {
	if !fixture.Example() { panic("incorrect reflected fields") }
	fmt.Println(true)
}`)
}

func TestOpenReflectedAssertions(t *testing.T) {
	verifyReflectCanonical(t, `package reflectvalue

import "reflect"

type value int
func (number *value) Read() int { return int(*number) }

type reader interface { Read() int }
type source struct { current reflect.Value; visits int }
func (item *source) next() reflect.Value { item.visits++; return item.current }
func (item *source) take[T any]() (T, bool) { return reflect.TypeAssert[T](item.next()) }

func Example() bool {
	number := value(9)
	item := &source{current:reflect.ValueOf(&number)}
	pointer, hit := item.take[*value]()
	method, implements := item.take[reader]()
	other, miss := item.take[*int]()
	return item.visits == 3 && hit && pointer == &number && implements && method.Read() == 9 && !miss && other == nil
}`, "Example", "reflectvalue", `console.log(Example());`, `package main
import ("fmt"; fixture "example.com/reflectvalue")
func main() {
	if !fixture.Example() { panic("wrong reflected operation") }
	fmt.Println(true)
}`)
}

// TestReflectAddressInterfacesCanonicalizeWithNativeEvidence proves that
// addresses produced from pointer elements, struct fields, and slice elements
// recover the exact pointer interface and asserted method contracts. Native Go
// evidence independently fixes the expected identity and mutation behavior.
func TestReflectAddressInterfacesCanonicalizeWithNativeEvidence(t *testing.T) {
	source := `package reflectvalue

import (
	"fmt"
	"reflect"
)

type Label string

func (label *Label) UnmarshalText(text []byte) error {
	*label = Label(string(text))
	return nil
}

type Decoder interface {
	Decode([]byte) error
}

func (label *Label) Decode(text []byte) error {
	*label = Label(string(text))
	return nil
}

type Holder struct {
	Value Label
}

type GenericLabel[T ~string] struct {
	Value T
}

func (label *GenericLabel[T]) Decode(text []byte) error {
	label.Value = T(string(text))
	return nil
}

type GenericHolder struct {
	Value GenericLabel[string]
}

func Addresses() string {
	direct := Label("direct")
	directValue := reflect.ValueOf(&direct).Elem()
	directPointer, directOK := reflect.TypeAssert[*Label](directValue.Addr())
	directAgain, directAgainOK := reflect.TypeAssert[*Label](directValue.Addr())
	interfacePointer, interfaceOK := directValue.Addr().Interface().(*Label)
	directDecoder, directDecoderOK := directValue.Addr().Interface().(Decoder)
	reflectedDecoder, reflectedDecoderOK := reflect.TypeAssert[Decoder](directValue.Addr())
	recoveredType := reflect.ValueOf(directValue.Addr().Interface()).Type()
	_ = directDecoder.Decode([]byte("interface"))
	_ = reflectedDecoder.Decode([]byte("reflected"))

	holder := Holder{Value: "field"}
	fieldValue := reflect.ValueOf(&holder).Elem().Field(0)
	fieldPointer, fieldOK := reflect.TypeAssert[*Label](fieldValue.Addr())
	fieldDecoder, fieldDecoderOK := fieldValue.Addr().Interface().(Decoder)
	_ = fieldDecoder.Decode([]byte("updated"))

	values := []Label{"slice"}
	sliceValue := reflect.ValueOf(values).Index(0)
	slicePointer, sliceOK := reflect.TypeAssert[*Label](sliceValue.Addr())
	sliceDecoder, sliceDecoderOK := reflect.TypeAssert[Decoder](sliceValue.Addr())
	_ = sliceDecoder.Decode([]byte("indexed"))

	genericHolder := GenericHolder{Value: GenericLabel[string]{Value: "generic"}}
	genericValue := reflect.ValueOf(&genericHolder).Elem().Field(0)
	genericDecoder, genericDecoderOK := reflect.TypeAssert[Decoder](genericValue.Addr())
	_ = genericDecoder.Decode([]byte("instantiated"))

	return fmt.Sprintf(
		"%t %t %t %t %t %t %t %t %s/%s %q %t %t %t %q %t %t %t %q %t %q",
		directOK, directAgainOK,
		directPointer == directAgain,
		interfaceOK, interfacePointer == directPointer,
		directDecoderOK, reflectedDecoderOK,
		recoveredType == directValue.Addr().Type(),
		directValue.Addr().Type().Kind(), directValue.Addr().Elem().Kind(), direct,
		fieldOK, fieldPointer != nil, fieldDecoderOK, holder.Value,
		sliceOK, slicePointer != nil, sliceDecoderOK, values[0],
		genericDecoderOK, genericHolder.Value.Value,
	)
}
`
	typescriptRunner := `const facts = Addresses();
console.log(facts);
`
	goRunner := `package main

import (
	"fmt"

	fixture "example.com/reflectvalue"
)

func main() {
	fmt.Println(fixture.Addresses())
}
`
	verifyReflectCanonicalInspect(
		t,
		source,
		"Addresses",
		"reflectvalue",
		typescriptRunner,
		goRunner,
		func(artifacts renderedArtifacts) {
			const adapter = "$goInterfaceAdapter$PointerTo_Named_reflectvalue$GenericLabelOf_string"
			start := strings.Index(artifacts.printed, "export class "+adapter)
			if start < 0 {
				start = strings.Index(artifacts.printed, "export const "+adapter)
			}
			if start < 0 {
				t.Fatalf("address-only generic adapter %q is absent", adapter)
			}
			end := len(artifacts.printed)
			if relative := strings.Index(artifacts.printed[start+1:], "\nexport "); relative >= 0 {
				end = start + 1 + relative
			}
			if !strings.Contains(artifacts.printed[start:end], "Decode(") {
				t.Fatalf("address-only generic adapter %q lacks its asserted interface contract", adapter)
			}
		},
	)
}

func TestReflectAddressDoesNotDemandChildPointerReflectionClosure(t *testing.T) {
	source := `package reflectvalue

import "reflect"

type Field int

type Record struct {
	Value Field
}

func Audit() int {
	record := Record{Value: 42}
	return int(reflect.ValueOf(&record).Elem().Field(0).Int())
}
`
	verifyReflectCanonicalInspect(
		t,
		source,
		"Audit",
		"reflectvalue",
		"console.log(Audit());\n",
		`package main

import (
	"fmt"

	fixture "example.com/reflectvalue"
)

func main() {
	fmt.Println(fixture.Audit())
}
`,
		func(artifacts renderedArtifacts) {
			const adapter = "$goInterfaceAdapter$PointerTo_Named_reflectvalue$Field"
			if !strings.Contains(artifacts.printed, adapter) {
				t.Fatalf("address callback does not retain %q", adapter)
			}
			const descriptor = "$goReflectType$PointerTo_Named_reflectvalue$Field"
			if strings.Contains(artifacts.printed, descriptor) {
				t.Fatalf("address callback eagerly retains %q", descriptor)
			}
		},
	)
}

func TestReflectRawPointerDemandUsesExistingDescriptorQueue(t *testing.T) {
	const source = `package reflectvalue
import (
    "reflect"
    "unsafe"
)
type Record struct { Value uint32 }
func Fields() int {
    value := Record{Value: 7}
    return reflect.ValueOf(&value).Elem().NumField()
}
func Address() unsafe.Pointer {
    value := uint32(9)
    return reflect.ValueOf(&value).UnsafePointer()
}
`
	for _, roots := range [][]string{{"Fields"}, {"Fields", "Address"}, {"Address", "Fields"}} {
		t.Run(strings.Join(roots, "-"), func(t *testing.T) {
			emission := compileReflectFixture(t, t.TempDir(), source, roots)
			working := t.TempDir()
			artifacts := materializeArtifacts(t, emission, working)
			selected := len(roots) == 2
			if strings.Contains(artifacts.printed, "toRawPointer<") != selected {
				t.Fatal("raw-pointer codecs do not match the selected reflection operation")
			}
			waveThreeTypecheck(t, working, artifacts.paths)
		})
	}
}

func TestReflectHeaderLayoutDoesNotImplyPayloadTransport(t *testing.T) {
	const source = `package reflectvalue
import (
    "reflect"
    "unsafe"
)
type Recursive []Recursive
func Headers() (unsafe.Pointer, unsafe.Pointer) {
    var interfaces []interface{}
    var recursive Recursive
    return reflect.ValueOf(&interfaces).UnsafePointer(), reflect.ValueOf(&recursive).UnsafePointer()
}
`
	emission := compileReflectFixture(t, t.TempDir(), source, []string{"Headers"})
	working := t.TempDir()
	artifacts := materializeArtifacts(t, emission, working)
	if strings.Contains(artifacts.printed, "toRawPointer<") {
		t.Fatal("a known slice header incorrectly implies implemented payload projection")
	}
	waveThreeTypecheck(t, working, artifacts.paths)
}

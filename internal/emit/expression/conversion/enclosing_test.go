package conversion_test

import (
	"strings"
	"testing"

	"github.com/tsoniclang/gotots/internal/emit"
)

func TestEnclosingRecordLocations(test *testing.T) {
	loaded := loadMemoryStorageCase(test, `
type Header struct { Kind int }
type Mutable Header
type Base struct { Header }
func View(header *Header) *Mutable { return (*Mutable)(header) }
func FromView(header *Mutable) *Record { return (*Record)(unsafe.Pointer(header)) }
type Record struct { Base; Visit func() int; Entries map[int]int }
type Empty struct{}
type Peer struct { Empty; Base; Visit func() int; Entries map[int]int }
type Other struct { Value int; Record }
func (header *Header) Head() *Header { return header }
func Address(enclosingLocations *Record) *Header { return &enclosingLocations.Base.Header }
func Local(record Record) *Header { return record.Head() }
func Promoted(other *Other) *Header { return other.Head() }
func Recover(header *Header) *Record { return (*Record)(unsafe.Pointer(header)) }
func RecoverBase(header *Header) *Base { return (*Base)(unsafe.Pointer(header)) }
func RecoverMiddle(base *Base) *Record { return (*Record)(unsafe.Pointer(base)) }
func Once(read func() *Header) *Record { return (*Record)(unsafe.Pointer(read())) }
func recoverAs[T any](header *Header) *T { return (*T)(unsafe.Pointer(header)) }
func RecoverPeer(header *Header) *Peer { return recoverAs[Peer](header) }
func NewPeer() *Header { return (&Peer{}).Head() }
func Same(record *Record) bool {
	header := record.Head()
	Recover(header).Entries = nil
	return Recover(header) == record && recoverAs[Record](header) == record && Recover(nil) == nil
}
`)
	roots, err := emit.ExportedAPIRoots(loaded)
	if err != nil {
		test.Fatal(err)
	}
	emission, err := emit.Compile(loaded.Program(), roots)
	if err != nil {
		test.Fatal(err)
	}
	strictTypecheckEmission(test, emission)
	_, _, printed := printConversions(test, test.TempDir(), emission)
	if strings.Count(printed, "const enclosingLocations") != 3 ||
		strings.Contains(printed, "const enclosingLocations:") || strings.Contains(printed, "export const enclosingLocations") ||
		strings.Contains(printed, ".$parents") {
		test.Fatal("enclosing records must reserve distinct private names without shadowing the Go parameter")
	}
	for _, declaration := range strings.Split(printed, "const enclosingLocations")[1:] {
		suffix, _, found := strings.Cut(declaration, ": WeakMap<Header$Storage,")
		if !found {
			test.Fatal("enclosing table must use the zero-offset header storage")
		}
		owner := "enclosingLocations" + suffix
		for _, operation := range []string{"get", "set"} {
			if strings.Count(printed, owner+"."+operation+"(") != 1 {
				test.Fatalf("%s is missing the exact %s relationship", owner, operation)
			}
		}
	}
	for _, call := range []string{"Record.$prefix(", "Base.$prefix(", "Peer.$prefix(", "Record.$enclosing(", "Peer__from_conversion.$enclosing("} {
		if !strings.Contains(printed, call) {
			test.Fatalf("missing use of %s", call)
		}
	}
	for _, line := range strings.Split(printed, "\n") {
		if strings.Count(line, ".$enclosing(") > 1 {
			test.Fatal("one pointer cast traversed more than one parent table")
		}
	}
	for _, forbidden := range []string{"Other.$enclosing", "toRawPointer(", "reinterpretRawPointer<", " as unknown", " as any"} {
		if strings.Contains(printed, forbidden) {
			test.Fatalf("enclosing recovery used %s", forbidden)
		}
	}
}

func TestEnclosingRecordDoesNotDemandIntermediateInverse(test *testing.T) {
	loaded := loadMemoryStorageCase(test, `
type Tag struct{ Kind int }
type Layer struct{ Tag }
type Wrapper struct{ Layer }
type Container struct{ Wrapper; Payload func() bool }
func View(record *Container) *Tag { return &record.Tag }
func Recover(tag *Tag) *Container { return (*Container)(unsafe.Pointer(tag)) }
`)
	roots, err := emit.ExportedAPIRoots(loaded)
	if err != nil {
		test.Fatal(err)
	}
	emission, err := emit.Compile(loaded.Program(), roots)
	if err != nil {
		test.Fatal(err)
	}
	strictTypecheckEmission(test, emission)
	_, _, printed := printConversions(test, test.TempDir(), emission)
	if strings.Count(printed, "const enclosingLocations") != 1 ||
		strings.Count(printed, ".$enclosing(") != 1 ||
		!strings.Contains(printed, ".set($record.Wrapper.Layer.Tag, $parent)") ||
		!strings.Contains(printed, "Container.$enclosing(") {
		test.Fatal("the exact destination alone must own the inverse from Tag storage")
	}
}

func TestGenericInverseRegistersOnlyTheSelectedOwner(test *testing.T) {
	loaded := loadMemoryStorageCase(test, `
type Header struct{ Kind int }
type Base struct{ Header }
type Owner struct{ Base; Value int }
type Peer struct{ Base; Value int }
func Address(record *Owner) *Header {
	record.Kind = 1
	return &record.Header
}
func Plain(record *Peer) *Header { return &record.Header }
func recoverAs[T any](header *Header) *T { return (*T)(unsafe.Pointer(header)) }
func Recover(header *Header) *Owner { return recoverAs[Owner](header) }
`)
	roots, err := emit.ExportedAPIRoots(loaded)
	if err != nil {
		test.Fatal(err)
	}
	emission, err := emit.Compile(loaded.Program(), roots)
	if err != nil {
		test.Fatal(err)
	}
	_, _, printed := printConversions(test, test.TempDir(), emission)
	if !strings.Contains(printed, "Owner__from_conversion.$enclosing(") {
		test.Fatal("the generic cast did not select the enclosing owner")
	}
	if !strings.Contains(printed, "Owner.$prefix(") {
		test.Fatal("a later inverse cast did not register the promoted header address")
	}
	if !strings.Contains(printed, "record ?? GoPanic.nilPointer()") ||
		strings.Count(printed, "invalid memory address or nil pointer dereference") != 1 {
		test.Fatal("the field guard must not carry a copy of the failure message")
	}
	if strings.Contains(printed, "Peer.$prefix(") || strings.Count(printed, "const enclosingLocations") != 1 {
		test.Fatal("taking a field address should not demand an inverse")
	}
}

func TestStoredRecordAddressUsesItsExactLayout(test *testing.T) {
	loaded := loadMemoryStorageCase(test, `
type Header struct{ Value int }
type Alias = Header
type Outer struct{ Alias; Other Header; Mixed Mixed }
type Measured struct{ Value int; _ uint32 }
func (m Measured) Read() int { return m.Value }
type Mixed struct{ Child Measured }
func Head(x *Outer) *Header { return &x.Alias }
func Peer(x *Outer) *Header { return &x.Other }
func Parent(x *Header) *Outer { return (*Outer)(unsafe.Pointer(x)) }
func Child(x *Outer) *Mixed { return &x.Mixed }
`)
	roots, err := emit.ExportedAPIRoots(loaded)
	if err != nil {
		test.Fatal(err)
	}
	emission, err := emit.Compile(loaded.Program(), roots)
	if err != nil {
		test.Fatal(err)
	}
	strictTypecheckEmission(test, emission)
	_, _, printed := printConversions(test, test.TempDir(), emission)
	if strings.Contains(printed, "projectPointer<Header$Storage") ||
		strings.Count(printed, "addressOf<Header$Storage>") != 2 ||
		!strings.Contains(printed, "projectPointer<Mixed$Storage") {
		test.Fatalf("expected two direct Header addresses and one Mixed projection, got %d and %d",
			strings.Count(printed, "addressOf<Header$Storage>"), strings.Count(printed, "projectPointer<Mixed$Storage"))
	}
}

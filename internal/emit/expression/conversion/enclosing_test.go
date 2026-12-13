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
		suffix, _, found := strings.Cut(declaration, ": WeakMap<")
		if !found {
			test.Fatal("missing typed enclosing table")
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
	for _, forbidden := range []string{"Other.$enclosing", "toRawPointer(", "reinterpretRawPointer<", " as unknown", " as any"} {
		if strings.Contains(printed, forbidden) {
			test.Fatalf("enclosing recovery used %s", forbidden)
		}
	}
}

package unsafeintrinsic_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tsoniclang/gotots/internal/emit"
	"github.com/tsoniclang/gotots/internal/load"
)

func TestUnsafeStringFromSliceUsesOneBoundedRuntimeOperation(t *testing.T) {
	project := t.TempDir()
	writeProgramFile(
		t,
		filepath.Join(project, "go.mod"),
		"module example.com/unsafestring\n\ngo 1.28\n",
	)
	writeProgramFile(t, filepath.Join(project, "source.go"), `package unsafestring

import "unsafe"

func Build(bytes []byte, offset int, length int) string {
	return unsafe.String(&bytes[offset], length)
}

type Text string
type Bytes []byte

func FromString(value Text, length int) []byte {
	return unsafe.Slice((unsafe.StringData(string(value))), length)
}

func FromSlice(value Bytes, length int) string {
	return unsafe.String(unsafe.SliceData(value), length)
}

func RetainString(value string, length int) string {
	return unsafe.String(unsafe.StringData(value), length)
}

func RetainSlice(value []uint32, length int) []uint32 {
	return unsafe.Slice(unsafe.SliceData(value), length)
}
`)
	program, err := load.Load(context.Background(), load.Request{
		Directory: project,
		Pattern:   ".",
	})
	if err != nil {
		t.Fatal(err)
	}
	roots, err := emit.ExportedAPIRoots(program.Roots()[0])
	if err != nil {
		t.Fatal(err)
	}
	emission, err := emit.Compile(program, roots)
	if err != nil {
		t.Fatal(err)
	}
	artifacts := materializeArtifacts(t, emission, t.TempDir())
	for _, required := range []string{
		"GoString.fromRegion(",
		"goSliceElementRegion<uint8>(",
		"goSliceElementRegion<uint32>(",
		".dataRegion()",
		"let logicalResult",
		"value.$arrayLocation(0)",
		"return goRegionView<T>(location, index)",
		"index >= value.sourceLength()",
	} {
		if !strings.Contains(artifacts.printed, required) {
			t.Fatalf("unsafe string output lacks %q", required)
		}
	}
	for _, forbidden := range []string{
		"GoPointer",
		"GoUnsafePointer",
		"goPointerRegion",
		"goUnsafeString<",
		"offsetRawPointer(",
		"reinterpretRawPointer<",
		"toRawPointer<",
	} {
		if strings.Contains(artifacts.printed, forbidden) {
			t.Fatalf("unsafe string output retains %q:\n%s", forbidden, artifacts.printed)
		}
	}
}

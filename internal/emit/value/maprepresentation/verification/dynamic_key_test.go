package maprepresentation_test

import (
	"context"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/tsoniclang/gotots/internal/load"
)

func TestNilMapsValidateDynamicKeysBeforeReturningAMiss(t *testing.T) {
	project := t.TempDir()
	writeFile(t, filepath.Join(project, "go.mod"), "module example.com/dynamicmap\n\ngo 1.28\n")
	writeFile(t, filepath.Join(project, "source.go"), `package dynamicmap

func Lookup() int32 {
	var values map[any]int32
	return values[[]int32{1}]
}

func LookupPair() bool {
	var values map[any]int32
	_, present := values[[]byte{}]
	return present
}

func Delete() {
	var values map[any]int32
	delete(values, []int32{})
}

func Nested() int32 {
	var values map[Key]int32
	return values[Key{Part: []int32{2}}]
}

type Key struct { Part any }

func Valid() int32 {
	var values map[any]int32
	delete(values, nil)
	return values[int32(2)]
}
`)
	loaded, err := load.One(context.Background(), load.Request{Directory: project, Pattern: "."})
	if err != nil {
		t.Fatal(err)
	}
	output := t.TempDir()
	artifacts := materialize(t, compileExported(t, loaded), output)
	runner := filepath.Join(output, "runner.ts")
	writeFile(t, runner, `import "./program.js";
import { GoPanic, GoRuntimePanicValue } from "./runtime/panic.js";
import { Lookup, LookupPair, Delete, Nested, Valid } from "`+artifacts.module(t, "source.ts")+`";

for (const invoke of [Lookup, LookupPair, Delete, Nested, Valid]) {
    try {
        console.log(invoke());
    } catch (error) {
        if (!(error instanceof GoPanic && error.value instanceof GoRuntimePanicValue &&
            error.value.message.includes("unhashable"))) throw error;
        console.log("unhashable");
    }
}
`)
	writeFile(t, filepath.Join(output, "package.json"), "{\"type\":\"module\"}\n")
	strictTypecheckWithRunner(t, artifacts, output, runner)
	actual := run(t, output, "node", filepath.Join(output, "out", "runner.js"))
	native := filepath.Join(project, "cmd", "compare")
	writeFile(t, filepath.Join(native, "main.go"), `package main

import (
	"example.com/dynamicmap"
	"fmt"
	"strings"
)

func probe(action func()) {
	defer func() {
		if failure := recover(); failure != nil {
			if !strings.Contains(fmt.Sprint(failure), "unhashable") { panic(failure) }
			fmt.Println("unhashable")
		}
	}()
	action()
}

func main() {
	probe(func() { fmt.Println(dynamicmap.Lookup()) })
	probe(func() { fmt.Println(dynamicmap.LookupPair()) })
	probe(func() { dynamicmap.Delete(); fmt.Println("returned") })
	probe(func() { fmt.Println(dynamicmap.Nested()) })
	probe(func() { fmt.Println(dynamicmap.Valid()) })
}
`)
	expected := run(t, native, filepath.Join(runtime.GOROOT(), "bin", "go"), "run", ".")
	if actual != expected {
		t.Fatalf("nil map key operations: generated %q, Go %q", actual, expected)
	}
}

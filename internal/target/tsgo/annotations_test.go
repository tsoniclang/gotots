package tsgo

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestFunctionAnnotations(t *testing.T) {
	dir := t.TempDir()
	client, err := StartClientWithTool(selectedTool(t), dir)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	src := `const fake = "/** @go bogus#Other */";
 /** @go example.net/a#(*Box).Flip kernel zero:T
  */
 export function flipped(value:boolean) {return !value}
 `
	functions, err := client.FunctionDocumentation(filepath.Join(dir, "example.ts"), []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	expected := []DocumentationTag{{"go", "example.net/a#(*Box).Flip kernel zero:T"}}
	if len(functions) != 1 || functions[0].Name != "flipped" || !functions[0].Exported || !slices.Equal(functions[0].Tags, expected) {
		t.Fatalf("unexpected docs: %+v", functions)
	}
}

func TestImplementationImportsAreBoundPerEntry(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "override.ts")
	write := func(path, content string) {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	const source = `import { read as oldRead, Item as Box } from "../modules/example/a.js";
import * as more from "../modules/example/b.js";
import type { Marker, Dormant } from "../modules/example/c.js";
type Data = Marker;
interface Input { value: Data; }
interface Unused { value: Dormant; }
function helper(flag: boolean): boolean { return flag ? oldRead(flag) : other(true); }
function other(flag: boolean): boolean { return helper(flag); }
function dead(): boolean { return Box.unused(); }
export function fast(): boolean { return {other}.other(false); }
export function second(): () => boolean { return more.Unit["read"]; }
export function third(): () => boolean { return Box.read; }
export function typed(input: Input): Data { return input.value; }
export function local(Box: { unused(): boolean }): boolean { return Box.unused(); }
`
	write(file, source)
	config := filepath.Join(dir, "tsconfig.json")
	write(config, `{"compilerOptions":{"noResolve":true,"types":[],"noLib":true},"files":["override.ts"]}`)
	client, err := StartClientWithTool(selectedTool(t), dir)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	project, err := client.OpenProject(config)
	if err != nil {
		t.Fatal(err)
	}
	bound, err := project.BindImplementation(file, fmt.Sprintf("%x", sha256.Sum256([]byte(source))))
	if err != nil {
		t.Fatal(err)
	}
	selected, err := bound.SelectedSource(client)
	if err != nil {
		t.Fatal(err)
	}
	for _, required := range []string{"Marker", "interface Input", "type Data", "function helper(", "function other("} {
		if !strings.Contains(selected, required) {
			t.Fatalf("missing live declaration %q in %s", required, selected)
		}
	}
	for _, dead := range []string{"Dormant", "interface Unused", "function dead("} {
		if strings.Contains(selected, dead) {
			t.Fatalf("dead declaration %q in %s", dead, selected)
		}
	}
	for name, expected := range map[string][]ImplementationReference{
		"fast":   {{"../modules/example/a.js", "read", ""}},
		"second": {{"../modules/example/b.js", "Unit", "read"}},
		"third":  {{"../modules/example/a.js", "Item", "read"}},
		"typed":  {{"../modules/example/c.js", "Marker", ""}},
		"local":  nil,
	} {
		if !slices.Equal(bound.References(name), expected) {
			t.Fatalf("%s imports = %+v, expected %+v", name, bound.References(name), expected)
		}
	}
}

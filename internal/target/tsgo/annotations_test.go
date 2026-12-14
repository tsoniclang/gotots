package tsgo

import (
	"path/filepath"
	"slices"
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
 /** @go example.net/a#(*Box).Flip kernel
  * @goUses example.net/a#negate
  */
 export function flipped(value:boolean) {return !value}
 `
	functions, err := client.FunctionDocumentation(filepath.Join(dir, "example.ts"), []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	expected := []DocumentationTag{{"go", "example.net/a#(*Box).Flip kernel"}, {"goUses", "example.net/a#negate"}}
	if len(functions) != 1 || functions[0].Name != "flipped" || !functions[0].Exported || !slices.Equal(functions[0].Tags, expected) {
		t.Fatalf("unexpected docs: %+v", functions)
	}
}

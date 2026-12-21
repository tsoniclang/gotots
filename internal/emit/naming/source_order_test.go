package naming

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"testing"
)

func TestPackageNamesFollowPhysicalSourceOrder(t *testing.T) {
	const alpha = `package source
//line z.go:300
type A_B struct{}
var μ int
func (A_B) C() { outer: for { break outer } }
`
	const beta = `package source
//line a.go:1
type A struct{}
var __u3bc_ int
func (A) B_C() { outer: for { break outer } }
func repeated() { outer: for { break outer } }
func reserved() { outer__label_1: for { break outer__label_1 } }
`
	want := map[string]string{
		"alpha.go:μ":             "__u3bc_",
		"alpha.go:C":             "A_B_C",
		"alpha.go:outer":         "outer",
		"beta.go:__u3bc_":        "__u3bc___shadow_1",
		"beta.go:B_C":            "A_B_C__method_1",
		"beta.go:outer":          "outer__label_2",
		"beta.go:repeated:outer": "outer__label_3",
		"beta.go:outer__label_1": "outer__label_1",
	}
	for _, reverse := range []bool{false, true} {
		files := token.NewFileSet()
		parse := func(name, source string) *ast.File {
			file, err := parser.ParseFile(files, name, source, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			return file
		}
		var first, second *ast.File
		if reverse {
			second, first = parse("beta.go", beta), parse("alpha.go", alpha)
		} else {
			first, second = parse("alpha.go", alpha), parse("beta.go", beta)
		}
		info := &types.Info{Defs: make(map[*ast.Ident]types.Object)}
		sources := []*ast.File{first, second}
		pkg, err := new(types.Config).Check("example.org/source", files, sources, info)
		if err != nil {
			t.Fatal(err)
		}
		owner := NewOwner(files, pkg.Scope(), info, NewRegistry())
		got := make(map[string]string)
		for _, source := range sources {
			path := files.File(source.Pos()).Name()
			ast.Inspect(source, func(node ast.Node) bool {
				ident, ok := node.(*ast.Ident)
				if !ok || info.Defs[ident] == nil {
					return true
				}
				object := info.Defs[ident]
				key := path + ":" + object.Name()
				if _, exists := got[key]; exists {
					key = path + ":repeated:" + object.Name()
				}
				if _, required := want[key]; required {
					got[key] = owner.targetNameByObject[object]
				}
				return true
			})
		}
		if !maps.Equal(got, want) {
			t.Errorf("reverse=%t: have %v, want %v", reverse, got, want)
		}
	}
}

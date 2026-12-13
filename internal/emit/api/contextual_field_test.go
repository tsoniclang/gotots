package api

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestContextualStructFieldPreservesGenericDeclarationAndSelectedTypes(
	t *testing.T,
) {
	info, literals := contextualFieldFixture(t)
	path, ok := DirectTypeInfo(info).StructFieldPathOf(
		literals[0],
		literals[0].Elts[0].(*ast.KeyValueExpr).Key.(*ast.Ident),
	)
	if !ok || len(path) != 1 {
		key := literals[0].Elts[0].(*ast.KeyValueExpr).Key.(*ast.Ident)
		t.Fatalf(
			"generic keyed field was not resolved: literal=%v key=%v",
			info.TypeOf(literals[0]),
			info.Uses[key],
		)
	}
	field := path[0]
	if _, ok := field.Declaration().Type().(*types.TypeParam); !ok {
		t.Fatalf("declaration field type = %T", field.Declaration().Type())
	}
	if !types.Identical(field.Selected().Type(), types.Typ[types.Int]) {
		t.Fatalf("selected field type = %v", field.Selected().Type())
	}
}

func TestContextualStructFieldResolvesElidedPointerLiteral(t *testing.T) {
	info, literals := contextualFieldFixture(t)
	path, ok := DirectTypeInfo(info).StructFieldPathOf(
		literals[1],
		literals[1].Elts[0].(*ast.KeyValueExpr).Key.(*ast.Ident),
	)
	if !ok || len(path) != 1 || path[0].Index() != 0 || path[0].Declaration().Name() != "Value" {
		key := literals[1].Elts[0].(*ast.KeyValueExpr).Key.(*ast.Ident)
		t.Fatalf(
			"elided pointer field = %#v, %t: literal=%v key=%v",
			path,
			ok,
			info.TypeOf(literals[1]),
			info.Uses[key],
		)
	}
}

func TestContextualStructPromotedKeyBelongsToExactSelectedLeaf(t *testing.T) {
	info, literals := contextualFieldFixture(t)
	literal := literals[2]
	key := literal.Elts[0].(*ast.KeyValueExpr).Key.(*ast.Ident)
	view := DirectTypeInfo(info)
	path, ok := view.StructFieldPathOf(literal, key)
	if !ok || len(path) != 3 || path[0].Index() != 1 || path[1].Index() != 0 ||
		path[2].Index() != 0 || path[2].Selected() != info.Uses[key] ||
		path[2].Selected().Origin() != path[2].Declaration() {
		t.Fatal("missing or stale promoted field identity")
	}
	info.Uses[key] = types.NewField(key.Pos(), path[2].Selected().Pkg(), key.Name, types.Typ[types.Int], false)
	if _, ok := view.StructFieldPathOf(literal, key); ok {
		t.Fatal("accepted a same-name, same-type foreign field")
	}
}

func contextualFieldFixture(t *testing.T) (*types.Info, []*ast.CompositeLit) {
	t.Helper()
	fileSet := token.NewFileSet()
	file, err := parser.ParseFile(fileSet, "fixture.go", `package fixture
type Box[T any] struct { Value T }
var Generic = Box[int]{Value: 1}
var Elided = []*Box[int]{{Value: 2}}
type Middle struct { Box[int] }
type Outer struct { Other int; Middle }
var Promoted = Outer{Value: 3}
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: make(map[ast.Expr]types.TypeAndValue),
		Defs:  make(map[*ast.Ident]types.Object),
		Uses:  make(map[*ast.Ident]types.Object),
	}
	config := types.Config{Importer: importer.Default()}
	if _, err := config.Check("example.com/fixture", fileSet, []*ast.File{file}, info); err != nil {
		t.Fatal(err)
	}
	var literals []*ast.CompositeLit
	ast.Inspect(file, func(node ast.Node) bool {
		literal, ok := node.(*ast.CompositeLit)
		if ok && len(literal.Elts) != 0 {
			if _, keyed := literal.Elts[0].(*ast.KeyValueExpr); keyed {
				literals = append(literals, literal)
			}
		}
		return true
	})
	if len(literals) != 3 {
		t.Fatalf("keyed literals = %d", len(literals))
	}
	return info, literals
}

package conversion

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/tsoniclang/gotots/internal/emit/api"
	pointerconversion "github.com/tsoniclang/gotots/internal/emit/expression/conversion/pointer"
	rawpointerconversion "github.com/tsoniclang/gotots/internal/emit/expression/conversion/rawpointer"
	genericoperation "github.com/tsoniclang/gotots/internal/emit/generic/operation"
	"github.com/tsoniclang/gotots/internal/emit/value/namedstructstorage"
)

func immediatePointerView(context api.Context, children api.ChildEmitter, source *ast.CallExpr, target types.Type, raw ast.Expr) (api.ExpressionEmission, bool, error) {
	if _, ok := types.Unalias(target).(*types.Pointer); !ok {
		return api.ExpressionEmission{}, false, nil
	}
	conversion, ok := ast.Unparen(raw).(*ast.CallExpr)
	if !ok || conversion.Ellipsis != token.NoPos || len(conversion.Args) != 1 ||
		!types.Identical(context.TypesInfo().TypeOf(conversion), types.Typ[types.UnsafePointer]) {
		return api.ExpressionEmission{}, false, nil
	}
	callee, ok := context.TypesInfo().TypeAndValue(conversion.Fun)
	if !ok || !callee.IsType() {
		return api.ExpressionEmission{}, false, nil
	}
	input := conversion.Args[0]
	from := context.TypesInfo().TypeOf(input)
	if _, ok := types.Unalias(from).(*types.Pointer); !ok {
		return api.ExpressionEmission{}, false, nil
	}
	open := api.ContainsGenericTypeParameter(from) || api.ContainsGenericTypeParameter(target)
	if !open && len(namedstructstorage.EnclosingPath(context, from, target)) == 0 {
		return api.ExpressionEmission{}, false, nil
	}
	value, err := children.Expression(context.WithRole(api.RoleConversionOperand).WithExpectedType(from), input)
	if err != nil {
		return api.ExpressionEmission{}, true, err
	}
	if open {
		result, err := genericoperation.Call(context, source, api.GenericOperationPointerView,
			[]types.Type{from}, []types.Type{target}, []api.ExpressionEmission{value})
		return result, true, err
	}
	result, err := PointerView(context, children, source, from, target, value)
	return result, true, err
}

func PointerView(context api.Context, children api.ChildEmitter, source ast.Node, from, target types.Type, value api.ExpressionEmission) (api.ExpressionEmission, error) {
	path := namedstructstorage.EnclosingPath(context, from, target)
	if len(path) == 0 {
		raw, _, err := rawpointerconversion.Convert(context, children, source, from, types.Typ[types.UnsafePointer], value)
		if err != nil {
			return api.ExpressionEmission{}, err
		}
		result, _, err := rawpointerconversion.Convert(context, children, source, types.Typ[types.UnsafePointer], target, raw)
		return result, err
	}
	_, head, _ := namedstructstorage.Prefix(context, path[len(path)-1])
	headPointer := types.NewPointer(head.Type())
	if !types.Identical(from, headPointer) {
		var err error
		value, _, err = pointerconversion.Convert(context, children, source, from, headPointer, value)
		if err != nil {
			return api.ExpressionEmission{}, err
		}
	}
	for index := len(path) - 1; index >= 0; index-- {
		owner := path[index]
		provider, err := context.Names().ProviderOwnedDeclaration(owner.Obj())
		if err != nil {
			return api.ExpressionEmission{}, err
		}
		if provider {
			return api.ExpressionEmission{}, api.Unsupported(context, api.CategoryExpression, source)
		}
		value, err = namedstructstorage.LocationProjection(context, owner, value, false)
		if err != nil {
			return api.ExpressionEmission{}, err
		}
	}
	return value, nil
}

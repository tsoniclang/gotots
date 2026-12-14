package conversion

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/tsoniclang/gotots/internal/contracts/tsoniccore"
	"github.com/tsoniclang/gotots/internal/emit/api"
	pointerconversion "github.com/tsoniclang/gotots/internal/emit/expression/conversion/pointer"
	rawpointerconversion "github.com/tsoniclang/gotots/internal/emit/expression/conversion/rawpointer"
	genericoperation "github.com/tsoniclang/gotots/internal/emit/generic/operation"
	pointermarker "github.com/tsoniclang/gotots/internal/emit/marker/pointer"
	"github.com/tsoniclang/gotots/internal/emit/value/namedstructstorage"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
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
	for _, owner := range path {
		provider, err := context.Names().ProviderOwnedDeclaration(owner.Obj())
		if err != nil {
			return api.ExpressionEmission{}, err
		}
		if provider {
			return api.ExpressionEmission{}, api.Unsupported(context, api.CategoryExpression, source)
		}
	}
	return enclosingPointer(context, children, source, path[0], head.Type(), value)
}

func enclosingPointer(
	context api.Context,
	children api.ChildEmitter,
	source ast.Node,
	owner *types.Named,
	child types.Type,
	value api.ExpressionEmission,
) (api.ExpressionEmission, error) {
	childType, err := children.RepresentedType(context.WithRole(api.RoleConversionOperand), source, child)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	factory := context.Factory()
	before := value.Before()
	pointer := value.Value()
	if _, simple := pointer.(tsgo.Identifier); !simple {
		name, err := context.Names().Temporary(api.TemporaryConversionOperand)
		if err != nil {
			return api.ExpressionEmission{}, err
		}
		pointer = factory.Identifier(name)
		before = append(before, factory.VariableStatement(nil, factory.VariableDeclarationList(
			[]tsgo.VariableDeclaration{factory.VariableDeclaration(factory.Identifier(name), nil, nil, value.Value())},
			tsgo.NodeFlagsConst,
		)))
	}
	loaded, err := pointermarker.Operation(context, tsoniccore.SymbolLoadPointer, []api.TypeEmission{childType},
		[]api.ExpressionEmission{api.DirectExpression(pointer)})
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	stored, err := context.Values().ToStorage(context, source, child, loaded)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	if len(stored.Before()) != 0 {
		return api.ExpressionEmission{}, &api.InvariantError{Role: context.Role(), Reason: "embedded record storage requires statements before its nil guard"}
	}
	_, key, err := namedstructstorage.StorageAnchor(context, child, stored.Value())
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	parent, err := namedstructstorage.LocationProjection(context, owner, api.DirectExpression(key), false)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	absent := factory.Identifier("undefined")
	condition := factory.BinaryExpression(nil, pointer, nil,
		factory.BinaryOperatorToken(tsgo.BinaryOperatorEqualsEqualsEqualsToken), absent)
	return api.NewExpressionEmission(before, factory.ParenthesizedExpression(
		factory.ConditionalExpression(condition, factory.QuestionToken(), absent, factory.ColonToken(), parent.Value()),
	), api.CombineRequests(value.Requests(), stored.Requests(), parent.Requests()))
}

package complex

import (
	"go/ast"
	"go/types"

	"github.com/tsoniclang/gotots/internal/emit/api"
	constantvalue "github.com/tsoniclang/gotots/internal/emit/constant"
	builtinargument "github.com/tsoniclang/gotots/internal/emit/expression/builtin/argument"
	runtimecomplex "github.com/tsoniclang/gotots/internal/emit/runtime/complex"
	definedtype "github.com/tsoniclang/gotots/internal/emit/type/defined"
	complexvalue "github.com/tsoniclang/gotots/internal/emit/value/complex"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

func Emit(
	context api.Context,
	children api.ChildEmitter,
	source *ast.CallExpr,
	builtin *types.Builtin,
	discarded bool,
) (api.ExpressionEmission, bool, error) {
	switch types.Object(builtin) {
	case types.Universe.Lookup("complex"):
		target, err := emitConstruct(context, children, source, discarded)
		return target, true, err
	case types.Universe.Lookup("real"):
		target, err := emitComponent(
			context,
			children,
			source,
			discarded,
			runtimecomplex.RealMember,
		)
		return target, true, err
	case types.Universe.Lookup("imag"):
		target, err := emitComponent(
			context,
			children,
			source,
			discarded,
			runtimecomplex.ImagMember,
		)
		return target, true, err
	default:
		return api.ExpressionEmission{}, false, nil
	}
}

func emitConstruct(
	context api.Context,
	children api.ChildEmitter,
	source *ast.CallExpr,
	discarded bool,
) (api.ExpressionEmission, error) {
	resultType := context.TypesInfo().TypeOf(source)
	expectedType := context.ExpectedType()
	constantFacts, factsOK := context.TypesInfo().TypeAndValue(source)
	if discarded ||
		len(source.Args) != 2 ||
		expectedType == nil ||
		resultType == nil ||
		!types.AssignableTo(resultType, expectedType) {
		return api.ExpressionEmission{},
			api.Unsupported(context, api.CategoryExpression, source)
	}
	if factsOK && constantFacts.Value != nil {
		return constantvalue.EmitValue(
			context,
			source,
			expectedType,
			constantFacts.Value,
		)
	}
	carrier, ok := complexvalue.Describe(resultType)
	if discarded ||
		!ok ||
		!types.AssignableTo(resultType, expectedType) {
		return api.ExpressionEmission{},
			api.Unsupported(context, api.CategoryExpression, source)
	}
	componentType := carrier.ComponentType()
	first, err := children.Expression(
		context.WithRole(api.RoleCallArgument).WithExpectedType(componentType),
		source.Args[0],
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	second, err := children.Expression(
		context.WithRole(api.RoleCallArgument).WithExpectedType(componentType),
		source.Args[1],
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	if len(second.Before()) != 0 {
		first, err = builtinargument.Capture(context, first)
		if err != nil {
			return api.ExpressionEmission{}, err
		}
	}
	before := append(first.Before(), second.Before()...)
	target, err := complexvalue.Construct(
		context,
		carrier,
		first.Value(),
		second.Value(),
		api.CombineRequests(first.Requests(), second.Requests())...,
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	return api.NewExpressionEmission(
		before,
		target.Value(),
		target.Requests(),
	)
}

func emitComponent(
	context api.Context,
	children api.ChildEmitter,
	source *ast.CallExpr,
	discarded bool,
	member string,
) (api.ExpressionEmission, error) {
	if discarded || len(source.Args) != 1 {
		return api.ExpressionEmission{},
			api.Unsupported(context, api.CategoryExpression, source)
	}
	resultType := context.TypesInfo().TypeOf(source)
	expectedType := context.ExpectedType()
	constantFacts, factsOK := context.TypesInfo().TypeAndValue(source)
	if resultType == nil ||
		expectedType == nil ||
		!types.AssignableTo(resultType, expectedType) {
		return api.ExpressionEmission{},
			api.Unsupported(context, api.CategoryExpression, source)
	}
	if factsOK && constantFacts.Value != nil {
		return constantvalue.EmitValue(
			context,
			source,
			expectedType,
			constantFacts.Value,
		)
	}
	argumentType := context.TypesInfo().TypeOf(source.Args[0])
	carrierType := argumentType
	defined, definedArgument := definedtype.ResolveBasic(argumentType)
	if definedArgument {
		carrierType = defined.Underlying()
	}
	carrier, ok := complexvalue.Describe(carrierType)
	if !ok ||
		!types.Identical(resultType, carrier.ComponentType()) ||
		!types.AssignableTo(resultType, expectedType) {
		return api.ExpressionEmission{},
			api.Unsupported(context, api.CategoryExpression, source)
	}
	argument, err := children.Expression(
		context.WithRole(api.RoleCallArgument).WithExpectedType(argumentType),
		source.Args[0],
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	if definedArgument {
		argument, err = defined.Project(context, argument)
		if err != nil {
			return api.ExpressionEmission{}, err
		}
	}
	return api.NewExpressionEmission(
		argument.Before(),
		context.Factory().PropertyAccessExpression(
			argument.Value(),
			nil,
			context.Factory().Identifier(member),
			tsgo.NodeFlagsNone,
		),
		argument.Requests(),
	)
}

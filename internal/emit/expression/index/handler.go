package index

import (
	"go/ast"
	"go/types"

	"github.com/tsoniclang/gotots/internal/emit/api"
	mapindexexpression "github.com/tsoniclang/gotots/internal/emit/expression/mapindex"
	expressionoperands "github.com/tsoniclang/gotots/internal/emit/expression/operands"
	selectorexpression "github.com/tsoniclang/gotots/internal/emit/expression/selector"
	genericinstance "github.com/tsoniclang/gotots/internal/emit/generic/instance"
	genericoperation "github.com/tsoniclang/gotots/internal/emit/generic/operation"
	basictype "github.com/tsoniclang/gotots/internal/emit/type/basic"
	definedtype "github.com/tsoniclang/gotots/internal/emit/type/defined"
	arrayvalue "github.com/tsoniclang/gotots/internal/emit/value/array"
	integeroperand "github.com/tsoniclang/gotots/internal/emit/value/integer/operand"
	"github.com/tsoniclang/gotots/internal/emit/value/maprepresentation"
)

func Emit(
	context api.Context,
	children api.ChildEmitter,
	expression ast.Expr,
) (api.ExpressionEmission, error) {
	if selector, selected := genericinstance.MethodSelector(context.TypesInfo(), expression); selected != nil {
		return selectorexpression.Emit(context, children, selector, expression)
	}
	source, ok := expression.(*ast.IndexExpr)
	if !ok {
		return api.ExpressionEmission{}, api.Unsupported(context, api.CategoryExpression, expression)
	}
	operandType := context.TypesInfo().TypeOf(source.X)
	if _, ok := maprepresentation.Source(context, operandType); ok {
		return mapindexexpression.Emit(context, children, source)
	}
	if api.ContainsGenericTypeParameter(operandType) {
		return emitGeneric(context, children, source, operandType)
	}
	if array, ok := arrayvalue.Resolve(context, operandType); ok {
		return array.EmitIndex(context, children, source)
	}
	if pointer, ok := operandType.Underlying().(*types.Pointer); ok {
		if array, arrayOK := arrayvalue.Resolve(context, pointer.Elem()); arrayOK {
			return emitSequenceIndex(context, children, source, array.ElementType())
		}
	}
	if sequence, ok := operandType.Underlying().(*types.Slice); ok {
		return emitSequenceIndex(context, children, source, sequence.Elem())
	}
	indexType := context.TypesInfo().TypeOf(source.Index)
	resultType := context.TypesInfo().TypeOf(source)
	stringType := operandType
	definedString, definedStringOK := definedtype.ResolveBasic(operandType)
	if definedStringOK {
		underlying, basicOK := definedString.Basic()
		if !basicOK || !basictype.SupportsString(underlying) {
			definedStringOK = false
		} else {
			stringType = underlying
		}
	}
	if !basictype.SupportsString(stringType) ||
		!integeroperand.Supports(context.TypesSizes(), indexType) ||
		!isByte(resultType) {
		return api.ExpressionEmission{},
			api.Unsupported(context, api.CategoryExpression, source)
	}
	if expected := context.ExpectedType(); expected != nil &&
		!types.AssignableTo(resultType, expected) {
		return api.ExpressionEmission{},
			api.Unsupported(context, api.CategoryExpression, source)
	}
	operandExpectedType := operandType
	if basic, ok := types.Unalias(operandType).(*types.Basic); ok &&
		basic.Info()&types.IsUntyped != 0 {
		operandExpectedType = types.Default(operandType)
	}
	operand, err := children.Expression(
		context.
			WithRole(api.RoleIndexOperand).
			WithExpectedType(operandExpectedType),
		source.X,
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	if definedStringOK {
		operand, err = definedString.Project(context, operand)
		if err != nil {
			return api.ExpressionEmission{}, err
		}
	}
	index, err := integeroperand.Emit(
		context.WithRole(api.RoleIndexValue),
		children,
		source.Index,
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	target, handled, err := Apply(
		context,
		children,
		source,
		stringType,
		indexType,
		resultType,
		operand,
		index,
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	if !handled {
		return api.ExpressionEmission{},
			api.Unsupported(context, api.CategoryExpression, source)
	}
	return target, nil
}

func isByte(sourceType types.Type) bool {
	basic, ok := types.Unalias(sourceType).(*types.Basic)
	return ok && basic.Kind() == types.Uint8
}

func emitSequenceIndex(
	context api.Context,
	children api.ChildEmitter,
	source *ast.IndexExpr,
	elementType types.Type,
) (api.ExpressionEmission, error) {
	sourceType := context.TypesInfo().TypeOf(source.X)
	if context.TypesInfo().TypeOf(source) == nil ||
		!types.Identical(context.TypesInfo().TypeOf(source), elementType) ||
		context.ExpectedType() == nil ||
		!types.AssignableTo(elementType, context.ExpectedType()) {
		return api.ExpressionEmission{},
			api.Unsupported(context, api.CategoryExpression, source)
	}
	indexType := context.TypesInfo().TypeOf(source.Index)
	if !integeroperand.Supports(context.TypesSizes(), indexType) {
		return api.ExpressionEmission{},
			api.Unsupported(
				context.WithRole(api.RoleSliceIndex),
				api.CategoryExpression,
				source.Index,
			)
	}
	receiver, err := children.Expression(
		context.
			WithRole(api.RoleSliceReceiver).
			WithExpectedType(sourceType),
		source.X,
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	index, err := integeroperand.Emit(
		context.WithRole(api.RoleSliceIndex),
		children,
		source.Index,
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	target, handled, err := Apply(
		context,
		children,
		source,
		sourceType,
		indexType,
		elementType,
		receiver,
		index,
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	if !handled {
		return api.ExpressionEmission{},
			api.Unsupported(context, api.CategoryExpression, source)
	}
	return target, nil
}

func emitGeneric(
	context api.Context,
	children api.ChildEmitter,
	source *ast.IndexExpr,
	operandType types.Type,
) (api.ExpressionEmission, error) {
	indexType := context.TypesInfo().TypeOf(source.Index)
	resultType := context.TypesInfo().TypeOf(source)
	if indexType == nil ||
		resultType == nil ||
		context.ExpectedType() == nil ||
		!types.AssignableTo(resultType, context.ExpectedType()) {
		return api.ExpressionEmission{},
			api.Unsupported(context, api.CategoryExpression, source)
	}
	operand, err := children.Expression(
		context.
			WithRole(api.RoleIndexOperand).
			WithExpectedType(operandType),
		source.X,
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	index, err := children.Expression(
		context.
			WithRole(api.RoleIndexValue).
			WithExpectedType(indexType),
		source.Index,
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	ordered, err := expressionoperands.Preserve(
		context,
		api.TemporarySliceOperand,
		expressionoperands.Present(operand),
		expressionoperands.Present(index),
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	values := ordered.Values()
	target, err := genericoperation.Call(
		context,
		source,
		api.GenericOperationIndex,
		[]types.Type{operandType, indexType},
		[]types.Type{resultType},
		[]api.ExpressionEmission{
			api.DirectExpression(values[0]),
			api.DirectExpression(values[1]),
		},
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	return api.NewExpressionEmission(
		ordered.Before(),
		target.Value(),
		api.CombineRequests(target.Requests(), ordered.Requests()),
	)
}

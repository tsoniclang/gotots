package stringvalue

import (
	"github.com/tsoniclang/gotots/internal/emit/api"
	expressionoperands "github.com/tsoniclang/gotots/internal/emit/expression/operands"
	runtimestring "github.com/tsoniclang/gotots/internal/emit/runtime/stringvalue"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

func Empty(context api.Context) (api.ExpressionEmission, error) {
	reference, err := context.Names().Runtime(api.RuntimeStringValue, api.ImportPhaseValue)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	factory := context.Factory()
	return api.DirectExpression(factory.PropertyAccessExpression(
		reference.Expression(factory), nil, factory.Identifier(runtimestring.EmptyMember), tsgo.NodeFlagsNone,
	), reference.Requests()...), nil
}

func FromText(context api.Context, value api.ExpressionEmission) (api.ExpressionEmission, error) {
	return Construct(context, runtimestring.FromTextMember, value)
}

func Construct(context api.Context, member string, arguments ...api.ExpressionEmission) (api.ExpressionEmission, error) {
	reference, err := context.Names().Runtime(api.RuntimeStringValue, api.ImportPhaseValue)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	var before []tsgo.Statement
	var values []tsgo.Expression
	requests := reference.Requests()
	for _, argument := range arguments {
		before = append(before, argument.Before()...)
		values = append(values, argument.Value())
		requests = api.CombineRequests(requests, argument.Requests())
	}
	factory := context.Factory()
	return api.NewExpressionEmission(before, factory.CallExpression(factory.PropertyAccessExpression(reference.Expression(factory), nil,
		factory.Identifier(member), tsgo.NodeFlagsNone), nil, nil, values, tsgo.NodeFlagsNone), requests)
}

func Index(context api.Context, operands expressionoperands.Sequence) (api.ExpressionEmission, error) {
	return orderedMember(context, runtimestring.ReadMember, operands)
}

func Slice(context api.Context, operands expressionoperands.Sequence) (api.ExpressionEmission, error) {
	return orderedMember(context, runtimestring.SliceMember, operands)
}

func orderedMember(context api.Context, name string, operands expressionoperands.Sequence) (api.ExpressionEmission, error) {
	values := operands.Values()
	receiver, err := api.NewExpressionEmission(operands.Before(), values[0], operands.Requests())
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	return Member(context, name, receiver, values[1:]...)
}

func Text(context api.Context, value api.ExpressionEmission) (api.ExpressionEmission, error) {
	return Member(context, runtimestring.TextMember, value)
}

func Member(context api.Context, name string, value api.ExpressionEmission, arguments ...tsgo.Expression) (api.ExpressionEmission, error) {
	factory := context.Factory()
	return api.NewExpressionEmission(value.Before(), factory.CallExpression(factory.PropertyAccessExpression(value.Value(), nil,
		factory.Identifier(name), tsgo.NodeFlagsNone), nil, nil, arguments, tsgo.NodeFlagsNone), value.Requests())
}

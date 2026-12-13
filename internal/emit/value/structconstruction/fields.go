package structconstruction

import (
	"github.com/tsoniclang/gotots/internal/emit/api"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

func Arguments(
	context api.Context,
	values []api.ExpressionEmission,
) ([]tsgo.Statement, []tsgo.Expression, error) {
	lastPrerequisite := -1
	for index := len(values) - 1; index >= 0; index-- {
		if len(values[index].Before()) != 0 {
			lastPrerequisite = index
			break
		}
	}
	var before []tsgo.Statement
	arguments := make([]tsgo.Expression, len(values))
	for index, value := range values {
		if index < lastPrerequisite {
			var err error
			before, arguments[index], err = CaptureField(context, before, value)
			if err != nil {
				return nil, nil, err
			}
			continue
		}
		before = append(before, value.Before()...)
		arguments[index] = value.Value()
	}
	return before, arguments, nil
}

func CaptureField(
	context api.Context,
	before []tsgo.Statement,
	emission api.ExpressionEmission,
) ([]tsgo.Statement, tsgo.Expression, error) {
	name, err := context.Names().Temporary(api.TemporaryCompositeField)
	if err != nil {
		return nil, nil, err
	}
	factory := context.Factory()
	captured := factory.Identifier(name)
	before = append(before, emission.Before()...)
	before = append(before, factory.VariableStatement(
		nil,
		factory.VariableDeclarationList(
			[]tsgo.VariableDeclaration{
				factory.VariableDeclaration(captured, nil, nil, emission.Value()),
			},
			tsgo.NodeFlagsConst,
		),
	))
	return before, captured, nil
}

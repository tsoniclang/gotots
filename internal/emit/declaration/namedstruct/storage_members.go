package namedstruct

import (
	"github.com/tsoniclang/gotots/internal/emit/api"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

func storageConversions(
	context api.Context,
	kind recordLayout,
	className string,
	storageType tsgo.TypeNode,
	typeParameters []tsgo.TypeParameterDeclaration,
	typeArguments []tsgo.TypeNode,
) []tsgo.ClassElement {
	factory := context.Factory()
	source := factory.Identifier("$source")
	logicalType := factory.TypeReferenceNode(factory.Identifier(className), typeArguments)
	var stored, logical tsgo.Expression = source, source
	if kind == projectedStorage {
		stored = factory.PropertyAccessExpression(source, nil, factory.Identifier("$storage"), tsgo.NodeFlagsNone)
		logical = factory.NewExpression(factory.Identifier(className), typeArguments, []tsgo.Expression{source})
	}
	method := func(name string, input, output tsgo.TypeNode, result tsgo.Expression) tsgo.MethodDeclaration {
		return factory.MethodDeclaration(
			[]tsgo.ModifierLike{factory.PublicKeyword(), factory.StaticKeyword()},
			nil, factory.Identifier(name), nil, typeParameters,
			[]tsgo.ParameterDeclaration{parameter(context, source.Text(), input)}, output,
			factory.Block([]tsgo.Statement{factory.ReturnStatement(result)}, true),
		)
	}
	return []tsgo.ClassElement{
		method(api.StructStorageOfMember, logicalType, storageType, stored),
		method(api.StructFromStorageMember, storageType, logicalType, logical),
	}
}

func storageFieldMembers(
	context api.Context,
	selected layoutField,
) (tsgo.GetAccessorDeclaration, tsgo.SetAccessorDeclaration, []api.RootRequest, error) {
	storageValue := context.Factory().PropertyAccessExpression(
		context.Factory().PropertyAccessExpression(
			context.Factory().ThisExpression(),
			nil,
			context.Factory().Identifier("$storage"),
			tsgo.NodeFlagsNone,
		),
		nil,
		context.Factory().Identifier(selected.field.name),
		tsgo.NodeFlagsNone,
	)
	restored, err := context.Values().FromStorage(
		context.WithRole(api.RoleStructField),
		selected.field.source,
		selected.field.object.Type(),
		api.DirectExpression(storageValue),
	)
	if err != nil {
		return nil, nil, nil, err
	}
	value := context.Factory().Identifier("$value")
	stored, err := context.Values().ToStorage(
		context.WithRole(api.RoleStructAssignField),
		selected.field.source,
		selected.field.object.Type(),
		api.DirectExpression(value),
	)
	if err != nil {
		return nil, nil, nil, err
	}
	getterBody := append([]tsgo.Statement(nil), restored.Before()...)
	getterBody = append(
		getterBody,
		context.Factory().ReturnStatement(restored.Value()),
	)
	setterBody := append([]tsgo.Statement(nil), stored.Before()...)
	setterBody = append(setterBody, context.Factory().ExpressionStatement(
		context.Factory().BinaryExpression(
			nil,
			storageValue,
			nil,
			context.Factory().BinaryOperatorToken(
				tsgo.BinaryOperatorEqualsToken,
			),
			stored.Value(),
		),
	))
	getter := context.Factory().GetAccessorDeclaration(
		[]tsgo.ModifierLike{context.Factory().PublicKeyword()},
		context.Factory().Identifier(selected.field.name),
		nil,
		nil,
		selected.logicalType,
		context.Factory().Block(getterBody, true),
	)
	setter := context.Factory().SetAccessorDeclaration(
		[]tsgo.ModifierLike{context.Factory().PublicKeyword()},
		context.Factory().Identifier(selected.field.name),
		nil,
		[]tsgo.ParameterDeclaration{context.Factory().ParameterDeclaration(
			nil,
			nil,
			value,
			nil,
			selected.logicalType,
			nil,
		)},
		nil,
		context.Factory().Block(setterBody, true),
	)
	return getter, setter, api.CombineRequests(
		restored.Requests(),
		stored.Requests(),
	), nil
}

package interfaceadapter

import (
	"go/types"

	"github.com/tsoniclang/gotots/internal/contracts/tsoniccore"
	"github.com/tsoniclang/gotots/internal/emit/api"
	pointermarker "github.com/tsoniclang/gotots/internal/emit/marker/pointer"
	interfacecontract "github.com/tsoniclang/gotots/internal/emit/runtime/interfacevalue/contract"
	definedtype "github.com/tsoniclang/gotots/internal/emit/type/defined"
	"github.com/tsoniclang/gotots/internal/emit/value/interfacevalue"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

func errorTargetElement(source types.Type) types.Type {
	pointer, ok := source.Underlying().(*types.Pointer)
	if !ok {
		return nil
	}
	element := pointer.Elem()
	if types.IsInterface(element) || types.AssignableTo(element, types.Universe.Lookup("error").Type()) {
		return element
	}
	return nil
}

func errorTargetMethod(
	context api.Context,
	children api.ChildEmitter,
	runtimeName string,
	source, element types.Type,
) (tsgo.MethodDeclaration, []api.RootRequest, error) {
	factory := context.Factory()
	pointer := api.DirectExpression(payload(factory, factory.ThisExpression()))
	if defined, ok := definedtype.ResolvePointer(source); ok {
		var err error
		pointer, err = defined.Project(context, pointer)
		if err != nil {
			return nil, nil, err
		}
	}
	failure := factory.Identifier("failure")
	test, err := interfacevalue.Test(context, types.Universe.Lookup("error").Type(), element, failure)
	if err != nil {
		return nil, nil, err
	}
	selected, err := interfacevalue.Extract(context, nil, element, failure)
	if err != nil {
		return nil, nil, err
	}
	target, err := children.RepresentedType(context, nil, element)
	if err != nil {
		return nil, nil, err
	}
	destination := factory.Identifier("destination")
	write, err := pointermarker.Operation(
		context, tsoniccore.SymbolStorePointer, []api.TypeEmission{target},
		[]api.ExpressionEmission{api.DirectExpression(destination), selected},
	)
	if err != nil {
		return nil, nil, err
	}
	body := append(pointer.Before(), factory.VariableStatement(nil, factory.VariableDeclarationList(
		[]tsgo.VariableDeclaration{factory.VariableDeclaration(destination, nil, nil, pointer.Value())},
		tsgo.NodeFlagsConst,
	)))
	body = append(body, factory.IfStatement(
		factory.BinaryExpression(nil, destination, nil, factory.BinaryOperatorToken(tsgo.BinaryOperatorEqualsEqualsEqualsToken), factory.Identifier("undefined")),
		factory.ReturnStatement(factory.Identifier("undefined")), nil,
	))
	body = append(body, test.Before()...)
	success := append(write.Before(), factory.ExpressionStatement(write.Value()), factory.ReturnStatement(factory.TrueLiteral()))
	body = append(body, factory.IfStatement(test.Value(), factory.Block(success, true), nil), factory.ReturnStatement(factory.FalseLiteral()))
	method := factory.MethodDeclaration(
		[]tsgo.ModifierLike{factory.OverrideKeyword()}, nil, factory.Identifier(interfacecontract.AssignErrorMember),
		nil, nil, []tsgo.ParameterDeclaration{
			operationParameter(factory, "failure", factory.TypeReferenceNode(factory.Identifier(runtimeName), nil)),
		}, factory.UnionTypeNode([]tsgo.TypeNode{
			factory.KeywordTypeNode(tsgo.KeywordTypeSyntaxKindBooleanKeyword),
			factory.KeywordTypeNode(tsgo.KeywordTypeSyntaxKindUndefinedKeyword),
		}), factory.Block(body, true),
	)
	return method, api.CombineRequests(pointer.Requests(), test.Requests(), write.Requests()), nil
}

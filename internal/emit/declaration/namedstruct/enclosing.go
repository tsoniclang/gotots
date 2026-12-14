package namedstruct

import (
	"go/ast"
	"go/types"
	"slices"

	"github.com/tsoniclang/gotots/internal/contracts/tsoniccore"
	"github.com/tsoniclang/gotots/internal/emit/api"
	pointermarker "github.com/tsoniclang/gotots/internal/emit/marker/pointer"
	panicruntime "github.com/tsoniclang/gotots/internal/emit/runtime/panic"
	"github.com/tsoniclang/gotots/internal/emit/value/namedstructstorage"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

func enclosingMembers(context api.Context, source ast.Node, sourceType types.Type, className string, classType tsgo.TypeNode, layout layoutEmission) (tsgo.VariableStatement, []tsgo.ClassElement, []api.RootRequest, error) {
	_, head, ok := namedstructstorage.Prefix(context, sourceType)
	index := slices.IndexFunc(layout.fields, func(entry layoutField) bool { return entry.field.object == head })
	if !ok || layout.storageType == nil || index < 0 {
		return nil, nil, nil, &api.InvariantError{Role: context.Role(), Reason: "enclosing projection has no concrete prefix field"}
	}
	factory := context.Factory()
	field := layout.fields[index]
	parent := api.DirectType(classType)
	child := api.DirectType(field.logicalType)
	parentPointer, err := pointermarker.Type(context, parent, false)
	if err != nil {
		return nil, nil, nil, err
	}
	childPointer, err := pointermarker.Type(context, child, false)
	if err != nil {
		return nil, nil, nil, err
	}
	arguments := []tsgo.TypeNode{field.storageType, parentPointer.Value()}
	table, err := context.Names().Temporary(api.TemporaryEnclosingLocations)
	if err != nil {
		return nil, nil, nil, err
	}
	parents := factory.Identifier(table)
	locations := factory.VariableStatement(nil, factory.VariableDeclarationList([]tsgo.VariableDeclaration{
		factory.VariableDeclaration(parents, nil, factory.TypeReferenceNode(factory.Identifier("WeakMap"), arguments),
			factory.NewExpression(factory.Identifier("WeakMap"), arguments, nil)),
	}, tsgo.NodeFlagsConst))
	lookup := func(method string, values ...tsgo.Expression) tsgo.Expression {
		return factory.CallExpression(factory.PropertyAccessExpression(parents, nil, factory.Identifier(method), tsgo.NodeFlagsNone), nil, nil, values, tsgo.NodeFlagsNone)
	}
	original := factory.Identifier("$parent")
	loaded, err := pointermarker.Operation(context, tsoniccore.SymbolLoadPointer, []api.TypeEmission{parent}, []api.ExpressionEmission{api.DirectExpression(original)})
	if err != nil {
		return nil, nil, nil, err
	}
	storage := factory.CallExpression(property(context, className, api.StructStorageOfMember), nil, nil, []tsgo.Expression{loaded.Value()}, tsgo.NodeFlagsNone)
	capture := factory.VariableStatement(nil, factory.VariableDeclarationList([]tsgo.VariableDeclaration{
		factory.VariableDeclaration(factory.Identifier("$record"), nil, layout.storageType, storage),
	}, tsgo.NodeFlagsConst))
	selected := property(context, "$record", field.field.name)
	address, err := pointermarker.Operation(context, tsoniccore.SymbolAddressOf, []api.TypeEmission{api.DirectType(field.storageType)}, []api.ExpressionEmission{api.DirectExpression(selected)})
	if err != nil {
		return nil, nil, nil, err
	}
	address, err = context.Values().ProjectStoragePointer(context.WithRole(api.RoleUnaryOperand), source, head.Type(), address)
	if err != nil {
		return nil, nil, nil, err
	}
	body := []tsgo.Statement{capture, factory.ExpressionStatement(lookup("set", selected, original))}
	body = append(body, address.Before()...)
	body = append(body, factory.ReturnStatement(address.Value()))
	forward := operationMethod(context, namedstructstorage.PrefixMember, []tsgo.ParameterDeclaration{
		parameter(context, original.Text(), parentPointer.Value()),
	}, childPointer.Value(), body, nil, nil)
	input := factory.Identifier("$child")
	key, err := pointermarker.Operation(context, tsoniccore.SymbolLoadPointer, []api.TypeEmission{child}, []api.ExpressionEmission{api.DirectExpression(input)})
	if err != nil {
		return nil, nil, nil, err
	}
	key, err = context.Values().ToStorage(context, source, head.Type(), key)
	if err != nil {
		return nil, nil, nil, err
	}
	failure, err := context.Names().Runtime(api.RuntimePanic, api.ImportPhaseValue)
	if err != nil {
		return nil, nil, nil, err
	}
	absent := factory.KeywordTypeNode(tsgo.KeywordTypeSyntaxKindUndefinedKeyword)
	nullable := func(pointer api.TypeEmission) tsgo.TypeNode {
		return factory.UnionTypeNode([]tsgo.TypeNode{pointer.Value(), absent})
	}
	result := factory.BinaryExpression(nil, lookup("get", key.Value()), nil, factory.BinaryOperatorToken(tsgo.BinaryOperatorQuestionQuestionToken),
		panicruntime.Call(factory, failure.Name(), factory.StringLiteral("pointer has no enclosing record", tsgo.TokenFlagsNone)))
	body = []tsgo.Statement{factory.IfStatement(
		factory.BinaryExpression(nil, input, nil, factory.BinaryOperatorToken(tsgo.BinaryOperatorEqualsEqualsEqualsToken), factory.Identifier("undefined")),
		factory.ReturnStatement(factory.Identifier("undefined")), nil)}
	body = append(body, key.Before()...)
	body = append(body, factory.ReturnStatement(result))
	member, err := api.NamedStructOperationMemberName(api.NamedStructOperationEnclosing)
	if err != nil {
		return nil, nil, nil, err
	}
	inverse := operationMethod(context, member, []tsgo.ParameterDeclaration{
		parameter(context, input.Text(), nullable(childPointer)),
	}, nullable(parentPointer), body, nil, nil)
	return locations, []tsgo.ClassElement{forward, inverse}, api.CombineRequests(
		parentPointer.Requests(), childPointer.Requests(), loaded.Requests(), address.Requests(), key.Requests(), failure.Requests(),
	), nil
}

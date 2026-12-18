package enclosingindex

import "github.com/tsoniclang/gotots/internal/target/tsgo"

const Module = "implementations/enclosing-index.ts"
const Export = "createEnclosingIndexes"
const BindingModule = "support/enclosing-index.ts"
const Binding = "enclosingIndex"

func TableType(factory tsgo.Factory, key, parent tsgo.TypeNode) tsgo.TypeNode {
	keyParam := factory.ParameterDeclaration(nil, nil, factory.Identifier("key"), nil, key, nil)
	parentParam := factory.ParameterDeclaration(nil, nil, factory.Identifier("parent"), nil, parent, nil)
	get := factory.FunctionTypeNode(nil, []tsgo.ParameterDeclaration{keyParam}, factory.UnionTypeNode([]tsgo.TypeNode{
		parent, factory.KeywordTypeNode(tsgo.KeywordTypeSyntaxKindUndefinedKeyword),
	}))
	set := factory.FunctionTypeNode(nil, []tsgo.ParameterDeclaration{keyParam, parentParam}, factory.KeywordTypeNode(tsgo.KeywordTypeSyntaxKindVoidKeyword))
	return factory.TypeLiteralNode([]tsgo.TypeElement{
		factory.PropertySignatureDeclaration(nil, factory.Identifier("get"), nil, get, nil),
		factory.PropertySignatureDeclaration(nil, factory.Identifier("set"), nil, set, nil),
	})
}

func Declaration(factory tsgo.Factory) tsgo.Statement {
	key := factory.Identifier("Key")
	parent := factory.Identifier("Parent")
	result := TableType(factory, factory.TypeReferenceNode(key, nil), factory.TypeReferenceNode(parent, nil))
	signature := factory.FunctionTypeNode([]tsgo.TypeParameterDeclaration{
		factory.TypeParameterDeclaration(nil, key, factory.KeywordTypeNode(tsgo.KeywordTypeSyntaxKindObjectKeyword), nil, nil),
		factory.TypeParameterDeclaration(nil, parent, nil, nil, nil),
	}, nil, result)
	initialize := factory.CallExpression(factory.Identifier(Export), nil, nil, nil, tsgo.NodeFlagsNone)
	return factory.VariableStatement([]tsgo.ModifierLike{factory.ExportKeyword()}, factory.VariableDeclarationList([]tsgo.VariableDeclaration{
		factory.VariableDeclaration(factory.Identifier(Binding), nil, signature, initialize),
	}, tsgo.NodeFlagsConst))
}

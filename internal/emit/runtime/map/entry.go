package mapruntime

import "github.com/tsoniclang/gotots/internal/target/tsgo"

const (
	EntryKey   = "key"
	EntryValue = "value"
	EntryNext  = "next"
)

func entryType(factory tsgo.Factory, name string) tsgo.TypeAliasDeclaration {
	key := typeName(factory, keyTypeName)
	value := typeName(factory, valueTypeName)
	next := factory.UnionTypeNode([]tsgo.TypeNode{
		factory.TypeReferenceNode(factory.Identifier(name), []tsgo.TypeNode{key, value}),
		factory.KeywordTypeNode(tsgo.KeywordTypeSyntaxKindUndefinedKeyword),
	})
	field := func(name string, fieldType tsgo.TypeNode, modifiers ...tsgo.ModifierLike) tsgo.TypeElement {
		return factory.PropertySignatureDeclaration(
			modifiers, factory.Identifier(name), nil, fieldType, factory.OmittedExpression(),
		)
	}
	return factory.TypeAliasDeclaration(
		[]tsgo.ModifierLike{factory.ExportKeyword()},
		factory.Identifier(name),
		[]tsgo.TypeParameterDeclaration{typeParameter(factory, keyTypeName), typeParameter(factory, valueTypeName)},
		factory.TypeLiteralNode([]tsgo.TypeElement{
			field(EntryKey, key, factory.ReadonlyKeyword()),
			field(EntryValue, value),
			field(EntryNext, next),
		}),
	)
}

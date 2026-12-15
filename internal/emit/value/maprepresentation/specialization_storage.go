package maprepresentation

import (
	panicruntime "github.com/tsoniclang/gotots/internal/emit/runtime/panic"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

func (b specializationBuilder) matchesEntry(key tsgo.Expression) tsgo.Expression {
	return b.staticCall(
		specializationEqualOperation,
		b.element(b.id("entry"), b.number("0")),
		key,
	)
}

func (b specializationBuilder) nilMapMiss(key tsgo.Expression, result tsgo.Expression) tsgo.Block {
	if !b.dynamicKey {
		return b.returnBlock(result)
	}
	return b.factory.Block([]tsgo.Statement{
		b.factory.ExpressionStatement(b.staticCall(specializationHashOperation, key)),
		b.factory.ReturnStatement(result),
	}, true)
}

func (b specializationBuilder) findMethod() tsgo.MethodDeclaration {
	buckets := b.id("buckets")
	bucket := b.id("bucket")
	return b.method(
		[]tsgo.ModifierLike{b.factory.PrivateKeyword()},
		specializationFindOperation,
		[]tsgo.ParameterDeclaration{b.parameter("key", b.storageKeyType)},
		b.factory.UnionTypeNode([]tsgo.TypeNode{b.storageEntryType(), b.undefinedType()}),
		b.variable(
			tsgo.NodeFlagsConst,
			"buckets",
			nil,
			b.property(b.factory.ThisExpression(), "buckets"),
		),
		b.factory.IfStatement(
			b.undefined(buckets),
			b.nilMapMiss(b.id("key"), b.id("undefined")),
			nil,
		),
		b.variable(
			tsgo.NodeFlagsConst,
			"bucket",
			nil,
			b.call(buckets, "get", b.staticCall(specializationHashOperation, b.id("key"))),
		),
		b.factory.IfStatement(
			b.undefined(bucket),
			b.returnBlock(b.id("undefined")),
			nil,
		),
		b.forEntries(
			bucket,
			b.factory.IfStatement(
				b.matchesEntry(b.id("key")),
				b.returnBlock(b.id("entry")),
				nil,
			),
		),
		b.factory.ReturnStatement(b.id("undefined")),
	)
}

func (b specializationBuilder) lookupStatements() []tsgo.Statement {
	storageKey, statements := b.storageKeyBinding(b.id("key"))
	return append(statements, b.variable(
		tsgo.NodeFlagsConst,
		"found",
		nil,
		b.call(b.factory.ThisExpression(), specializationFindOperation, storageKey),
	))
}

func (b specializationBuilder) lookupMethod() tsgo.MethodDeclaration {
	found := b.id("found")
	return b.methodWithPrefix(
		nil,
		b.members.lookup,
		[]tsgo.ParameterDeclaration{b.parameter("key", b.keyType)},
		b.valueType,
		b.lookupStatements(),
		b.factory.ReturnStatement(
			b.staticCall(
				specializationCopyValueOperation,
				b.factory.ConditionalExpression(
					b.undefined(found),
					b.factory.QuestionToken(),
					b.property(b.factory.ThisExpression(), "zeroValue"),
					b.factory.ColonToken(),
					b.element(found, b.number("1")),
				),
			),
		),
	)
}

func (b specializationBuilder) lookupOKMethod() tsgo.MethodDeclaration {
	found := b.id("found")
	resultType := b.factory.TupleTypeNode([]tsgo.TypeNode{
		b.valueType,
		b.booleanType(),
	})
	return b.methodWithPrefix(
		nil,
		b.members.lookupOK,
		[]tsgo.ParameterDeclaration{b.parameter("key", b.keyType)},
		resultType,
		b.lookupStatements(),
		b.factory.IfStatement(
			b.undefined(found),
			b.returnBlock(
				b.factory.ArrayLiteralExpression(
					[]tsgo.Expression{
						b.staticCall(
							specializationCopyValueOperation,
							b.property(b.factory.ThisExpression(), "zeroValue"),
						),
						b.factory.FalseLiteral(),
					},
					false,
				),
			),
			nil,
		),
		b.factory.ReturnStatement(
			b.factory.ArrayLiteralExpression(
				[]tsgo.Expression{
					b.staticCall(
						specializationCopyValueOperation,
						b.element(found, b.number("1")),
					),
					b.factory.TrueLiteral(),
				},
				false,
			),
		),
	)
}

func (b specializationBuilder) storeMethod() tsgo.MethodDeclaration {
	buckets := b.id("buckets")
	hash := b.id("hash")
	bucket := b.id("bucket")
	entry := b.id("entry")
	storageKey, keyStatements := b.storageKeyBinding(b.id("key"))
	return b.methodWithPrefix(
		nil,
		b.members.store,
		[]tsgo.ParameterDeclaration{
			b.parameter("key", b.keyType),
			b.parameter("value", b.valueType),
		},
		b.voidType(),
		keyStatements,
		b.variable(
			tsgo.NodeFlagsConst,
			"buckets",
			b.storageType(),
			b.property(b.factory.ThisExpression(), "buckets"),
		),
		b.factory.IfStatement(
			b.undefined(buckets),
			b.factory.Block([]tsgo.Statement{b.factory.ExpressionStatement(panicCall(b))}, true),
			nil,
		),
		b.variable(tsgo.NodeFlagsConst, "hash", nil, b.staticCall(specializationHashOperation, storageKey)),
		b.variable(tsgo.NodeFlagsConst, "bucket", nil, b.call(buckets, "get", hash)),
		b.factory.IfStatement(
			b.binary(bucket, tsgo.BinaryOperatorExclamationEqualsEqualsToken, b.id("undefined")),
			b.factory.Block([]tsgo.Statement{
				b.forEntries(
					bucket,
					b.factory.IfStatement(
						b.matchesEntry(storageKey),
						b.factory.Block([]tsgo.Statement{
							b.factory.ExpressionStatement(b.assign(
								b.element(entry, b.number("1")),
								b.staticCall(specializationCopyValueOperation, b.id("value")),
							)),
							b.factory.ReturnStatement(nil),
						}, true),
						nil,
					),
				),
			}, true),
			nil,
		),
		b.variable(
			tsgo.NodeFlagsConst,
			"entry",
			b.storageEntryType(),
			b.factory.ArrayLiteralExpression([]tsgo.Expression{
				b.staticCall(specializationCopyOperation, storageKey),
				b.staticCall(specializationCopyValueOperation, b.id("value")),
			}, false),
		),
		b.factory.IfStatement(
			b.undefined(bucket),
			b.factory.Block([]tsgo.Statement{
				b.factory.ExpressionStatement(b.call(
					buckets, "set", hash,
					b.factory.ArrayLiteralExpression([]tsgo.Expression{entry}, false),
				)),
			}, true),
			b.factory.Block([]tsgo.Statement{
				b.factory.ExpressionStatement(b.call(bucket, "push", entry)),
			}, true),
		),
		b.factory.ExpressionStatement(
			b.factory.PostfixUnaryExpression(
				b.property(b.factory.ThisExpression(), "count"),
				tsgo.PostfixUnaryExpressionOperatorKindPlusPlusToken,
			),
		),
	)
}

func panicCall(b specializationBuilder) tsgo.CallExpression {
	return panicruntime.Call(
		b.factory,
		b.panicName,
		b.factory.StringLiteral(
			"assignment to entry in nil map",
			tsgo.TokenFlagsNone,
		),
	)
}

func (b specializationBuilder) deleteMethod() tsgo.MethodDeclaration {
	buckets := b.id("buckets")
	hash := b.id("hash")
	bucket := b.id("bucket")
	index := b.id("index")
	storageKey, keyStatements := b.storageKeyBinding(b.id("key"))
	remove := b.factory.IfStatement(
		b.binary(b.property(bucket, "length"), tsgo.BinaryOperatorEqualsEqualsEqualsToken, b.number("1")),
		b.factory.Block([]tsgo.Statement{
			b.factory.ExpressionStatement(b.call(buckets, "delete", hash)),
		}, true),
		b.factory.Block([]tsgo.Statement{
			b.factory.ExpressionStatement(b.call(bucket, "splice", index, b.number("1"))),
		}, true),
	)
	return b.methodWithPrefix(
		nil,
		b.members.deleteMember,
		[]tsgo.ParameterDeclaration{b.parameter("key", b.keyType)},
		b.voidType(),
		keyStatements,
		b.variable(
			tsgo.NodeFlagsConst,
			"buckets",
			nil,
			b.property(b.factory.ThisExpression(), "buckets"),
		),
		b.factory.IfStatement(
			b.undefined(buckets),
			b.nilMapMiss(storageKey, nil),
			nil,
		),
		b.variable(tsgo.NodeFlagsConst, "hash", nil, b.staticCall(specializationHashOperation, storageKey)),
		b.variable(tsgo.NodeFlagsConst, "bucket", nil, b.call(buckets, "get", hash)),
		b.factory.IfStatement(
			b.undefined(bucket),
			b.factory.Block([]tsgo.Statement{b.factory.ReturnStatement(nil)}, true),
			nil,
		),
		b.variable(tsgo.NodeFlagsLet, "index", nil, b.number("0")),
		b.forEntries(
			bucket,
			b.factory.IfStatement(
				b.matchesEntry(storageKey),
				b.factory.Block([]tsgo.Statement{
					remove,
					b.factory.ExpressionStatement(
						b.factory.PostfixUnaryExpression(
							b.property(b.factory.ThisExpression(), "count"),
							tsgo.PostfixUnaryExpressionOperatorKindMinusMinusToken,
						),
					),
					b.factory.ReturnStatement(nil),
				}, true),
				nil,
			),
			b.factory.ExpressionStatement(
				b.factory.PostfixUnaryExpression(index, tsgo.PostfixUnaryExpressionOperatorKindPlusPlusToken),
			),
		),
	)
}

func (b specializationBuilder) lengthMethod() tsgo.MethodDeclaration {
	return b.method(
		nil,
		b.members.length,
		nil,
		b.numberType(),
		b.factory.ReturnStatement(
			b.property(b.factory.ThisExpression(), "count"),
		),
	)
}

func (b specializationBuilder) isNilMethod() tsgo.MethodDeclaration {
	return b.method(
		nil,
		b.members.isNil,
		nil,
		b.booleanType(),
		b.factory.ReturnStatement(
			b.undefined(
				b.property(b.factory.ThisExpression(), "buckets"),
			),
		),
	)
}

func (b specializationBuilder) clearMethod() tsgo.MethodDeclaration {
	return b.method(
		nil,
		b.members.clear,
		nil,
		b.voidType(),
		b.factory.IfStatement(
			b.undefined(b.property(b.factory.ThisExpression(), "buckets")),
			b.factory.Block([]tsgo.Statement{
				b.factory.ReturnStatement(nil),
			}, true),
			nil,
		),
		b.factory.ExpressionStatement(
			b.call(
				b.property(b.factory.ThisExpression(), "buckets"),
				"clear",
			),
		),
		b.factory.ExpressionStatement(
			b.assign(
				b.property(b.factory.ThisExpression(), "count"),
				b.number("0"),
			),
		),
	)
}

func (b specializationBuilder) keysMethod() tsgo.MethodDeclaration {
	result := b.id("result")
	buckets := b.id("buckets")
	bucket := b.id("bucket")
	entry := b.id("entry")
	return b.method(
		nil,
		b.members.keys,
		nil,
		b.factory.ArrayTypeNode(b.keyType),
		b.variable(
			tsgo.NodeFlagsConst,
			"result",
			b.factory.ArrayTypeNode(b.keyType),
			b.factory.ArrayLiteralExpression(nil, false),
		),
		b.variable(
			tsgo.NodeFlagsConst,
			"buckets",
			b.storageType(),
			b.property(b.factory.ThisExpression(), "buckets"),
		),
		b.factory.IfStatement(
			b.undefined(buckets),
			b.returnBlock(result),
			nil,
		),
		b.factory.ForOfStatement(
			nil,
			b.factory.VariableDeclarationList(
				[]tsgo.VariableDeclaration{
					b.factory.VariableDeclaration(
						bucket,
						nil,
						nil,
						nil,
					),
				},
				tsgo.NodeFlagsConst,
			),
			b.call(buckets, "values"),
			b.factory.Block([]tsgo.Statement{
				b.factory.ForOfStatement(
					nil,
					b.factory.VariableDeclarationList(
						[]tsgo.VariableDeclaration{
							b.factory.VariableDeclaration(
								entry,
								nil,
								nil,
								nil,
							),
						},
						tsgo.NodeFlagsConst,
					),
					bucket,
					b.factory.Block([]tsgo.Statement{
						b.factory.ExpressionStatement(
							b.call(
								result,
								"push",
								b.reifyKeyExpression(
									b.element(entry, b.number("0")),
								),
							),
						),
					}, true),
				),
			}, true),
		),
		b.factory.ReturnStatement(result),
	)
}

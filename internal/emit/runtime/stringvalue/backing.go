package stringvalue

import (
	"github.com/tsoniclang/gotots/internal/emit/runtime/memoryview"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

func (b builder) nativeText(value tsgo.Expression) tsgo.Expression {
	return b.binary(b.factory.TypeOfExpression(value), tsgo.BinaryOperatorEqualsEqualsEqualsToken, b.text("string"))
}

func (b builder) textRoot() tsgo.Expression {
	return b.binary(b.own("root"), tsgo.BinaryOperatorQuestionQuestionToken, b.factory.ThisExpression())
}

func (b builder) textContent(name string) tsgo.MethodDeclaration {
	start := b.id("start")
	return b.method(TextMember, nil, b.textType(),
		b.factory.IfStatement(b.nativeText(b.own("backing")), b.factory.Block([]tsgo.Statement{
			b.factory.IfStatement(b.binary(b.own("root"), tsgo.BinaryOperatorEqualsEqualsEqualsToken, b.undefined()), b.result(b.own("backing")), nil),
			b.variable("start", b.call(b.id("Number"), b.own("offset"))),
			b.result(b.call(b.member(b.own("backing"), "slice"), start,
				b.binary(start, tsgo.BinaryOperatorPlusToken, b.call(b.id("Number"), b.own("count"))))),
		}, true), nil),
		b.result(b.call(b.member(b.id(name), "regionText"), b.own("backing"), b.own("offset"), b.own("count"))))
}

func (b builder) dataRegion() tsgo.MethodDeclaration {
	byteType := b.reference("uint8")
	storage := b.id("storage")
	index := b.own("offset")
	copyBytes := b.call(b.member(b.id("Array"), "from"), b.own("backing"), b.factory.ArrowFunction(nil, nil,
		[]tsgo.ParameterDeclaration{b.parameter("character", b.textType())}, byteType, b.factory.EqualsGreaterThanToken(),
		b.factory.AsExpression(b.call(b.member(b.id("character"), "charCodeAt"), b.number("0")), byteType)))
	saved := b.member(b.id("root"), "storage")
	return b.method(DataRegionMember, nil, b.optional(memoryview.RegionType(b.factory, byteType)),
		b.factory.IfStatement(b.nativeText(b.own("backing")), b.factory.Block([]tsgo.Statement{
			b.factory.IfStatement(b.binary(index, tsgo.BinaryOperatorGreaterThanEqualsToken, b.member(b.own("backing"), "length")), b.result(b.undefined()), nil),
			b.variable("root", b.textRoot()),
			b.variable("storage", b.binary(saved, tsgo.BinaryOperatorQuestionQuestionToken,
				b.factory.ParenthesizedExpression(b.binary(saved, tsgo.BinaryOperatorEqualsToken, copyBytes)))),
			b.result(memoryview.Indexed(b.factory, byteType, storage, b.call(b.id("Number"), index))),
		}, true), nil),
		b.result(b.call(b.id("goRegionView"), b.own("backing"), index)))
}

func (b builder) dataAddress() tsgo.MethodDeclaration {
	region := b.id("region")
	return b.method(DataMember, nil, b.optional(b.reference("Pointer", b.reference("uint8"))),
		b.variable("region", b.call(b.own(DataRegionMember))),
		b.result(b.factory.ConditionalExpression(b.binary(region, tsgo.BinaryOperatorEqualsEqualsEqualsToken, b.undefined()),
			b.factory.QuestionToken(), b.undefined(), b.factory.ColonToken(), b.call(b.id("goRegionAddress"), region, b.number("0")))))
}

func (b builder) regionText() tsgo.MethodDeclaration {
	byteType := b.reference("uint8")
	index := b.id("index")
	appendChunk := func() tsgo.Statement {
		return b.invoke(b.binary(b.id("text"), tsgo.BinaryOperatorPlusEqualsToken,
			b.call(b.member(b.member(b.id("globalThis"), "String"), "fromCharCode"), b.factory.SpreadElement(b.id("chunk")))))
	}
	materialize := func(start, length, zero tsgo.Expression, chunked bool) tsgo.Statement {
		location := b.binary(start, tsgo.BinaryOperatorPlusToken, index)
		read := b.factory.CallExpression(b.id("goRegionRead"), nil, []tsgo.TypeNode{byteType}, []tsgo.Expression{b.id("region"), location}, tsgo.NodeFlagsNone)
		statements := []tsgo.Statement{
			b.invoke(b.binary(b.id("text"), tsgo.BinaryOperatorPlusEqualsToken, b.call(b.member(b.member(b.id("globalThis"), "String"), "fromCharCode"), read))),
		}
		if chunked {
			statements = []tsgo.Statement{
				b.invoke(b.call(b.member(b.id("chunk"), "push"), read)),
				b.factory.IfStatement(b.binary(b.member(b.id("chunk"), "length"), tsgo.BinaryOperatorEqualsEqualsEqualsToken, b.number("4096")),
					b.factory.Block([]tsgo.Statement{appendChunk(), b.invoke(b.binary(b.member(b.id("chunk"), "length"), tsgo.BinaryOperatorEqualsToken, b.number("0")))}, true), nil),
			}
		}
		return b.factory.ForStatement(b.factory.VariableDeclarationList([]tsgo.VariableDeclaration{
			b.factory.VariableDeclaration(index, nil, nil, zero),
		}, tsgo.NodeFlagsLet), b.binary(index, tsgo.BinaryOperatorLessThanToken, length),
			b.factory.PostfixUnaryExpression(index, tsgo.PostfixUnaryExpressionOperatorKindPlusPlusToken), b.factory.Block(statements, true))
	}
	safeInteger := func(value tsgo.Expression) tsgo.Expression {
		return b.call(b.member(b.id("Number"), "isSafeInteger"), value)
	}
	numericRange := b.binary(safeInteger(b.id("numericStart")), tsgo.BinaryOperatorAmpersandAmpersandToken,
		b.binary(safeInteger(b.id("numericLength")), tsgo.BinaryOperatorAmpersandAmpersandToken,
			safeInteger(b.binary(b.id("numericStart"), tsgo.BinaryOperatorPlusToken, b.id("numericLength")))))
	return b.factory.MethodDeclaration([]tsgo.ModifierLike{b.factory.PrivateKeyword(), b.factory.StaticKeyword()},
		nil, b.id("regionText"), nil, nil, []tsgo.ParameterDeclaration{
			b.parameter("region", memoryview.RegionType(b.factory, byteType)),
			b.parameter("offset", b.integerType()), b.parameter("length", b.integerType()),
		}, b.textType(), b.factory.Block([]tsgo.Statement{
			b.variable("start", b.call(b.id("BigInt"), b.id("offset"))),
			b.variable("numericStart", b.call(b.id("Number"), b.id("start"))),
			b.variable("numericLength", b.call(b.id("Number"), b.id("length"))),
			b.factory.VariableStatement(nil, b.factory.VariableDeclarationList([]tsgo.VariableDeclaration{
				b.factory.VariableDeclaration(b.id("text"), nil, b.textType(), b.text("")),
			}, tsgo.NodeFlagsLet)),
			b.factory.IfStatement(numericRange, b.factory.Block([]tsgo.Statement{
				b.factory.VariableStatement(nil, b.factory.VariableDeclarationList([]tsgo.VariableDeclaration{
					b.factory.VariableDeclaration(b.id("chunk"), nil, b.factory.ArrayTypeNode(byteType), b.factory.ArrayLiteralExpression(nil, false)),
				}, tsgo.NodeFlagsConst)),
				materialize(b.id("numericStart"), b.id("numericLength"), b.number("0"), true), appendChunk(), b.result(b.id("text")),
			}, true), nil),
			materialize(b.id("start"), b.id("length"), b.factory.BigIntLiteral("0n", tsgo.TokenFlagsNone), false), b.result(b.id("text")),
		}, true))
}

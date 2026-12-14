package stringvalue

import (
	"github.com/tsoniclang/gotots/internal/emit/api"
	"github.com/tsoniclang/gotots/internal/emit/runtime/memoryview"
	"github.com/tsoniclang/gotots/internal/emit/typescriptclass"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

const (
	EmptyMember        = "empty"
	FromTextMember     = "fromText"
	FromRegionMember   = "fromRegion"
	TextMember         = "text"
	EqualMember        = "equals"
	DataMember         = "data"
	DataRegionMember   = "dataRegion"
	SourceLengthMember = "sourceLength"
	SliceMember        = "slice"
	ReadMember         = "read"
)

func Build(factory tsgo.Factory, symbol api.RuntimeSymbol) (tsgo.Statement, error) {
	contract, err := api.RuntimeContract(symbol)
	if err != nil {
		return nil, err
	}
	target := builder{factory: factory}
	switch symbol {
	case api.RuntimeStringValue:
		return target.value(contract.ExportedName()), nil
	default:
		return nil, &api.RuntimeSymbolError{Symbol: symbol}
	}
}

func (b builder) value(name string) tsgo.Statement {
	byteType := b.reference("uint8")
	stringType := b.reference(name)
	backingType := b.factory.UnionTypeNode([]tsgo.TypeNode{b.textType(), memoryview.RegionType(b.factory, byteType)})
	newValue := func(backing, offset, length, root tsgo.Expression) tsgo.Expression {
		return b.factory.NewExpression(b.id(name), nil, []tsgo.Expression{backing, offset, length, root})
	}
	start, end := b.id("start"), b.id("end")
	invalidSlice := b.binary(b.binary(start, tsgo.BinaryOperatorLessThanToken, b.number("0")), tsgo.BinaryOperatorBarBarToken,
		b.binary(b.binary(end, tsgo.BinaryOperatorLessThanToken, start), tsgo.BinaryOperatorBarBarToken,
			b.binary(end, tsgo.BinaryOperatorGreaterThanToken, b.own("count"))))
	index := b.id("index")
	invalidIndex := b.binary(b.binary(index, tsgo.BinaryOperatorLessThanToken, b.number("0")), tsgo.BinaryOperatorBarBarToken,
		b.binary(index, tsgo.BinaryOperatorGreaterThanEqualsToken, b.own("count")))
	region := b.id("region")
	return typescriptclass.Declaration(b.factory, []tsgo.ModifierLike{b.factory.ExportKeyword()}, b.id(name), nil, nil, []tsgo.ClassElement{
		b.factory.PropertyDeclaration([]tsgo.ModifierLike{b.factory.StaticKeyword(), b.factory.ReadonlyKeyword()}, b.id(EmptyMember), nil,
			stringType, newValue(b.text(""), b.number("0"), b.number("0"), b.undefined())),
		b.factory.PropertyDeclaration([]tsgo.ModifierLike{b.factory.DeclareKeyword(), b.factory.PrivateKeyword()}, b.id("storage"),
			b.factory.QuestionToken(), b.factory.ArrayTypeNode(byteType), nil),
		b.factory.ConstructorDeclaration([]tsgo.ModifierLike{b.factory.PrivateKeyword()}, nil, []tsgo.ParameterDeclaration{
			b.fieldParameter("backing", backingType), b.fieldParameter("offset", b.integerType()), b.fieldParameter("count", b.integerType()),
			b.fieldParameter("root", b.optional(stringType)),
		}, nil, b.factory.Block(nil, true)),
		b.staticMethod(FromTextMember, []tsgo.ParameterDeclaration{b.parameter("value", b.textType())}, stringType,
			b.factory.IfStatement(b.binary(b.member(b.id("value"), "length"), tsgo.BinaryOperatorEqualsEqualsEqualsToken, b.number("0")),
				b.result(b.member(b.id(name), EmptyMember)), nil),
			b.result(newValue(b.id("value"), b.number("0"), b.member(b.id("value"), "length"), b.undefined()))),
		b.staticMethod(FromRegionMember, []tsgo.ParameterDeclaration{
			b.parameter("region", b.optional(memoryview.RegionType(b.factory, byteType))), b.parameter("length", b.integerType()),
		}, stringType,
			b.factory.IfStatement(b.binary(b.id("length"), tsgo.BinaryOperatorLessThanToken, b.number("0")), b.fail("unsafe string length is negative"), nil),
			b.factory.IfStatement(b.binary(region, tsgo.BinaryOperatorEqualsEqualsEqualsToken, b.undefined()), b.factory.Block([]tsgo.Statement{
				b.factory.IfStatement(b.binary(b.id("length"), tsgo.BinaryOperatorExclamationEqualsToken, b.number("0")), b.fail("unsafe string on nil pointer"), nil),
				b.result(b.member(b.id(name), EmptyMember)),
			}, true), nil),
			b.result(newValue(region, b.number("0"), b.id("length"), b.undefined()))),
		b.method(SourceLengthMember, nil, b.integerType(), b.result(b.own("count"))),
		b.equal(stringType),
		b.textContent(name),
		b.regionText(),
		b.dataRegion(),
		b.dataAddress(),
		b.method(ReadMember, []tsgo.ParameterDeclaration{b.parameter("index", b.integerType())}, byteType,
			b.factory.IfStatement(invalidIndex, b.fail("Go string index out of range"), nil),
			b.factory.IfStatement(b.nativeText(b.own("backing")),
				b.result(b.factory.AsExpression(b.call(b.member(b.own("backing"), "charCodeAt"),
					b.binary(b.call(b.id("Number"), b.own("offset")), tsgo.BinaryOperatorPlusToken, b.call(b.id("Number"), index))), byteType)), nil),
			b.result(b.factory.CallExpression(b.id("goRegionRead"), nil, []tsgo.TypeNode{byteType}, []tsgo.Expression{
				b.own("backing"), b.exactArithmetic(b.own("offset"), tsgo.BinaryOperatorPlusToken, index),
			}, tsgo.NodeFlagsNone))),
		b.method(SliceMember, []tsgo.ParameterDeclaration{b.parameter("low", b.integerType()),
			b.factory.ParameterDeclaration(nil, nil, b.id("high"), b.factory.QuestionToken(), b.integerType(), nil)}, stringType,
			b.variable("start", b.id("low")),
			b.variable("end", b.binary(b.id("high"), tsgo.BinaryOperatorQuestionQuestionToken, b.own("count"))),
			b.factory.IfStatement(invalidSlice, b.fail("Go string slice bounds out of range"), nil),
			b.result(newValue(b.own("backing"), b.exactArithmetic(b.own("offset"), tsgo.BinaryOperatorPlusToken, start),
				b.exactArithmetic(end, tsgo.BinaryOperatorMinusToken, start),
				b.factory.ConditionalExpression(b.nativeText(b.own("backing")), b.factory.QuestionToken(), b.textRoot(), b.factory.ColonToken(), b.undefined())))),
	})
}

func (b builder) equal(stringType tsgo.TypeNode) tsgo.MethodDeclaration {
	other := b.id("other")
	count := b.own("count")
	otherCount := b.member(other, "count")
	differentLength := b.binary(b.binary(count, tsgo.BinaryOperatorLessThanToken, otherCount),
		tsgo.BinaryOperatorBarBarToken, b.binary(count, tsgo.BinaryOperatorGreaterThanToken, otherCount))
	isText := func(value tsgo.Expression) tsgo.Expression {
		return b.nativeText(b.member(value, "backing"))
	}
	receiver := b.factory.ThisExpression()
	index := b.id("index")
	zero := b.factory.ConditionalExpression(
		b.binary(count, tsgo.BinaryOperatorGreaterThanToken, b.member(b.id("Number"), "MAX_SAFE_INTEGER")),
		b.factory.QuestionToken(), b.factory.BigIntLiteral("0n", tsgo.TokenFlagsNone), b.factory.ColonToken(), b.number("0"))
	return b.method(EqualMember, []tsgo.ParameterDeclaration{b.parameter("other", stringType)},
		b.factory.KeywordTypeNode(tsgo.KeywordTypeSyntaxKindBooleanKeyword),
		b.factory.IfStatement(differentLength, b.result(b.factory.FalseLiteral()), nil),
		b.factory.IfStatement(b.binary(isText(receiver), tsgo.BinaryOperatorAmpersandAmpersandToken, isText(other)),
			b.result(b.binary(b.call(b.own(TextMember)), tsgo.BinaryOperatorEqualsEqualsEqualsToken,
				b.call(b.member(other, TextMember)))), nil),
		b.factory.ForStatement(b.factory.VariableDeclarationList([]tsgo.VariableDeclaration{
			b.factory.VariableDeclaration(index, nil, b.integerType(), zero),
		}, tsgo.NodeFlagsLet), b.binary(index, tsgo.BinaryOperatorLessThanToken, count),
			b.factory.PostfixUnaryExpression(index, tsgo.PostfixUnaryExpressionOperatorKindPlusPlusToken),
			b.factory.Block([]tsgo.Statement{
				b.factory.IfStatement(b.binary(b.call(b.own(ReadMember), index), tsgo.BinaryOperatorExclamationEqualsEqualsToken,
					b.call(b.member(other, ReadMember), index)), b.result(b.factory.FalseLiteral()), nil),
			}, true)),
		b.result(b.factory.TrueLiteral()))
}

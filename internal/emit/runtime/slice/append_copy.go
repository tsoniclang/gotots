package slice

import "github.com/tsoniclang/gotots/internal/target/tsgo"

type appendInput struct {
	parameter tsgo.ParameterDeclaration
	argument  tsgo.Identifier
	count     tsgo.Expression
	before    []tsgo.Statement
}

func (b builder) appendInput(member Member) appendInput {
	if member == MemberAppendOne {
		return appendInput{
			parameter: b.parameter("value", b.typeT()),
			argument:  b.id("value"),
			count:     b.number("1"),
		}
	}
	length := b.property(b.id("values"), "length")
	return appendInput{
		parameter: b.parameter("values", b.factory.ArrayTypeNode(b.typeT())),
		argument:  b.id("values"),
		count:     length,
		before: []tsgo.Statement{b.factory.IfStatement(
			b.binary(length, tsgo.BinaryOperatorEqualsEqualsEqualsToken, b.number("0")),
			b.returnStatement(b.factory.ThisExpression()),
			nil,
		)},
	}
}

func (b builder) appendMethod(member Member) tsgo.MethodDeclaration {
	input := b.appendInput(member)
	length := b.thisProperty(MemberName(MemberLength))
	write := func(index, value tsgo.Expression) tsgo.Statement {
		return b.factory.ExpressionStatement(b.call(b.id("result"), MemberName(MemberSet), index, value))
	}
	var fill tsgo.Statement
	if member == MemberAppendOne {
		fill = write(length, input.argument)
	} else {
		fill = b.loop(input.count, write(
			b.add(length, b.id("index")),
			b.indexedValue(input.argument, b.id("index")),
		))
	}
	statements := append(input.before,
		b.variable(tsgo.NodeFlagsConst, "result",
			b.call(b.factory.ThisExpression(), "extend", b.id("zero"), b.add(length, input.count))),
		fill,
		b.returnStatement(b.id("result")),
	)
	return b.method(nil, MemberName(member), nil,
		[]tsgo.ParameterDeclaration{b.parameter("zero", b.typeT()), input.parameter},
		b.sliceType(), statements...)
}

func (b builder) extendMethod(sharedGrowth bool) tsgo.MethodDeclaration {
	backing := b.factory.NewExpression(
		b.id("Array"),
		[]tsgo.TypeNode{b.typeT()},
		[]tsgo.Expression{b.id("nextCapacity")},
	)
	copyExisting := b.loop(
		b.thisProperty(MemberName(MemberLength)),
		b.factory.ExpressionStatement(
			b.assign(
				b.index(b.id("backing"), b.id("index")),
				b.indexedValue(
					b.id("existingBacking"),
					b.add(b.thisProperty("offset"), b.id("index")),
				),
			),
		),
	)
	statements := []tsgo.Statement{
		b.variable(tsgo.NodeFlagsConst, "existingBacking", b.thisProperty("backing")),
		b.factory.IfStatement(
			b.binary(
				b.id("newLength"),
				tsgo.BinaryOperatorLessThanEqualsToken,
				b.thisProperty(MemberName(MemberCapacity)),
			),
			b.returnStatement(b.newSlice(
				b.id("existingBacking"),
				b.thisProperty("offset"),
				b.id("newLength"),
				b.thisProperty(MemberName(MemberCapacity)),
			)),
			nil,
		),
	}
	if sharedGrowth {
		statements = append(
			statements,
			b.variable(
				tsgo.NodeFlagsConst,
				"nextCapacity",
				b.call(
					b.id(b.className),
					StorageGrownCapacityMember,
					b.thisProperty(MemberName(MemberCapacity)),
					b.id("newLength"),
				),
			),
		)
	} else {
		statements = append(
			statements,
			b.variable(
				tsgo.NodeFlagsLet,
				"nextCapacity",
				b.initialGrowthCapacity(
					b.thisProperty(MemberName(MemberCapacity)),
				),
			),
			b.growCapacityLoop(b.id("newLength")),
		)
	}
	statements = append(
		statements,
		b.variable(
			tsgo.NodeFlagsConst,
			"backing",
			b.call(backing, "fill", b.id("zero")),
		),
		b.factory.IfStatement(
			b.binary(
				b.id("existingBacking"),
				tsgo.BinaryOperatorExclamationEqualsEqualsToken,
				b.factory.NullLiteral(),
			),
			b.factory.Block([]tsgo.Statement{copyExisting}, true),
			nil,
		),
		b.returnStatement(
			b.newSlice(
				b.id("backing"),
				b.number("0"),
				b.id("newLength"),
				b.id("nextCapacity"),
			),
		),
	)
	return b.method(
		[]tsgo.ModifierLike{b.factory.PrivateKeyword()},
		"extend",
		nil,
		[]tsgo.ParameterDeclaration{b.parameter("zero", b.typeT()), b.parameter("newLength", b.numberType())},
		b.sliceType(),
		statements...,
	)
}

func (b builder) copyMethod() tsgo.MethodDeclaration {
	count := b.factory.CallExpression(
		b.property(b.id("Math"), "min"),
		nil,
		nil,
		[]tsgo.Expression{
			b.property(b.id("target"), MemberName(MemberLength)),
			b.property(b.id("source"), MemberName(MemberLength)),
		},
		tsgo.NodeFlagsNone,
	)
	sameBacking := b.binary(
		b.id("targetBacking"),
		tsgo.BinaryOperatorEqualsEqualsEqualsToken,
		b.id("sourceBacking"),
	)
	copyElement := b.factory.ExpressionStatement(
		b.assign(
			b.index(
				b.id("targetBacking"),
				b.add(
					b.property(b.id("target"), "offset"),
					b.id("index"),
				),
			),
			b.indexedValue(
				b.id("sourceBacking"),
				b.add(
					b.property(b.id("source"), "offset"),
					b.id("index"),
				),
			),
		),
	)
	forwardCopy := b.loop(b.id("count"), copyElement)
	reverseCopy := b.factory.ForStatement(
		b.factory.VariableDeclarationList([]tsgo.VariableDeclaration{
			b.factory.VariableDeclaration(b.id("index"), nil, nil, b.subtract(b.id("count"), b.number("1"))),
		}, tsgo.NodeFlagsLet),
		b.binary(b.id("index"), tsgo.BinaryOperatorGreaterThanEqualsToken, b.number("0")),
		b.factory.PostfixUnaryExpression(b.id("index"), tsgo.PostfixUnaryExpressionOperatorKindMinusMinusToken),
		b.factory.Block([]tsgo.Statement{copyElement}, true),
	)
	reverseOverlap := b.binary(sameBacking, tsgo.BinaryOperatorAmpersandAmpersandToken,
		b.binary(b.property(b.id("target"), "offset"), tsgo.BinaryOperatorGreaterThanToken,
			b.property(b.id("source"), "offset")))
	directCopy := b.factory.Block([]tsgo.Statement{
		b.factory.IfStatement(
			reverseOverlap,
			reverseCopy,
			forwardCopy,
		),
		b.returnStatement(b.id("count")),
	}, true)
	values := b.factory.NewExpression(
		b.id("Array"),
		[]tsgo.TypeNode{b.typeT()},
		[]tsgo.Expression{b.id("count")},
	)
	captureProjected := b.loop(
		b.id("count"),
		b.factory.ExpressionStatement(b.assign(
			b.index(b.id("values"), b.id("index")),
			b.call(b.id("source"), MemberName(MemberGet), b.id("index")),
		)),
	)
	writeProjected := b.loop(
		b.id("count"),
		b.factory.ExpressionStatement(b.call(
			b.id("target"),
			MemberName(MemberSet),
			b.id("index"),
			b.indexedValue(b.id("values"), b.id("index")),
		)),
	)
	return b.method(
		[]tsgo.ModifierLike{b.factory.StaticKeyword()},
		MemberName(MemberCopy),
		[]tsgo.TypeParameterDeclaration{b.typeParameter()},
		[]tsgo.ParameterDeclaration{
			b.parameter("target", b.sliceType()),
			b.parameter("source", b.sliceType()),
		},
		b.numberType(),
		b.variable(tsgo.NodeFlagsConst, "count", count),
		b.variable(
			tsgo.NodeFlagsConst,
			"targetBacking",
			b.property(b.id("target"), "backing"),
		),
		b.variable(
			tsgo.NodeFlagsConst,
			"sourceBacking",
			b.property(b.id("source"), "backing"),
		),
		b.factory.IfStatement(
			b.binary(
				b.id("count"),
				tsgo.BinaryOperatorEqualsEqualsEqualsToken,
				b.number("0"),
			),
			b.returnStatement(b.number("0")),
			nil,
		),
		b.factory.IfStatement(
			b.binary(
				b.binary(
					b.id("targetBacking"),
					tsgo.BinaryOperatorExclamationEqualsEqualsToken,
					b.factory.NullLiteral(),
				),
				tsgo.BinaryOperatorAmpersandAmpersandToken,
				b.binary(
					b.id("sourceBacking"),
					tsgo.BinaryOperatorExclamationEqualsEqualsToken,
					b.factory.NullLiteral(),
				),
			),
			directCopy,
			nil,
		),
		b.variable(tsgo.NodeFlagsConst, "values", values),
		captureProjected,
		writeProjected,
		b.returnStatement(b.id("count")),
	)
}

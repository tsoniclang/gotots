package slice

import "github.com/tsoniclang/gotots/internal/target/tsgo"

func (b pointerSliceBuilder) pointerAppend(member Member) tsgo.MethodDeclaration {
	input := b.appendInput(member)
	count := b.globalCall("BigInt", b.thisProperty("count"))
	next := b.id("nextLength")
	writeAt := func(index, value tsgo.Expression) tsgo.Statement {
		return b.factory.ExpressionStatement(b.regionCall("goRegionWrite", b.thisProperty("region"), index, value))
	}
	var write tsgo.Statement
	if member == MemberAppendOne {
		write = writeAt(count, input.argument)
	} else {
		write = b.loop(input.count, writeAt(
			b.add(count, b.globalCall("BigInt", b.id("index"))),
			b.indexedValue(input.argument, b.id("index")),
		))
	}
	statements := append(input.before,
		b.variable(tsgo.NodeFlagsConst, "nextLength", b.add(count, b.globalCall("BigInt", input.count))),
		b.factory.IfStatement(b.binary(next, tsgo.BinaryOperatorLessThanEqualsToken, b.thisProperty("extent")),
			b.factory.Block([]tsgo.Statement{write, b.returnStatement(b.newPointerSlice(b.thisProperty("region"), next, b.thisProperty("extent")))}, true), nil),
		b.variable(tsgo.NodeFlagsConst, "result", b.factory.CallExpression(b.property(b.id(b.className), MemberName(MemberMake)), nil,
			[]tsgo.TypeNode{b.typeT()}, []tsgo.Expression{b.thisProperty("count"), next, b.id("zero")}, tsgo.NodeFlagsNone)),
		b.exactLoop(b.thisProperty("count"), b.factory.ExpressionStatement(b.call(b.id("result"), MemberName(MemberSet), b.id("index"),
			b.regionCall("goRegionRead", b.thisProperty("region"), b.id("index"))))),
		b.returnStatement(b.call(b.id("result"), MemberName(member), b.id("zero"), input.argument)),
	)
	return b.method(nil, MemberName(member), nil, []tsgo.ParameterDeclaration{
		b.parameter("zero", b.typeT()), input.parameter,
	}, b.sliceType(), statements...)
}

func (b pointerSliceBuilder) pointerAppendSlice() tsgo.MethodDeclaration {
	return b.method(nil, MemberName(MemberAppendSlice), nil, []tsgo.ParameterDeclaration{
		b.parameter("zero", b.typeT()), b.parameter("source", b.sliceType()),
	}, b.sliceType(),
		b.factory.VariableStatement(nil, b.factory.VariableDeclarationList([]tsgo.VariableDeclaration{
			b.factory.VariableDeclaration(b.id("values"), nil, b.factory.ArrayTypeNode(b.typeT()), b.factory.ArrayLiteralExpression(nil, false)),
		}, tsgo.NodeFlagsConst)),
		b.exactLoop(b.call(b.id("source"), MemberName(MemberSourceLength)), b.factory.ExpressionStatement(
			b.call(b.id("values"), "push", b.call(b.id("source"), MemberName(MemberGet), b.id("index"))))),
		b.returnStatement(b.call(b.factory.ThisExpression(), MemberName(MemberAppend), b.id("zero"), b.id("values"))))
}

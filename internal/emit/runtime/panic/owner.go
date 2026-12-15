package panicruntime

import (
	"github.com/tsoniclang/gotots/internal/emit/api"
	"github.com/tsoniclang/gotots/internal/emit/typescriptclass"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

const (
	RaiseName         = "raise"
	RaiseRuntimeName  = "raiseRuntime"
	NilPointerName    = "nilPointer"
	CreateRuntimeName = "createRuntime"
	RethrowName       = "rethrow"
	TakeName          = "take"
	RecoveredName     = "recovered"
)

func Build(
	factory tsgo.Factory,
	symbol api.RuntimeSymbol,
	panicName string,
	valueName string,
	runtimeValueName string,
	recoveryName string,
	deferPopName string,
	errorTokenName string,
	runtimeErrorTokenName string,
) (tsgo.Statement, error) {
	switch symbol {
	case api.RuntimePanic:
		return panicCarrier(factory, panicName, valueName, runtimeValueName), nil
	case api.RuntimePanicValue:
		return runtimePanicValue(
			factory,
			runtimeValueName,
			valueName,
			errorTokenName,
			runtimeErrorTokenName,
		), nil
	case api.RuntimeRecovery:
		return recovery(factory, recoveryName, panicName, valueName), nil
	case api.RuntimeDeferPop:
		return deferPop(factory, deferPopName, panicName), nil
	default:
		return nil, &api.RuntimeSymbolError{Symbol: symbol}
	}
}

func Call(
	factory tsgo.Factory,
	className string,
	message tsgo.Expression,
) tsgo.CallExpression {
	return staticCall(factory, className, RaiseRuntimeName, message)
}

func CallValue(
	factory tsgo.Factory,
	className string,
	value tsgo.Expression,
) tsgo.CallExpression {
	return staticCall(factory, className, RaiseName, value)
}

func NilPointer(factory tsgo.Factory, className string) tsgo.CallExpression {
	return staticCall(factory, className, NilPointerName)
}

func CreateRuntime(
	factory tsgo.Factory,
	className string,
	message tsgo.Expression,
) tsgo.CallExpression {
	return staticCall(factory, className, CreateRuntimeName, message)
}

func Rethrow(
	factory tsgo.Factory,
	value tsgo.Expression,
) tsgo.ThrowStatement {
	return factory.ThrowStatement(value)
}

func staticCall(
	factory tsgo.Factory,
	className string,
	memberName string,
	arguments ...tsgo.Expression,
) tsgo.CallExpression {
	return factory.CallExpression(
		factory.PropertyAccessExpression(
			factory.Identifier(className),
			nil,
			factory.Identifier(memberName),
			tsgo.NodeFlagsNone,
		),
		nil,
		nil,
		arguments,
		tsgo.NodeFlagsNone,
	)
}

func panicCarrier(
	factory tsgo.Factory,
	className string,
	valueName string,
	runtimeValueName string,
) tsgo.ClassDeclaration {
	valueType := factory.TypeReferenceNode(factory.Identifier(valueName), nil)
	return typescriptclass.Declaration(factory,
		[]tsgo.ModifierLike{factory.ExportKeyword()},
		factory.Identifier(className),
		nil,
		nil,
		[]tsgo.ClassElement{
			factory.ConstructorDeclaration(
				[]tsgo.ModifierLike{factory.PrivateKeyword()},
				nil,
				[]tsgo.ParameterDeclaration{
					parameterProperty(
						factory,
						"value",
						valueType,
						factory.PublicKeyword(),
						factory.ReadonlyKeyword(),
					),
				},
				nil,
				factory.Block(nil, true),
			),
			createRuntime(factory, className, runtimeValueName),
			raiseValue(factory, className, valueType),
			raiseRuntime(factory, className),
			staticNeverMethod(factory, NilPointerName, CreateRuntime(factory, className,
				factory.StringLiteral("invalid memory address or nil pointer dereference", tsgo.TokenFlagsNone))),
			rethrow(factory),
		},
	)
}

func rethrow(factory tsgo.Factory) tsgo.MethodDeclaration {
	return staticNeverMethod(
		factory,
		RethrowName,
		factory.Identifier("failure"),
		parameter(
			factory,
			"failure",
			factory.KeywordTypeNode(
				tsgo.KeywordTypeSyntaxKindObjectKeyword,
			),
		),
	)
}

func createRuntime(
	factory tsgo.Factory,
	className string,
	runtimeValueName string,
) tsgo.MethodDeclaration {
	return factory.MethodDeclaration(
		[]tsgo.ModifierLike{factory.StaticKeyword()},
		nil,
		factory.Identifier(CreateRuntimeName),
		nil,
		nil,
		[]tsgo.ParameterDeclaration{
			parameter(
				factory,
				"message",
				factory.KeywordTypeNode(
					tsgo.KeywordTypeSyntaxKindStringKeyword,
				),
			),
		},
		factory.TypeReferenceNode(factory.Identifier(className), nil),
		factory.Block(
			[]tsgo.Statement{
				factory.ReturnStatement(
					factory.NewExpression(
						factory.Identifier(className),
						nil,
						[]tsgo.Expression{
							factory.NewExpression(
								factory.Identifier(runtimeValueName),
								nil,
								[]tsgo.Expression{
									factory.Identifier("message"),
								},
							),
						},
					),
				),
			},
			true,
		),
	)
}

func raiseValue(
	factory tsgo.Factory,
	className string,
	valueType tsgo.TypeNode,
) tsgo.MethodDeclaration {
	value := factory.Identifier("value")
	return staticNeverMethod(
		factory,
		RaiseName,
		factory.NewExpression(
			factory.Identifier(className),
			nil,
			[]tsgo.Expression{value},
		),
		parameter(factory, "value", valueType),
	)
}

func raiseRuntime(
	factory tsgo.Factory,
	className string,
) tsgo.MethodDeclaration {
	return staticNeverMethod(
		factory,
		RaiseRuntimeName,
		CreateRuntime(factory, className, factory.Identifier("message")),
		parameter(
			factory,
			"message",
			factory.KeywordTypeNode(
				tsgo.KeywordTypeSyntaxKindStringKeyword,
			),
		),
	)
}

func staticNeverMethod(
	factory tsgo.Factory,
	name string,
	thrown tsgo.Expression,
	parameters ...tsgo.ParameterDeclaration,
) tsgo.MethodDeclaration {
	return factory.MethodDeclaration(
		[]tsgo.ModifierLike{factory.StaticKeyword()},
		nil,
		factory.Identifier(name),
		nil,
		nil,
		parameters,
		factory.KeywordTypeNode(tsgo.KeywordTypeSyntaxKindNeverKeyword),
		factory.Block(
			[]tsgo.Statement{factory.ThrowStatement(thrown)},
			true,
		),
	)
}

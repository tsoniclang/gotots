package stringruntime

import (
	"fmt"

	"github.com/tsoniclang/gotots/internal/emit/api"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

func Build(
	factory tsgo.Factory,
	symbols []api.RuntimeSymbol,
) ([]tsgo.Statement, error) {
	if len(symbols) == 0 {
		return nil, &BuildError{}
	}
	seen := make(map[api.RuntimeSymbol]struct{}, len(symbols))
	statements := make([]tsgo.Statement, 0, len(symbols))
	for _, symbol := range symbols {
		if _, duplicate := seen[symbol]; duplicate {
			return nil, &BuildError{Symbol: symbol}
		}
		seen[symbol] = struct{}{}
		contract, err := api.RuntimeContract(symbol)
		if err != nil {
			return nil, err
		}
		var statement tsgo.Statement
		switch symbol {
		case api.RuntimeStringMax:
			statement = orderedString(
				factory,
				contract.ExportedName(),
				tsgo.BinaryOperatorGreaterThanEqualsToken,
			)
		case api.RuntimeStringMin:
			statement = orderedString(
				factory,
				contract.ExportedName(),
				tsgo.BinaryOperatorLessThanEqualsToken,
			)
		case api.RuntimeStringEncodeRune:
			statement = encodeRune(factory, contract.ExportedName())
		case api.RuntimeStringDecodeRune:
			statement = decodeRune(factory, contract.ExportedName())
		default:
			return nil, &BuildError{Symbol: symbol}
		}
		statements = append(statements, statement)
	}
	return statements, nil
}

func orderedString(
	factory tsgo.Factory,
	exportedName string,
	operator tsgo.BinaryOperator,
) tsgo.FunctionDeclaration {
	left := factory.Identifier("left")
	right := factory.Identifier("right")
	targetType := stringValueType(factory)
	return factory.FunctionDeclaration(
		[]tsgo.ModifierLike{factory.ExportKeyword()},
		nil,
		factory.Identifier(exportedName),
		nil,
		[]tsgo.ParameterDeclaration{
			parameter(factory, left, targetType, false),
			parameter(factory, right, targetType, false),
		},
		targetType,
		factory.Block([]tsgo.Statement{
			factory.ReturnStatement(factory.ConditionalExpression(
				binary(factory, methodCall(factory, left, "text", nil), operator, methodCall(factory, right, "text", nil)),
				factory.QuestionToken(),
				left,
				factory.ColonToken(),
				right,
			)),
		}, true),
	)
}

func stringValueType(factory tsgo.Factory) tsgo.TypeReferenceNode {
	return factory.TypeReferenceNode(factory.Identifier("GoString"), nil)
}
func parameter(
	factory tsgo.Factory,
	name tsgo.Identifier,
	targetType tsgo.TypeNode,
	optional bool,
) tsgo.ParameterDeclaration {
	var question tsgo.QuestionToken
	if optional {
		question = factory.QuestionToken()
	}
	return factory.ParameterDeclaration(nil, nil, name, question, targetType, nil)
}

func stringType(factory tsgo.Factory) tsgo.KeywordTypeNode {
	return factory.KeywordTypeNode(tsgo.KeywordTypeSyntaxKindStringKeyword)
}

func numberType(factory tsgo.Factory) tsgo.KeywordTypeNode {
	return factory.KeywordTypeNode(tsgo.KeywordTypeSyntaxKindNumberKeyword)
}

func indexType(factory tsgo.Factory) tsgo.UnionTypeNode {
	return factory.UnionTypeNode([]tsgo.TypeNode{
		numberType(factory),
		factory.KeywordTypeNode(tsgo.KeywordTypeSyntaxKindBigIntKeyword),
	})
}

func length(
	factory tsgo.Factory,
	value tsgo.Expression,
) tsgo.PropertyAccessExpression {
	return factory.PropertyAccessExpression(
		value,
		nil,
		factory.Identifier("length"),
		tsgo.NodeFlagsNone,
	)
}

func methodCall(
	factory tsgo.Factory,
	receiver tsgo.Expression,
	name string,
	arguments []tsgo.Expression,
) tsgo.CallExpression {
	return factory.CallExpression(
		factory.PropertyAccessExpression(
			receiver,
			nil,
			factory.Identifier(name),
			tsgo.NodeFlagsNone,
		),
		nil,
		nil,
		arguments,
		tsgo.NodeFlagsNone,
	)
}

func numeric(factory tsgo.Factory, value string) tsgo.NumericLiteral {
	return factory.NumericLiteral(value, tsgo.TokenFlagsNone)
}

func or(
	factory tsgo.Factory,
	left tsgo.Expression,
	right tsgo.Expression,
) tsgo.BinaryExpression {
	return binary(factory, left, tsgo.BinaryOperatorBarBarToken, right)
}

func lessThan(
	factory tsgo.Factory,
	left tsgo.Expression,
	right tsgo.Expression,
) tsgo.BinaryExpression {
	return binary(factory, left, tsgo.BinaryOperatorLessThanToken, right)
}

func greaterThan(
	factory tsgo.Factory,
	left tsgo.Expression,
	right tsgo.Expression,
) tsgo.BinaryExpression {
	return binary(factory, left, tsgo.BinaryOperatorGreaterThanToken, right)
}

func greaterThanOrEqual(
	factory tsgo.Factory,
	left tsgo.Expression,
	right tsgo.Expression,
) tsgo.BinaryExpression {
	return binary(factory, left, tsgo.BinaryOperatorGreaterThanEqualsToken, right)
}

func binary(
	factory tsgo.Factory,
	left tsgo.Expression,
	operator tsgo.BinaryOperator,
	right tsgo.Expression,
) tsgo.BinaryExpression {
	return factory.BinaryExpression(
		nil,
		left,
		nil,
		factory.BinaryOperatorToken(operator),
		right,
	)
}

type BuildError struct {
	Symbol api.RuntimeSymbol
}

func (e *BuildError) Error() string {
	return fmt.Sprintf("build string runtime symbol %d: unsupported symbol", e.Symbol)
}

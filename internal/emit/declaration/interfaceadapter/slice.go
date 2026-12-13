package interfaceadapter

import (
	"go/types"

	"github.com/tsoniclang/gotots/internal/emit/api"
	interfacecontract "github.com/tsoniclang/gotots/internal/emit/runtime/interfacevalue/contract"
	runtimeslice "github.com/tsoniclang/gotots/internal/emit/runtime/slice"
	slicevalue "github.com/tsoniclang/gotots/internal/emit/value/slice"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

func sliceMethods(context api.Context, sourceType, element types.Type) ([]tsgo.ClassElement, []api.RootRequest, error) {
	factory := context.Factory()
	value, err := slicevalue.Project(context, sourceType, api.DirectExpression(payload(factory, factory.ThisExpression())))
	if err != nil {
		return nil, nil, err
	}
	indexType := factory.KeywordTypeNode(tsgo.KeywordTypeSyntaxKindNumberKeyword)
	length := factory.PropertyAccessExpression(value.Value(), nil, factory.Identifier(runtimeslice.MemberName(runtimeslice.MemberLength)), tsgo.NodeFlagsNone)
	swap, requests, err := slicevalue.Swap(context, element, value, factory.Identifier("left"), factory.Identifier("right"))
	if err != nil {
		return nil, nil, err
	}
	return []tsgo.ClassElement{
		factory.MethodDeclaration([]tsgo.ModifierLike{factory.OverrideKeyword()}, nil, factory.Identifier(interfacecontract.SliceLengthMember), nil, nil, nil, indexType,
			factory.Block(append(value.Before(), factory.ReturnStatement(length)), true)),
		factory.MethodDeclaration([]tsgo.ModifierLike{factory.OverrideKeyword()}, nil, factory.Identifier(interfacecontract.SliceSwapMember), nil, nil,
			[]tsgo.ParameterDeclaration{operationParameter(factory, "left", indexType), operationParameter(factory, "right", indexType)},
			factory.KeywordTypeNode(tsgo.KeywordTypeSyntaxKindVoidKeyword), factory.Block(swap, true)),
	}, requests, nil
}

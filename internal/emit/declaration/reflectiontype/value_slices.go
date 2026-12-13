package reflectiontype

import (
	"go/types"

	"github.com/tsoniclang/gotots/internal/emit/api"
	runtimeslice "github.com/tsoniclang/gotots/internal/emit/runtime/slice"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

func indexedValueProperties(
	context api.Context,
	names api.ReflectionNames,
	reflectionType *types.TypeName,
	sourceType types.Type,
	elementType types.Type,
	role api.Role,
	scaffold *locationScaffold,
) ([]tsgo.ObjectLiteralElementLike, error) {
	factory := scaffold.factory
	payload, payloadRequests, err := projectedScalarPayload(
		context,
		sourceType,
		boxPayload(factory),
	)
	if err != nil {
		return nil, err
	}
	scaffold.requests = append(scaffold.requests, payloadRequests...)
	scaffold.payload = payload
	var wrapFailure error
	wrapSlice := func(raw tsgo.Expression) tsgo.Expression {
		wrapped, requests, wrapErr := constructedScalarValue(
			context,
			sourceType,
			raw,
		)
		if wrapErr != nil {
			if wrapFailure == nil {
				wrapFailure = wrapErr
			}
			return raw
		}
		scaffold.requests = append(scaffold.requests, requests...)
		return wrapped
	}
	provider, ok := context.ProviderScalarABI()
	if !ok {
		return nil, &api.GeneratedArtifactShapeError{
			Artifact: sourceType.String(),
			Reason:   "reflection value provider scalar ABI is absent",
		}
	}
	carrier, err := api.IntegerCarrierRepresentation(
		api.PrimitiveInt64,
		provider,
	)
	if err != nil {
		return nil, err
	}
	indexType, err := context.Names().ProviderPrimitive(api.PrimitiveInt64)
	if err != nil {
		return nil, err
	}
	indexed, err := newReflectionIndexedElement(
		context,
		names,
		reflectionType,
		elementType,
		role,
		scaffold,
	)
	if err != nil {
		return nil, err
	}
	scaffold.requests = append(scaffold.requests, indexType.Requests()...)
	capacity := "capacity"
	if role == api.RoleArrayElement {
		capacity = "length"
	}

	properties := []tsgo.ObjectLiteralElementLike{
		expressionProperty(factory, "len", sliceExtentCallback(
			scaffold,
			"length",
			carrier,
			indexType,
			"Value.Len",
		)),
		expressionProperty(factory, "cap", sliceExtentCallback(
			scaffold,
			capacity,
			carrier,
			indexType,
			"Value.Cap",
		)),
	}
	index, err := indexed.indexOperation(context, names, indexType, scaffold)
	if err != nil {
		return nil, err
	}
	properties = append(properties, expressionProperty(factory, "index", index))
	zero, err := indexedZeroOperation(context, sourceType, scaffold)
	if err != nil {
		return nil, err
	}
	properties = append(properties, expressionProperty(factory, "zero", zero))
	if role == api.RoleArrayElement {
		clone, err := arrayCloneOperation(context, sourceType, scaffold)
		if err != nil {
			return nil, err
		}
		return append(properties, expressionProperty(factory, "cloned", clone)), nil
	}

	runtimeSlice, err := context.Names().Runtime(api.RuntimeSlice, api.ImportPhaseValue)
	if err != nil {
		return nil, err
	}
	elementZero, err := context.ContainerStorage().ContainerStorageZero(context.WithRole(role), nil, elementType)
	if err != nil {
		return nil, err
	}
	scaffold.requests = append(scaffold.requests, runtimeSlice.Requests()...)
	scaffold.requests = append(scaffold.requests, elementZero.Requests()...)
	element := reflectionSliceElement{
		reflectionIndexedElement: indexed,
		zero:                     elementZero,
		structural:               context.Values().RequiresStructuralCopy(context, elementType),
	}
	properties = append(properties, runtimeNilCallback(scaffold))
	appendOperation, err := element.appendOperation(
		context,
		runtimeSlice,
		wrapSlice,
		scaffold,
	)
	if err != nil {
		return nil, err
	}
	properties = append(
		properties,
		expressionProperty(factory, "append", appendOperation),
	)
	makeSlice, err := element.makeOperation(
		context,
		indexType,
		runtimeSlice,
		wrapSlice,
		scaffold,
	)
	if err != nil {
		return nil, err
	}
	properties = append(
		properties,
		expressionProperty(factory, "makeSlice", makeSlice),
	)
	properties = append(properties, expressionProperty(
		factory,
		"resliced",
		sliceResliceOperation(indexType, wrapSlice, scaffold),
	))
	grown, err := element.growOperation(
		context,
		indexType,
		runtimeSlice,
		wrapSlice,
		scaffold,
	)
	if err != nil {
		return nil, err
	}
	properties = append(properties, expressionProperty(factory, "grown", grown))
	if basic, basicOK := types.Unalias(elementType).(*types.Basic); basicOK && basic.Kind() == types.Uint8 {
		byteProperties, byteErr := sliceByteOperations(
			context,
			runtimeSlice,
			wrapSlice,
			scaffold,
		)
		if byteErr != nil {
			return nil, byteErr
		}
		properties = append(properties, byteProperties...)
	}
	if wrapFailure != nil {
		return nil, wrapFailure
	}
	return properties, nil
}

func sliceResliceOperation(
	indexType api.NameReference,
	wrapSlice func(tsgo.Expression) tsgo.Expression,
	scaffold *locationScaffold,
) tsgo.ArrowFunction {
	factory := scaffold.factory
	resliced := factory.CallExpression(
		factory.PropertyAccessExpression(
			scaffoldPayload(scaffold),
			nil,
			factory.Identifier(runtimeslice.MemberName(runtimeslice.MemberSlice)),
			tsgo.NodeFlagsNone,
		),
		nil,
		nil,
		[]tsgo.Expression{
			factory.NumericLiteral("0", tsgo.TokenFlagsNone),
			factory.Identifier("length"),
			factory.NullLiteral(),
		},
		tsgo.NodeFlagsNone,
	)
	return factory.ArrowFunction(
		nil,
		nil,
		[]tsgo.ParameterDeclaration{
			boxParameter(scaffold),
			factory.ParameterDeclaration(
				nil,
				nil,
				factory.Identifier("length"),
				nil,
				factory.TypeReferenceNode(indexType.EntityName(factory), nil),
				nil,
			),
		},
		nil,
		factory.EqualsGreaterThanToken(),
		factory.ParenthesizedExpression(guardedProjection(
			scaffold,
			"Value.SetLen",
			factory.NewExpression(
				scaffold.adapter.Expression(factory),
				nil,
				[]tsgo.Expression{wrapSlice(resliced)},
			),
		)),
	)
}

func arrayCloneOperation(
	context api.Context,
	sourceType types.Type,
	scaffold *locationScaffold,
) (tsgo.ArrowFunction, error) {
	factory := scaffold.factory
	copy, err := context.Values().Transfer(
		context.WithRole(api.RoleDefinedValue),
		nil,
		sourceType,
		sourceType,
		api.ValueTransferCopy,
		api.DirectExpression(boxPayload(factory)),
	)
	if err != nil {
		return nil, err
	}
	scaffold.requests = append(scaffold.requests, copy.Requests()...)
	statements := []tsgo.Statement{foreignBoxGuardStatement(scaffold, "Value.Interface")}
	statements = append(statements, copy.Before()...)
	statements = append(statements, factory.ReturnStatement(factory.NewExpression(
		scaffold.adapter.Expression(factory),
		nil,
		[]tsgo.Expression{copy.Value()},
	)))
	return factory.ArrowFunction(
		nil, nil, []tsgo.ParameterDeclaration{boxParameter(scaffold)},
		factory.TypeReferenceNode(scaffold.boxType.EntityName(factory), nil),
		factory.EqualsGreaterThanToken(), factory.Block(statements, true),
	), nil
}

func indexedZeroOperation(
	context api.Context,
	sourceType types.Type,
	scaffold *locationScaffold,
) (tsgo.ArrowFunction, error) {
	zero, err := context.Values().Zero(
		context.WithRole(api.RoleDefinedValue),
		nil,
		sourceType,
	)
	if err != nil {
		return nil, err
	}
	scaffold.requests = append(scaffold.requests, zero.Requests()...)
	statements := append([]tsgo.Statement(nil), zero.Before()...)
	statements = append(statements, scaffold.factory.ReturnStatement(
		scaffold.factory.NewExpression(
			scaffold.adapter.Expression(scaffold.factory),
			nil,
			[]tsgo.Expression{zero.Value()},
		),
	))
	return scaffold.factory.ArrowFunction(
		nil,
		nil,
		nil,
		scaffold.factory.TypeReferenceNode(
			scaffold.boxType.EntityName(scaffold.factory),
			nil,
		),
		scaffold.factory.EqualsGreaterThanToken(),
		scaffold.factory.Block(statements, true),
	), nil
}

func sliceByteOperations(
	context api.Context,
	runtimeSlice api.NameReference,
	wrapSlice func(tsgo.Expression) tsgo.Expression,
	scaffold *locationScaffold,
) ([]tsgo.ObjectLiteralElementLike, error) {
	factory := scaffold.factory
	providerByte, err := context.Names().ProviderPrimitive(api.PrimitiveUint8)
	if err != nil {
		return nil, err
	}
	scaffold.requests = append(scaffold.requests, providerByte.Requests()...)
	byteSliceType := factory.TypeReferenceNode(
		runtimeSlice.EntityName(factory),
		[]tsgo.TypeNode{factory.TypeReferenceNode(
			providerByte.EntityName(factory),
			nil,
		)},
	)
	bytes := factory.ArrowFunction(
		nil,
		nil,
		[]tsgo.ParameterDeclaration{boxParameter(scaffold)},
		byteSliceType,
		factory.EqualsGreaterThanToken(),
		factory.ParenthesizedExpression(guardedProjection(
			scaffold,
			"Value.Bytes",
			scaffoldPayload(scaffold),
		)),
	)
	boxBytes := factory.ArrowFunction(
		nil,
		nil,
		[]tsgo.ParameterDeclaration{factory.ParameterDeclaration(
			nil,
			nil,
			factory.Identifier("value"),
			nil,
			byteSliceType,
			nil,
		)},
		factory.TypeReferenceNode(scaffold.boxType.EntityName(factory), nil),
		factory.EqualsGreaterThanToken(),
		factory.NewExpression(
			scaffold.adapter.Expression(factory),
			nil,
			[]tsgo.Expression{wrapSlice(factory.Identifier("value"))},
		),
	)
	return []tsgo.ObjectLiteralElementLike{
		expressionProperty(factory, "bytes", bytes),
		expressionProperty(factory, "boxBytes", boxBytes),
	}, nil
}

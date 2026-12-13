package reflectiontype

import (
	"go/types"

	"github.com/tsoniclang/gotots/internal/contracts/tsoniccore"
	"github.com/tsoniclang/gotots/internal/emit/api"
	pointervalue "github.com/tsoniclang/gotots/internal/emit/value/pointer"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

func pointerValueOperationsStatement(
	context api.Context,
	children api.ChildEmitter,
	names api.ReflectionNames,
	operations api.NameReference,
	reflectionType *types.TypeName,
	descriptorType api.NameReference,
	sourceType types.Type,
	descriptorName string,
	pointerType *types.Pointer,
) (tsgo.Statement, []api.RootRequest, bool, error) {
	factory := context.Factory()
	adapter, err := names.ReflectionInterfaceAdapter(sourceType)
	if err != nil {
		return nil, nil, false, err
	}
	scaffold := &locationScaffold{
		factory:        factory,
		adapter:        adapter,
		descriptorType: descriptorType,
	}
	properties := make([]tsgo.ObjectLiteralElementLike, 0, 2)
	pointee := pointerType.Elem()
	var element tsgo.Expression
	var elementErr error
	if _, isInterface := types.Unalias(pointee).Underlying().(*types.Interface); isInterface {
		element, elementErr = pointerInterfaceElementOperations(
			context,
			names,
			reflectionType,
			pointee,
			scaffold,
		)
	} else {
		element, elementErr = pointerStoredElementOperations(
			context,
			names,
			reflectionType,
			pointee,
			scaffold,
		)
	}
	if elementErr != nil {
		return nil, nil, false, elementErr
	}
	properties = append(
		properties,
		expressionProperty(factory, "element", element),
	)
	if names.ReflectionRawPointerDemanded() {
		raw, rawRequests, rawErr := pointerRawOperation(context, children, pointee)
		if rawErr != nil {
			return nil, nil, false, rawErr
		}
		if raw != nil {
			properties = append(properties, expressionProperty(factory, "unsafePointer", raw))
			scaffold.requests = append(scaffold.requests, rawRequests...)
		}
	}
	constructible, err := pointerElementConstructible(context, names, pointee)
	if err != nil {
		return nil, nil, false, err
	}
	if constructible {
		zero, err := context.Values().Zero(context.WithRole(api.RoleCallArgument), nil, pointee)
		if err != nil {
			return nil, nil, false, err
		}
		fresh, err := pointervalue.Allocate(context, children, nil, pointee, zero)
		if err != nil {
			return nil, nil, false, err
		}
		scaffold.requests = append(scaffold.requests, fresh.Requests()...)
		properties = append(properties, expressionProperty(factory, "newPointer", addressCallback(factory, nil, fresh)))
	}
	statement := factory.ExpressionStatement(factory.CallExpression(
		factory.PropertyAccessExpression(
			operations.Expression(factory),
			nil,
			factory.Identifier("$registerPointer"),
			tsgo.NodeFlagsNone,
		),
		nil,
		nil,
		[]tsgo.Expression{
			factory.Identifier(descriptorName),
			factory.ArrowFunction(
				nil,
				nil,
				nil,
				nil,
				factory.EqualsGreaterThanToken(),
				factory.ParenthesizedExpression(adapter.Expression(factory)),
			),
			factory.ArrowFunction(
				nil,
				nil,
				[]tsgo.ParameterDeclaration{untypedParameter(factory, "elements")},
				nil,
				factory.EqualsGreaterThanToken(),
				factory.ParenthesizedExpression(
					factory.ObjectLiteralExpression(properties, true),
				),
			),
		},
		tsgo.NodeFlagsNone,
	))
	return statement, api.CombineRequests(
		operations.Requests(),
		adapter.Requests(),
		scaffold.requests,
	), true, nil
}

func pointerElementConstructible(context api.Context, names api.ReflectionNames, pointee types.Type) (bool, error) {
	named, ok := types.Unalias(pointee).(*types.Named)
	if !ok {
		return true, nil
	}
	if _, structure := named.Underlying().(*types.Struct); !structure {
		return true, nil
	}
	provider, err := names.ProviderOwnedDeclaration(named.Obj())
	if err != nil || !provider {
		return !provider, err
	}
	return context.Names().ProviderNamedStructOperationSelected(named.Obj(), api.NamedStructOperationZero)
}

func pointerStoredElementOperations(
	context api.Context,
	names api.ReflectionNames,
	reflectionType *types.TypeName,
	pointee types.Type,
	scaffold *locationScaffold,
) (tsgo.Expression, error) {
	factory := scaffold.factory
	elemAdapter, err := context.Names().InterfaceAdapter(pointee, nil)
	if err != nil {
		return nil, err
	}
	descriptor, err := names.ReflectionValueType(pointee, reflectionType)
	if err != nil {
		return nil, err
	}
	loadPointer, err := context.Names().TsonicCore(tsoniccore.SymbolLoadPointer)
	if err != nil {
		return nil, err
	}
	storePointer, err := context.Names().TsonicCore(tsoniccore.SymbolStorePointer)
	if err != nil {
		return nil, err
	}
	scaffold.requests = append(scaffold.requests, elemAdapter.Requests()...)
	scaffold.requests = append(scaffold.requests, descriptor.Requests()...)
	scaffold.requests = append(scaffold.requests, loadPointer.Requests()...)
	scaffold.requests = append(scaffold.requests, storePointer.Requests()...)
	value, err := context.Values().Transfer(
		context.WithRole(api.RoleStructCopyField),
		nil,
		pointee,
		pointee,
		api.ValueTransferCopy,
		api.DirectExpression(factory.Identifier("value")),
	)
	if err != nil {
		return nil, err
	}
	scaffold.requests = append(scaffold.requests, value.Requests()...)
	setStatements := append([]tsgo.Statement(nil), value.Before()...)
	setStatements = append(setStatements, factory.ExpressionStatement(
		factory.CallExpression(
			storePointer.Expression(factory),
			nil,
			nil,
			[]tsgo.Expression{
				factory.Identifier("pointer"),
				value.Value(),
			},
			tsgo.NodeFlagsNone,
		),
	))
	return pointerElementBuilderCall(factory, "value", []tsgo.Expression{
		arrow(factory, scaffold.descriptorType, descriptor.Expression(factory)),
		factory.ArrowFunction(
			nil,
			nil,
			nil,
			nil,
			factory.EqualsGreaterThanToken(),
			factory.ParenthesizedExpression(elemAdapter.Expression(factory)),
		),
		factory.ArrowFunction(
			nil,
			nil,
			[]tsgo.ParameterDeclaration{untypedParameter(factory, "pointer")},
			nil,
			factory.EqualsGreaterThanToken(),
			factory.ParenthesizedExpression(factory.CallExpression(
				loadPointer.Expression(factory),
				nil,
				nil,
				[]tsgo.Expression{factory.Identifier("pointer")},
				tsgo.NodeFlagsNone,
			)),
		),
		factory.ArrowFunction(
			nil,
			nil,
			[]tsgo.ParameterDeclaration{
				untypedParameter(factory, "pointer"),
				untypedParameter(factory, "value"),
			},
			nil,
			factory.EqualsGreaterThanToken(),
			factory.Block(setStatements, true),
		),
	}), nil
}

func pointerInterfaceElementOperations(
	context api.Context,
	names api.ReflectionNames,
	reflectionType *types.TypeName,
	pointee types.Type,
	scaffold *locationScaffold,
) (tsgo.Expression, error) {
	factory := scaffold.factory
	descriptor, err := names.ReflectionValueType(pointee, reflectionType)
	if err != nil {
		return nil, err
	}
	loadPointer, err := context.Names().TsonicCore(tsoniccore.SymbolLoadPointer)
	if err != nil {
		return nil, err
	}
	storePointer, err := context.Names().TsonicCore(tsoniccore.SymbolStorePointer)
	if err != nil {
		return nil, err
	}
	panicReference, err := context.Names().Runtime(
		api.RuntimePanic,
		api.ImportPhaseValue,
	)
	if err != nil {
		return nil, err
	}
	scaffold.panicRef = panicReference
	admitted, admissionRequests, err := admittedInterfaceValue(
		context,
		pointee,
		factory.Identifier("value"),
		"Value.Set",
		scaffold,
	)
	if err != nil {
		return nil, err
	}
	scaffold.requests = api.CombineRequests(
		scaffold.requests,
		panicReference.Requests(),
		descriptor.Requests(),
		loadPointer.Requests(),
		storePointer.Requests(),
		admissionRequests,
	)
	set := factory.Block([]tsgo.Statement{factory.ExpressionStatement(
		factory.CallExpression(
			storePointer.Expression(factory),
			nil,
			nil,
			[]tsgo.Expression{
				factory.Identifier("pointer"),
				factory.Identifier("value"),
			},
			tsgo.NodeFlagsNone,
		),
	)}, true)
	return pointerElementBuilderCall(factory, "interfaceValue", []tsgo.Expression{
		arrow(factory, scaffold.descriptorType, descriptor.Expression(factory)),
		factory.ArrowFunction(
			nil,
			nil,
			[]tsgo.ParameterDeclaration{untypedParameter(factory, "value")},
			nil,
			factory.EqualsGreaterThanToken(),
			factory.ParenthesizedExpression(admitted),
		),
		factory.ArrowFunction(
			nil,
			nil,
			[]tsgo.ParameterDeclaration{untypedParameter(factory, "pointer")},
			nil,
			factory.EqualsGreaterThanToken(),
			factory.ParenthesizedExpression(factory.CallExpression(
				loadPointer.Expression(factory),
				nil,
				nil,
				[]tsgo.Expression{factory.Identifier("pointer")},
				tsgo.NodeFlagsNone,
			)),
		),
		factory.ArrowFunction(
			nil,
			nil,
			[]tsgo.ParameterDeclaration{
				untypedParameter(factory, "pointer"),
				untypedParameter(factory, "value"),
			},
			nil,
			factory.EqualsGreaterThanToken(),
			set,
		),
	}), nil
}

func pointerElementBuilderCall(
	factory tsgo.Factory,
	member string,
	arguments []tsgo.Expression,
) tsgo.Expression {
	return factory.CallExpression(
		factory.PropertyAccessExpression(
			factory.Identifier("elements"),
			nil,
			factory.Identifier(member),
			tsgo.NodeFlagsNone,
		),
		nil,
		nil,
		arguments,
		tsgo.NodeFlagsNone,
	)
}

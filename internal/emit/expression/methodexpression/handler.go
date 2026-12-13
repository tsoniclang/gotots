package methodexpression

import (
	"go/ast"
	"go/types"

	"github.com/tsoniclang/gotots/internal/emit/api"
	"github.com/tsoniclang/gotots/internal/emit/callable"
	"github.com/tsoniclang/gotots/internal/emit/deferredregistry"
	"github.com/tsoniclang/gotots/internal/emit/expression/call/interfaceoperation"
	genericinstance "github.com/tsoniclang/gotots/internal/emit/generic/instance"
	"github.com/tsoniclang/gotots/internal/emit/methodcall"
	selectionvalue "github.com/tsoniclang/gotots/internal/emit/selection"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

func Emit(
	context api.Context,
	children api.ChildEmitter,
	source *ast.SelectorExpr,
	operand ast.Expr,
	selected *types.Selection,
) (api.ExpressionEmission, error) {
	if selected == nil || selected.Kind() != types.MethodExpr {
		return api.ExpressionEmission{},
			api.Unsupported(context, api.CategoryExpression, source)
	}
	if dispatch, dynamic := selectionvalue.InterfaceDispatch(context, selected); dynamic {
		return emitInterface(context, children, source, selected, dispatch)
	}
	method, direct := selectionvalue.DirectMethodExpression(
		context,
		source,
		selected,
	)
	signature, ok := context.TypesInfo().TypeOf(operand).(*types.Signature)
	if !ok ||
		signature.Params().Len() == 0 ||
		!types.Identical(
			signature.Params().At(0).Type(),
			selected.Recv(),
		) {
		return api.ExpressionEmission{},
			api.Unsupported(context, api.CategoryExpression, source)
	}
	targetSignatureSource, err := genericinstance.ConcreteCallableSignature(signature)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	targetSignature, err := callable.EmitABIAdapter(
		context,
		children,
		source,
		targetSignatureSource,
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	if direct && len(api.GenericDeclarationParameters(method.Origin())) == 0 {
		methodTarget, targetErr := context.Names().MethodTarget(method)
		if targetErr != nil {
			return api.ExpressionEmission{}, targetErr
		}
		if methodTarget.Kind() == api.MethodTargetSourceFunction {
			reference, referenceErr := context.Names().Reference(method)
			if referenceErr != nil {
				return api.ExpressionEmission{}, referenceErr
			}
			return api.DirectExpression(
				reference.Expression(context.Factory()),
				api.CombineRequests(
					methodTarget.Requests(),
					reference.Requests(),
				)...,
			), nil
		}
	}
	parameters := targetSignature.ParameterReferences(context.Factory())
	receiver, method, err := selectionvalue.MethodExpressionReceiver(
		context,
		children,
		source,
		selected,
		api.DirectExpression(parameters[0]),
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	methodSignature, methodArguments, ok := genericinstance.MethodEvidence(context.TypesInfo(), source, method)
	if !ok {
		return api.ExpressionEmission{}, api.Unsupported(context, api.CategoryExpression, source)
	}
	invocation, err := methodcall.Resolve(
		context,
		children,
		source,
		method,
		methodSignature,
		methodArguments,
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	sourceArguments := parameters[1:]
	call, err := invocation.Invoke(
		context,
		children,
		receiver.Value(),
		sourceArguments,
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	call, err = api.NewExpressionEmission(
		append(receiver.Before(), call.Before()...),
		call.Value(),
		api.CombineRequests(receiver.Requests(), call.Requests()),
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	call, err = invocation.FromProviderResults(context, children, call)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	recoveryObservation, err := context.ObserveRecoveryCallable(
		invocation.Facet(),
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	ordinary := context.Factory().ArrowFunction(
		nil,
		nil,
		targetSignature.Parameters(),
		targetSignature.Result(),
		context.Factory().EqualsGreaterThanToken(),
		methodExpressionBody(context, targetSignatureSource, call),
	)
	if !recoveryObservation.Recovery() {
		return api.DirectExpression(
			ordinary,
			api.CombineRequests(
				targetSignature.Requests(),
				call.Requests(),
				recoveryObservation.Requests(),
			)...,
		), nil
	}
	recovery, recoveryRequests, err :=
		callable.RecoveryAuthorityParameter(context)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	deferredCall, err := invocation.InvokeDeferred(
		context,
		children,
		source,
		receiver.Value(),
		sourceArguments,
		context.Factory().Identifier(callable.RecoveryAuthorityName),
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	deferredCall, err = api.NewExpressionEmission(
		append(receiver.Before(), deferredCall.Before()...),
		deferredCall.Value(),
		api.CombineRequests(receiver.Requests(), deferredCall.Requests()),
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	deferredCall, err = invocation.FromProviderResults(
		context,
		children,
		deferredCall,
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	registry, err := deferredregistry.Reference(
		context,
		source,
		targetSignatureSource,
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	deferred := context.Factory().ArrowFunction(
		nil,
		nil,
		append(
			[]tsgo.ParameterDeclaration{recovery},
			targetSignature.Parameters()...,
		),
		targetSignature.Result(),
		context.Factory().EqualsGreaterThanToken(),
		methodExpressionBody(context, targetSignatureSource, deferredCall),
	)
	target := api.DirectExpression(
		context.Factory().CallExpression(
			context.Factory().PropertyAccessExpression(
				registry.Expression(context.Factory()),
				nil,
				context.Factory().Identifier(
					api.DeferredRegistryRegisterName,
				),
				tsgo.NodeFlagsNone,
			),
			nil,
			nil,
			[]tsgo.Expression{ordinary, deferred},
			tsgo.NodeFlagsNone,
		),
		api.CombineRequests(
			targetSignature.Requests(),
			call.Requests(),
			deferredCall.Requests(),
			recoveryRequests,
			registry.Requests(),
			recoveryObservation.Requests(),
		)...,
	)
	return target, nil
}

func methodExpressionBody(
	context api.Context,
	signature *types.Signature,
	call api.ExpressionEmission,
) tsgo.ConciseBody {
	statements := call.Before()
	if signature.Results().Len() == 0 {
		statements = append(
			statements,
			context.Factory().ExpressionStatement(call.Value()),
		)
	} else {
		statements = append(
			statements,
			context.Factory().ReturnStatement(call.Value()),
		)
	}
	return context.Factory().Block(statements, true)
}

func emitInterface(
	context api.Context,
	children api.ChildEmitter,
	source *ast.SelectorExpr,
	selected *types.Selection,
	dispatch types.Type,
) (api.ExpressionEmission, error) {
	signature, ok := selected.Type().(*types.Signature)
	if !ok ||
		!callable.Supports(signature) ||
		signature.Params().Len() == 0 ||
		!types.Identical(
			signature.Params().At(0).Type(),
			selected.Recv(),
		) {
		return api.ExpressionEmission{},
			api.Unsupported(context, api.CategoryExpression, source)
	}
	target, err := callable.EmitABIAdapter(
		context,
		children,
		source,
		signature,
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	arguments := target.ParameterReferences(context.Factory())
	method, ok := selected.Obj().(*types.Func)
	if !ok {
		return api.ExpressionEmission{},
			api.Unsupported(context, api.CategoryExpression, source)
	}
	projected, _, err := selectionvalue.MethodExpressionReceiver(
		context, children, source, selected, api.DirectExpression(arguments[0]),
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	call, err := interfaceoperation.Apply(context, children, source, dispatch, projected, method, arguments[1:], nil, nil)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	methodSignature, ok := method.Type().(*types.Signature)
	if !ok || methodSignature.Recv() == nil {
		return api.ExpressionEmission{},
			api.Unsupported(context, api.CategoryExpression, source)
	}
	valueSignature := types.NewSignatureType(
		nil,
		nil,
		nil,
		methodSignature.Params(),
		methodSignature.Results(),
		methodSignature.Variadic(),
	)
	recovery, recoveryRequests, err :=
		callable.RecoveryAuthorityParameter(context)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	deferredCall, err := interfaceoperation.ApplyDeferred(
		context,
		children,
		source,
		dispatch,
		projected,
		method,
		valueSignature,
		arguments[1:],
		context.Factory().Identifier(callable.RecoveryAuthorityName),
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	ordinary := context.Factory().ArrowFunction(
		nil,
		nil,
		target.Parameters(),
		target.Result(),
		context.Factory().EqualsGreaterThanToken(),
		methodExpressionBody(context, signature, call),
	)
	deferred := context.Factory().ArrowFunction(
		nil,
		nil,
		append(
			[]tsgo.ParameterDeclaration{recovery},
			target.Parameters()...,
		),
		target.Result(),
		context.Factory().EqualsGreaterThanToken(),
		methodExpressionBody(context, signature, deferredCall),
	)
	registry, err := deferredregistry.Reference(context, source, signature)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	return api.DirectExpression(
		context.Factory().CallExpression(
			context.Factory().PropertyAccessExpression(
				registry.Expression(context.Factory()),
				nil,
				context.Factory().Identifier(
					api.DeferredRegistryRegisterName,
				),
				tsgo.NodeFlagsNone,
			),
			nil,
			nil,
			[]tsgo.Expression{ordinary, deferred},
			tsgo.NodeFlagsNone,
		),
		api.CombineRequests(
			target.Requests(),
			call.Requests(),
			deferredCall.Requests(),
			recoveryRequests,
			registry.Requests(),
		)...,
	), nil
}

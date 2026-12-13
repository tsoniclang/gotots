package call

import (
	"go/ast"
	"go/types"

	"github.com/tsoniclang/gotots/internal/emit/api"
	selectionvalue "github.com/tsoniclang/gotots/internal/emit/selection"
	providerboundary "github.com/tsoniclang/gotots/internal/emit/value/providerboundary"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

func emitProviderProfileFunction(
	context api.Context,
	children api.ChildEmitter,
	source *ast.CallExpr,
	owner *types.Func,
	signature *types.Signature,
	discarded bool,
	detached bool,
) (api.ExpressionEmission, bool, []api.RootRequest, error) {
	selection, selected, err := providerboundary.ResolveCallableProfile(
		context,
		owner,
		signature,
	)
	if err != nil {
		return api.ExpressionEmission{}, false, nil, err
	}
	if !selected {
		return api.ExpressionEmission{}, false, selection.Requests(), nil
	}
	arguments, before, requests, err := emitArguments(
		context,
		children,
		source,
		signature,
		true,
	)
	if err != nil {
		return api.ExpressionEmission{}, true, nil, err
	}
	arguments, providerBefore, providerRequests, err :=
		providerboundary.ToProviderProfileArguments(
			context,
			children,
			signature.Params(),
			selection,
			arguments,
		)
	if err != nil {
		return api.ExpressionEmission{}, true, nil, err
	}
	before = append(before, providerBefore...)
	requests = api.CombineRequests(requests, providerRequests)
	target, err := emitProviderProfileInvocation(
		context,
		children,
		source,
		signature,
		selection,
		arguments,
		before,
		requests,
		discarded,
		detached,
	)
	return target, true, nil, err
}

func emitProviderProfileMethod(
	context api.Context,
	children api.ChildEmitter,
	source *ast.CallExpr,
	selector *ast.SelectorExpr,
	method *types.Func,
	selection *types.Selection,
	signature *types.Signature,
	discarded bool,
	detached bool,
) (api.ExpressionEmission, bool, []api.RootRequest, error) {
	profile, selected, err := providerboundary.ResolveCallableProfile(
		context,
		method,
		signature,
	)
	if err != nil {
		return api.ExpressionEmission{}, false, nil, err
	}
	if !selected {
		return api.ExpressionEmission{}, false, profile.Requests(), nil
	}
	receiver, resolvedMethod, err := selectionvalue.DirectMethodReceiver(
		context,
		children,
		selector,
		selection,
	)
	if err != nil {
		return api.ExpressionEmission{}, true, nil, err
	}
	if resolvedMethod != method {
		return api.ExpressionEmission{}, true, nil,
			api.Unsupported(context, api.CategoryExpression, source)
	}
	arguments, argumentBefore, argumentRequests, err := emitArguments(
		context,
		children,
		source,
		signature,
		true,
	)
	if err != nil {
		return api.ExpressionEmission{}, true, nil, err
	}
	arguments, providerBefore, providerRequests, err :=
		providerboundary.ToProviderProfileArguments(
			context,
			children,
			signature.Params(),
			profile,
			arguments,
		)
	if err != nil {
		return api.ExpressionEmission{}, true, nil, err
	}
	before := receiver.Before()
	receiverValue := receiver.Value()
	var receiverRequests []api.RootRequest
	if len(argumentBefore) != 0 || len(providerBefore) != 0 || detached {
		receiverValue, receiverRequests, before, err = captureReceiver(
			context,
			receiver,
		)
		if err != nil {
			return api.ExpressionEmission{}, true, nil, err
		}
	}
	before = append(before, argumentBefore...)
	before = append(before, providerBefore...)
	arguments = append([]tsgo.Expression{receiverValue}, arguments...)
	target, err := emitProviderProfileInvocation(
		context,
		children,
		source,
		signature,
		profile,
		arguments,
		before,
		api.CombineRequests(
			receiver.Requests(),
			receiverRequests,
			argumentRequests,
			providerRequests,
		),
		discarded,
		detached,
	)
	return target, true, nil, err
}

func emitProviderProfileInvocation(
	context api.Context,
	children api.ChildEmitter,
	source *ast.CallExpr,
	signature *types.Signature,
	selection providerboundary.CallableProfileSelection,
	arguments []tsgo.Expression,
	before []tsgo.Statement,
	requests []api.RootRequest,
	discarded bool,
	detached bool,
) (api.ExpressionEmission, error) {
	reference := selection.Reference()
	profile := reference.Profile().Interfaces()
	profileContext := context
	if len(profile) != 0 {
		var err error
		profileContext, err = context.WithProviderProfile(profile)
		if err != nil {
			return api.ExpressionEmission{}, err
		}
	}
	typeArguments := make([]tsgo.TypeNode, 0, len(reference.CanonicalTypeArguments()))
	for _, sourceType := range reference.CanonicalTypeArguments() {
		represented, handled, err := providerboundary.EmitProfileInterfaceType(
			profileContext.WithRole(api.RoleCallTypeArgument),
			children,
			source,
			sourceType,
			true,
		)
		if err != nil {
			return api.ExpressionEmission{}, err
		}
		if !handled {
			return api.ExpressionEmission{}, &api.InvariantError{
				Role:   context.Role(),
				Reason: "provider callable-profile type argument is not certified",
			}
		}
		typeArguments = append(typeArguments, represented.Value())
		requests = append(requests, represented.Requests()...)
	}
	for _, object := range reference.CanonicalValues() {
		variable := object.Variable
		if variable == nil {
			argument := object.Adapter.Expression(context.Factory())
			if object.PointerFactory != nil {
				factory := context.Factory()
				parameter := factory.Identifier("$go$providerRecord")
				pointer, handled, err := providerboundary.FromProviderValue(
					context, children, nil, "", object.PointerFactory, api.DirectExpression(parameter),
				)
				if err != nil {
					return api.ExpressionEmission{}, err
				}
				if !handled {
					return api.ExpressionEmission{}, &api.InvariantError{
						Role: context.Role(), Reason: "concrete pointer factory has no provider pointer transport",
					}
				}
				box := factory.NewExpression(argument, nil, []tsgo.Expression{pointer.Value()})
				argument = factory.ArrowFunction(
					nil, nil, []tsgo.ParameterDeclaration{factory.ParameterDeclaration(nil, nil, parameter, nil, nil, nil)},
					nil, factory.EqualsGreaterThanToken(), factory.Block(append(pointer.Before(), factory.ReturnStatement(box)), true),
				)
				requests = append(requests, pointer.Requests()...)
			}
			arguments = append(arguments, argument)
			requests = append(requests, object.Adapter.Requests()...)
			continue
		}
		value, err := context.Names().PackageVariable(variable)
		if err != nil {
			return api.ExpressionEmission{}, err
		}
		raw, err := api.NewExpressionEmission(
			nil,
			value.Expression(context.Factory()),
			value.Requests(),
		)
		if err != nil {
			return api.ExpressionEmission{}, err
		}
		raw, err = context.Values().FromStorage(
			context,
			source,
			variable.Type(),
			raw,
		)
		if err != nil {
			return api.ExpressionEmission{}, err
		}
		canonical, err := providerboundary.CanonicalProfileValue(
			profileContext,
			children,
			profile,
			variable.Type(),
			raw,
		)
		if err != nil {
			return api.ExpressionEmission{}, err
		}
		before = append(before, canonical.Before()...)
		arguments = append(arguments, canonical.Value())
		requests = append(requests, canonical.Requests()...)
	}
	for _, view := range reference.CapabilityViews() {
		arguments = append(arguments, view.Expression(context.Factory()))
		requests = append(requests, view.Requests()...)
	}
	for _, guardType := range reference.Guards() {
		guard, err := context.Names().InterfaceContract(guardType)
		if err != nil {
			return api.ExpressionEmission{}, err
		}
		arguments = append(
			arguments,
			context.Factory().Identifier(guard.GuardName()),
		)
		requests = append(requests, guard.Requests()...)
	}
	for _, contractType := range reference.Contracts() {
		contract, err := context.Names().InterfaceContract(contractType)
		if err != nil {
			return api.ExpressionEmission{}, err
		}
		arguments = append(
			arguments,
			context.Factory().Identifier(contract.ContractName()),
		)
		requests = append(requests, contract.Requests()...)
	}
	for _, bridge := range reference.FromProviderBridges() {
		arguments = append(arguments, bridge.Expression(context.Factory()))
		requests = append(requests, bridge.Requests()...)
	}
	target, err := api.NewExpressionEmission(
		before,
		context.Factory().CallExpression(
			reference.Expression(context.Factory()),
			nil,
			typeArguments,
			arguments,
			tsgo.NodeFlagsNone,
		),
		api.CombineRequests(
			requests,
			selection.Requests(),
			reference.Requests(),
		),
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	if discarded {
		return target, nil
	}
	return providerboundary.FromProviderProfileResults(
		context,
		children,
		signature.Results(),
		selection,
		target,
	)
}

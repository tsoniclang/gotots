package function

import (
	"go/ast"
	"go/types"

	"github.com/tsoniclang/gotots/internal/emit/api"
	"github.com/tsoniclang/gotots/internal/emit/callable"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

func emitCallableImplementationBody(
	context api.Context,
	function *types.Func,
	signature *types.Signature,
	selection api.CallableImplementationSelection,
	moduleFunction bool,
	moduleExport bool,
	valueReceiver bool,
	targetName string,
	parameters []tsgo.ParameterDeclaration,
) (api.BlockEmission, error) {
	if valueReceiver && !moduleFunction {
		return api.BlockEmission{}, &api.InvariantError{
			Role:   context.Role(),
			Reason: "callable implementation cannot replace an instance method",
		}
	}
	if moduleFunction && !moduleExport {
		return api.BlockEmission{}, &api.InvariantError{
			Role:   context.Role(),
			Reason: "callable implementation requires an exported generated wrapper",
		}
	}
	names, ok := context.Names().(api.CallableImplementationNames)
	if !ok {
		return api.BlockEmission{}, &api.InvariantError{
			Role:   context.Role(),
			Reason: "callable implementation name owner is unavailable",
		}
	}
	reference, err := names.CallableImplementation(
		selection.OutputPath(),
		selection.Export(),
	)
	if err != nil {
		return api.BlockEmission{}, err
	}
	arguments := make([]tsgo.Expression, len(parameters))
	for index, parameter := range parameters {
		identifier, ok := parameter.Name().(tsgo.Identifier)
		if !ok {
			return api.BlockEmission{}, &api.InvariantError{
				Role:   context.Role(),
				Reason: "callable implementation parameter is not an identifier",
			}
		}
		arguments[index] = identifier
	}
	call := context.Factory().CallExpression(
		reference.Expression(context.Factory()),
		nil,
		nil,
		arguments,
		tsgo.NodeFlagsNone,
	)
	var statement tsgo.Statement
	if signature.Results().Len() == 0 {
		statement = context.Factory().ExpressionStatement(call)
	} else {
		statement = context.Factory().ReturnStatement(call)
	}
	var target api.CallableImplementationTarget
	if moduleFunction {
		target, err = api.NewCallableImplementationModuleTarget(
			names.TargetModulePath(),
			targetName,
		)
	} else {
		receiver := api.MethodReceiverTypeName(function)
		if receiver == nil || !receiver.Exported() {
			return api.BlockEmission{}, &api.InvariantError{
				Role:   context.Role(),
				Reason: "callable implementation static method has no exported receiver type",
			}
		}
		className, nameErr := context.Names().Declare(receiver)
		if nameErr != nil {
			return api.BlockEmission{}, nameErr
		}
		target, err = api.NewCallableImplementationStaticMethodTarget(
			names.TargetModulePath(),
			className,
			targetName,
		)
	}
	if err != nil {
		return api.BlockEmission{}, err
	}
	if err := context.AcceptCallableImplementation(selection, target); err != nil {
		return api.BlockEmission{}, err
	}
	return api.DirectBlock(
		context.Factory().Block([]tsgo.Statement{statement}, true),
		reference.Requests()...,
	), nil
}

func retainCallableImplementationRequirements(
	context api.Context,
	children api.ChildEmitter,
	source *ast.FuncDecl,
	function *types.Func,
	signature *types.Signature,
	implementation api.BlockEmission,
	dependencies []*types.Func,
) (api.BlockEmission, error) {
	if source.Body == nil {
		return implementation, nil
	}
	evidence, err := callable.EmitBody(
		context,
		children,
		source,
		source.Type,
		source.Body,
		signature,
		api.RoleFunctionBody,
	)
	if err != nil {
		return api.BlockEmission{}, err
	}
	requirements, err := api.SelectDeclarationRequests(evidence.Requests())
	if err != nil {
		return api.BlockEmission{}, err
	}
	if len(dependencies) != 0 {
		requests, err := sourceDependencyRequests(context, evidence.Requests(), dependencies)
		if err != nil {
			return api.BlockEmission{}, err
		}
		requirements = api.CombineRequests(requirements, requests)
	}
	return api.DirectBlock(
		implementation.Value(),
		api.CombineRequests(implementation.Requests(), requirements)...,
	), nil
}

func sourceDependencyRequests(
	context api.Context,
	requests []api.RootRequest,
	dependencies []*types.Func,
) ([]api.RootRequest, error) {
	required := make(map[types.Object]bool, len(dependencies))
	for _, function := range dependencies {
		required[function] = false
	}
	var selected []api.RootRequest
	err := api.WalkUniqueRootRequestPayloads(requests, func(request api.RootRequest) error {
		dependency, ok := request.ArtifactDependency()
		if !ok {
			return nil
		}
		source, ok := dependency.Provider().Source()
		if !ok {
			return nil
		}
		if _, claimed := required[source]; claimed {
			required[source] = true
			selected = append(selected, request)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, function := range dependencies {
		if !required[function] {
			return nil, &api.InvariantError{
				Role:   context.Role(),
				Reason: "callable implementation dependency is not requested by its source body: " + function.FullName(),
			}
		}
	}
	return selected, nil
}

package function

import (
	"go/types"

	"github.com/tsoniclang/gotots/internal/emit/api"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

func emitCallableBinding(
	context api.Context,
	function *types.Func,
	selection api.CallableImplementationSelection,
	moduleFunction, moduleExport bool,
	name, supportName string,
	signature tsgo.FunctionTypeNode,
	requests []api.RootRequest,
) (callableVariantEmission, error) {
	names, ok := context.Names().(api.ImplementationNames)
	if !ok {
		return callableVariantEmission{}, &api.InvariantError{
			Role: context.Role(), Reason: "callable implementation name owner is unavailable",
		}
	}
	reference, err := names.ImplementationImport(selection.OutputPath(), selection.Export())
	if err != nil {
		return callableVariantEmission{}, err
	}
	result := callableVariantEmission{requests: api.CombineRequests(requests, reference.Requests())}
	factory := context.Factory()
	owner := api.MethodReceiverTypeName(function)
	direct := moduleExport
	if !moduleFunction {
		if owner == nil {
			return callableVariantEmission{}, &api.InvariantError{Role: context.Role(), Reason: "missing implementation method owner"}
		}
		direct = owner.Exported()
	}
	var target api.CallableImplementationTarget
	var bindingType tsgo.TypeNode = signature
	switch {
	case !direct:
		if moduleFunction {
			supportName = name
		}
		alias := supportName + api.ImplementationSignatureSuffix
		result.statements = []tsgo.Statement{factory.TypeAliasDeclaration(
			[]tsgo.ModifierLike{factory.ExportKeyword()}, factory.Identifier(alias), nil, signature,
		)}
		bindingType = factory.TypeReferenceNode(factory.Identifier(alias), nil)
		target, err = api.NewCallableImplementationModuleTarget(names.TargetModulePath(), alias)
	case moduleFunction:
		target, err = api.NewCallableImplementationModuleTarget(names.TargetModulePath(), name)
	default:
		className, nameErr := context.Names().Declare(owner)
		if nameErr != nil {
			return callableVariantEmission{}, nameErr
		}
		target, err = api.NewCallableImplementationStaticMethodTarget(names.TargetModulePath(), className, name)
	}
	if err != nil {
		return callableVariantEmission{}, err
	}
	if err := context.AcceptCallableImplementation(selection, target); err != nil {
		return callableVariantEmission{}, err
	}
	value := reference.Expression(factory)
	if moduleFunction {
		var modifiers []tsgo.ModifierLike
		if moduleExport {
			modifiers = []tsgo.ModifierLike{factory.ExportKeyword()}
		}
		result.statements = append(result.statements, factory.VariableStatement(
			modifiers,
			factory.VariableDeclarationList([]tsgo.VariableDeclaration{
				factory.VariableDeclaration(factory.Identifier(name), nil, bindingType, value),
			}, tsgo.NodeFlagsConst),
		))
	} else {
		result.member = factory.PropertyDeclaration(
			[]tsgo.ModifierLike{factory.StaticKeyword(), factory.ReadonlyKeyword()},
			factory.Identifier(name), nil, bindingType, value,
		)
	}
	return result, nil
}

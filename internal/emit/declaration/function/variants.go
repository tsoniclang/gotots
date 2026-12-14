package function

import (
	"go/ast"
	"go/types"

	"github.com/tsoniclang/gotots/internal/emit/api"
	"github.com/tsoniclang/gotots/internal/emit/callable"
	"github.com/tsoniclang/gotots/internal/emit/deferredregistry"
	genericdeclaration "github.com/tsoniclang/gotots/internal/emit/generic/declaration"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

type callableVariantEmission struct {
	statements []tsgo.Statement
	member     tsgo.ClassElement
	requests   []api.RootRequest
}

func emitCallableVariants(
	context api.Context,
	children api.ChildEmitter,
	source *ast.FuncDecl,
	function *types.Func,
	signature *types.Signature,
	requirements []api.DeclarationRequirement,
) (api.DeclarationEmission, error) {
	kernel, err := genericKernelRequired(
		function,
		requirements,
	)
	if err != nil {
		return api.DeclarationEmission{}, err
	}
	kernel, err = context.SettleCallableImplementationVariant(function, kernel)
	if err != nil {
		return api.DeclarationEmission{}, err
	}
	target, err := emitCallableVariant(
		context,
		children,
		source,
		function,
		signature,
		requirements,
		kernel,
	)
	if err != nil {
		return api.DeclarationEmission{}, err
	}
	declarations := target.statements
	if target.member != nil {
		return api.ClassMemberAndSupportContributionEmission(
			api.MethodReceiverTypeName(function),
			[]tsgo.ClassElement{target.member},
			declarations,
			api.CombineRequests(target.requests),
		)
	}
	if len(declarations) < 1 {
		return api.DeclarationEmission{}, &api.InvariantError{
			Role:   context.Role(),
			Reason: "module function has no declaration form",
		}
	}
	return api.NewDeclarationEmission(
		declarations,
		api.CombineRequests(target.requests),
	)
}

func genericKernelRequired(
	function *types.Func,
	requirements []api.DeclarationRequirement,
) (bool, error) {
	if function == nil || len(api.GenericDeclarationParameters(function)) == 0 {
		return false, nil
	}
	return api.GenericKernelRequired(function, requirements)
}

func emitCallableVariant(
	context api.Context,
	children api.ChildEmitter,
	source *ast.FuncDecl,
	function *types.Func,
	signature *types.Signature,
	requirements []api.DeclarationRequirement,
	kernel bool,
) (callableVariantEmission, error) {
	moduleFunction := signature.Recv() == nil
	if signature.Recv() != nil {
		target, targetErr := context.Names().MethodTarget(function)
		if targetErr != nil {
			return callableVariantEmission{}, targetErr
		}
		moduleFunction = target.Kind() == api.MethodTargetSourceFunction
	}
	var (
		genericParameters genericdeclaration.Parameters
		err               error
	)
	if signature.Recv() == nil {
		genericParameters, err = genericdeclaration.Enter(
			context,
			children,
			source,
			function,
			requirements,
		)
	} else {
		genericParameters, err = genericdeclaration.EnterClassMethod(
			context,
			children,
			source,
			function,
			requirements,
		)
	}
	if err != nil {
		return callableVariantEmission{}, err
	}
	context = genericParameters.Context()
	name := ""
	supportName := ""
	if moduleFunction {
		name, err = context.Names().Declare(function)
	} else {
		name, err = context.Names().InterfaceMethodName(function)
		if err == nil {
			supportName, err = context.Names().Declare(function)
		}
	}
	if err != nil {
		return callableVariantEmission{}, err
	}
	if kernel {
		name += api.GenericKernelSuffix
		supportName += api.GenericKernelSuffix
	}
	selection, implemented, err := context.ResolveCallableImplementation(function, kernel)
	if err != nil {
		return callableVariantEmission{}, err
	}
	valueReceiver := api.ValueReceiverTypeName(function) != nil
	copySelected := false
	deferredContext := context
	deferredReceiverName := ""
	if valueReceiver {
		copySelected, err = valueReceiverCopySelected(
			context,
			function,
			requirements,
		)
		if err != nil {
			return callableVariantEmission{}, err
		}
		copySelected = !moduleFunction && (implemented || copySelected)
		receiverName, nameErr := context.Names().Parameter(
			signature.Recv(),
			signature.Params().Len(),
		)
		if nameErr != nil {
			return callableVariantEmission{}, nameErr
		}
		receiverExpression := tsgo.Expression(context.Factory().ThisExpression())
		if moduleFunction {
			receiverExpression = context.Factory().Identifier(receiverName)
		}
		context, err = context.WithValueReceiver(
			function,
			receiverExpression,
			receiverName,
			copySelected,
		)
		if err != nil {
			return callableVariantEmission{}, err
		}
		if moduleFunction {
			deferredReceiverName = receiverName
		} else {
			deferredReceiverName, err = context.Names().Temporary(
				api.TemporaryReceiverValue,
			)
			if err != nil {
				return callableVariantEmission{}, err
			}
		}
		deferredContext, err = deferredContext.WithValueReceiver(
			function,
			deferredContext.Factory().Identifier(deferredReceiverName),
			receiverName,
			copySelected,
		)
		if err != nil {
			return callableVariantEmission{}, err
		}
	}
	targetSignature, err := callable.EmitDeclaration(
		context,
		children,
		source.Type,
		signature,
		api.RoleParameterType,
		api.RoleResultType,
	)
	if err != nil {
		return callableVariantEmission{}, err
	}
	parameters, parameterRequests, err := emitVariantParameters(
		context,
		children,
		source,
		function,
		signature,
		genericParameters,
		targetSignature,
		valueReceiver,
		moduleFunction && signature.Recv() != nil,
	)
	if err != nil {
		return callableVariantEmission{}, err
	}
	moduleExport := false
	if moduleFunction {
		moduleExport = kernel
		if !moduleExport {
			moduleExport, err = context.Names().ModuleExport(function)
			if err != nil {
				return callableVariantEmission{}, err
			}
		}
	}
	deferred := !context.SourceImplementationContract() && source.Body != nil &&
		context.CallableControlFor(source).Recovery()
	var body api.BlockEmission
	var support []tsgo.Statement
	if implemented && deferred {
		return callableVariantEmission{}, &api.InvariantError{
			Role:   context.Role(),
			Reason: "callable implementation cannot replace a recovery callable",
		}
	}
	if implemented {
		var receiver tsgo.Expression
		bodyName := name
		bodyParameters := parameters
		direct := moduleExport
		if !moduleFunction {
			owner := api.MethodReceiverTypeName(function)
			if owner == nil {
				return callableVariantEmission{}, &api.InvariantError{Role: context.Role(), Reason: "missing implementation method owner"}
			}
			direct = owner.Exported() && !valueReceiver
			if !direct {
				bodyName = supportName
			}
		}
		if valueReceiver && !moduleFunction {
			binding, found := context.ValueReceiver(signature.Recv())
			if !found || !binding.CopySelected() {
				return callableVariantEmission{}, &api.InvariantError{Role: context.Role(), Reason: "missing implementation value receiver"}
			}
			receiver = binding.Value()
			explicit, requests, receiverErr := emitReceiver(context, children, source, signature)
			if receiverErr != nil {
				return callableVariantEmission{}, receiverErr
			}
			parameterRequests = append(parameterRequests, requests...)
			bodyParameters = append([]tsgo.ParameterDeclaration{explicit}, parameters...)
		}
		if !direct {
			bodyName += api.ImplementationSignatureSuffix
			factory := context.Factory()
			support = []tsgo.Statement{factory.TypeAliasDeclaration(
				[]tsgo.ModifierLike{factory.ExportKeyword()}, factory.Identifier(bodyName), nil,
				factory.FunctionTypeNode(genericParameters.DetachedTypeNodes(), bodyParameters, targetSignature.Result()),
			)}
		}
		implementationBody, implementationErr := emitCallableImplementationBody(
			context, function, signature, selection, moduleFunction || !direct, receiver, bodyName, parameters,
		)
		if implementationErr != nil {
			return callableVariantEmission{}, implementationErr
		}
		body, err = retainCallableImplementationRequirements(
			context, children, source, function, signature,
			implementationBody, selection.Dependencies(),
		)
	} else if context.SourceImplementationContract() {
		body, err = sourceImplementationContractBody(context, function)
	} else if source.Body == nil {
		body, err = emitExternalBody(
			context,
			children,
			function,
			targetSignature,
		)
	} else {
		body, err = callable.EmitBody(
			context,
			children,
			source,
			source.Type,
			source.Body,
			signature,
			api.RoleFunctionBody,
		)
	}
	if err != nil {
		return callableVariantEmission{}, err
	}
	var deferredBody api.BlockEmission
	if deferred {
		deferredBody, err = callable.EmitBody(
			deferredContext.WithRecoveryAuthority(
				callable.RecoveryAuthorityName,
			),
			children,
			source,
			source.Type,
			source.Body,
			signature,
			api.RoleFunctionBody,
		)
		if err != nil {
			return callableVariantEmission{}, err
		}
	}
	if !context.SourceImplementationContract() && source.Body != nil && valueReceiver && copySelected {
		body, err = prependValueReceiverCopy(
			context,
			children,
			source,
			signature,
			body,
		)
		if err != nil {
			return callableVariantEmission{}, err
		}
		if deferred {
			deferredBody, err = prependValueReceiverCopy(
				deferredContext,
				children,
				source,
				signature,
				deferredBody,
			)
			if err != nil {
				return callableVariantEmission{}, err
			}
		}
	}
	var modifiers []tsgo.ModifierLike
	if moduleFunction {
		if moduleExport {
			modifiers = []tsgo.ModifierLike{
				context.Factory().ExportKeyword(),
			}
		}
	} else if !valueReceiver {
		modifiers = []tsgo.ModifierLike{
			context.Factory().StaticKeyword(),
		}
	}
	resultType := targetSignature.Result()
	requests := api.CombineRequests(
		parameterRequests,
		body.Requests(),
		deferredBody.Requests(),
	)
	if moduleFunction {
		statements := []tsgo.Statement{
			context.Factory().FunctionDeclaration(
				modifiers,
				nil,
				context.Factory().Identifier(name),
				genericParameters.TypeNodes(),
				parameters,
				resultType,
				body.Value(),
			),
		}
		if deferred {
			recovery, recoveryRequests, recoveryErr :=
				callable.RecoveryAuthorityParameter(context)
			if recoveryErr != nil {
				return callableVariantEmission{}, recoveryErr
			}
			deferredParameters := append(
				[]tsgo.ParameterDeclaration{recovery},
				parameters...,
			)
			deferredModifiers := append(
				[]tsgo.ModifierLike{context.Factory().ExportKeyword()},
				modifiersWithoutExport(modifiers)...,
			)
			statements = append(
				statements,
				context.Factory().FunctionDeclaration(
					deferredModifiers,
					nil,
					context.Factory().Identifier(
						name+api.DeferredEntrySuffix,
					),
					genericParameters.TypeNodes(),
					deferredParameters,
					resultType,
					deferredBody.Value(),
				),
			)
			requests = append(requests, recoveryRequests...)
			if signature.TypeParams().Len() == 0 &&
				!api.ContainsGenericTypeParameter(signature) {
				registry, registryErr := deferredregistry.Reference(
					context,
					source,
					signature,
				)
				if registryErr != nil {
					return callableVariantEmission{}, registryErr
				}
				statements = append(
					statements,
					deferredRegistrationStatement(
						context,
						registry.Expression(context.Factory()),
						context.Factory().Identifier(name),
						context.Factory().Identifier(
							name+api.DeferredEntrySuffix,
						),
					),
				)
				requests = append(requests, registry.Requests()...)
			}
		}
		return callableVariantEmission{
			statements: append(statements, support...),
			requests:   requests,
		}, nil
	}
	target := callableVariantEmission{
		statements: support,
		member: context.Factory().MethodDeclaration(
			modifiers,
			nil,
			context.Factory().Identifier(name),
			nil,
			genericParameters.TypeNodes(),
			parameters,
			resultType,
			body.Value(),
		),
		requests: requests,
	}
	if deferred {
		recovery, recoveryRequests, recoveryErr :=
			callable.RecoveryAuthorityParameter(context)
		if recoveryErr != nil {
			return callableVariantEmission{}, recoveryErr
		}
		deferredParameters := append(
			[]tsgo.ParameterDeclaration{recovery},
			parameters...,
		)
		if valueReceiver {
			receiver, receiverRequests, receiverErr := emitReceiverNamed(
				deferredContext,
				children,
				source,
				signature,
				deferredReceiverName,
			)
			if receiverErr != nil {
				return callableVariantEmission{}, receiverErr
			}
			deferredParameters = append(
				[]tsgo.ParameterDeclaration{recovery, receiver},
				parameters...,
			)
			target.requests = append(
				target.requests,
				receiverRequests...,
			)
		}
		deferredModifiers := []tsgo.ModifierLike{
			context.Factory().ExportKeyword(),
		}
		target.statements = []tsgo.Statement{
			context.Factory().FunctionDeclaration(
				deferredModifiers,
				nil,
				context.Factory().Identifier(
					supportName+api.DeferredEntrySuffix,
				),
				genericParameters.DetachedTypeNodes(),
				deferredParameters,
				resultType,
				deferredBody.Value(),
			),
		}
		target.requests = append(target.requests, recoveryRequests...)
	}
	return target, nil
}

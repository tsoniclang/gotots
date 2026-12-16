package callableimplementation

import (
	"fmt"
	"go/token"
	"go/types"
	"strings"

	"github.com/tsoniclang/gotots/internal/emit/api"
)

type Operation struct {
	Selection api.GenericOperationSelection
	Signature *types.Signature
}

func bindOperations(owner *types.Func, variant Variant, names []string) ([]Operation, error) {
	if variant == VariantSource && len(names) == 0 {
		return nil, nil
	}
	if variant != VariantKernel || len(names) == 0 {
		return nil, fmt.Errorf("kernel requires explicit operations; source allows none")
	}
	parameters := api.GenericDeclarationParameters(owner)
	if len(parameters) == 0 {
		return nil, fmt.Errorf("kernel variant requires a generic declaration")
	}
	var operations []Operation
	for _, name := range names {
		identifier, operand, _ := strings.Cut(name, ":")
		operation, err := bindOperation(owner, parameters, identifier, operand)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		for _, other := range operations {
			if other.Selection.Same(operation.Selection) && types.Identical(other.Signature, operation.Signature) {
				return nil, fmt.Errorf("duplicate operation %s", name)
			}
		}
		operations = append(operations, operation)
	}
	return operations, nil
}

func bindOperation(owner *types.Func, parameters []*types.TypeParam, name, operand string) (Operation, error) {
	var kind api.GenericOperation
	var inputs []*types.Var
	var result types.Type
	switch name {
	case api.GenericOperationMapConstruct.Identifier():
		kind = api.GenericOperationMapConstruct
		container, field, _ := strings.Cut(operand, ".")
		signature := owner.Signature()
		var variable *types.Var
		if receiver := signature.Recv(); receiver != nil && receiver.Name() == container {
			variable = receiver
		}
		for index := range signature.Params().Len() {
			if parameter := signature.Params().At(index); parameter.Name() == container {
				variable = parameter
			}
		}
		if variable == nil || container == "" || container == "_" {
			return Operation{}, fmt.Errorf("expected a declared map parameter or receiver field")
		}
		result = variable.Type()
		if field != "" {
			member, _, _ := types.LookupFieldOrMethod(result, true, owner.Pkg(), field)
			value, ok := member.(*types.Var)
			if !ok || !value.IsField() {
				return Operation{}, fmt.Errorf("expected a declared map field")
			}
			result = value.Type()
		} else if container != operand {
			return Operation{}, fmt.Errorf("missing map field")
		}
		mapping, ok := types.Unalias(result).(*types.Map)
		if !ok || !api.ContainsGenericTypeParameter(result) {
			return Operation{}, fmt.Errorf("expected a generic map type")
		}
		inputs = []*types.Var{types.NewVar(token.NoPos, nil, "", mapping.Elem())}
	case api.GenericOperationZero.Identifier(), api.GenericOperationBinaryAdd.Identifier():
		for _, parameter := range parameters {
			if parameter.Obj().Name() == operand && operand != "_" {
				result = parameter
			}
		}
		if result == nil {
			return Operation{}, fmt.Errorf("expected a declared type parameter")
		}
		kind = api.GenericOperationZero
		if name == api.GenericOperationBinaryAdd.Identifier() {
			kind = api.GenericOperationBinaryAdd
			inputs = []*types.Var{types.NewVar(token.NoPos, nil, "", result), types.NewVar(token.NoPos, nil, "", result)}
		}
	default:
		return Operation{}, fmt.Errorf("unknown kernel operation")
	}
	selection, err := api.SelectGenericOperation(kind)
	if err != nil {
		return Operation{}, err
	}
	results := types.NewTuple(types.NewVar(token.NoPos, nil, "", result))
	signature := types.NewSignatureType(nil, nil, nil, types.NewTuple(inputs...), results, false)
	return Operation{Selection: selection, Signature: signature}, nil
}

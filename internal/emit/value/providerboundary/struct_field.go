package providerboundary

import (
	"go/ast"
	"go/types"

	"github.com/tsoniclang/gotots/internal/contracts/gostdlib"
	"github.com/tsoniclang/gotots/internal/contracts/tsoniccore"
	"github.com/tsoniclang/gotots/internal/emit/api"
	pointermarker "github.com/tsoniclang/gotots/internal/emit/marker/pointer"
)

func StructField(
	context api.Context,
	ownerType types.Type,
	field *types.Var,
) (gostdlib.ProviderStructField, bool, error) {
	owner, ok := types.Unalias(ownerType).(*types.Named)
	if !ok || owner.Obj() == nil {
		return gostdlib.ProviderStructField{}, false, nil
	}
	return context.Names().ProviderStructField(owner.Origin().Obj(), field)
}

func ReadStructField(
	context api.Context,
	children api.ChildEmitter,
	source ast.Node,
	ownerType types.Type,
	field *types.Var,
	receiver api.ExpressionEmission,
) (api.ExpressionEmission, bool, error) {
	selected, providerOwned, err := StructField(context, ownerType, field)
	if err != nil || !providerOwned {
		return api.ExpressionEmission{}, providerOwned, err
	}
	target, err := propertyStorage(context, children, receiver, selected.Member(), field.Type())
	if err != nil {
		return api.ExpressionEmission{}, true, err
	}
	value, err := target.ReadValue(context.WithRole(api.RoleStructField), source)
	return value, true, err
}

func ToProviderStructField(
	context api.Context,
	children api.ChildEmitter,
	source ast.Node,
	ownerType types.Type,
	field *types.Var,
	value api.ExpressionEmission,
) (api.ExpressionEmission, bool, error) {
	_, providerOwned, err := StructField(context, ownerType, field)
	if err != nil || !providerOwned {
		return value, providerOwned, err
	}
	converted, _, err := ToProviderValue(
		context.WithRole(api.RoleStructAssignField),
		children,
		nil,
		"",
		field.Type(),
		value,
	)
	return converted, true, err
}

func StructFieldStoreTarget(
	context api.Context,
	children api.ChildEmitter,
	source ast.Node,
	ownerType types.Type,
	field *types.Var,
	receiver api.ExpressionEmission,
) (api.StoreTargetEmission, bool, error) {
	selected, providerOwned, err := StructField(context, ownerType, field)
	if err != nil || !providerOwned {
		return api.StoreTargetEmission{}, providerOwned, err
	}
	target, err := propertyStorage(context, children, receiver, selected.Member(), field.Type())
	return target, true, err
}

func propertyStorage(
	context api.Context,
	children api.ChildEmitter,
	receiver api.ExpressionEmission,
	member string,
	sourceType types.Type,
) (api.StoreTargetEmission, error) {
	raw, err := api.NewPropertyStoreTargetEmission(context.Factory(), receiver, member, sourceType)
	if err != nil {
		return api.StoreTargetEmission{}, err
	}
	return raw.WithProviderStorage(providerStorage{children})
}

func PackageVariable(
	context api.Context,
	children api.ChildEmitter,
	variable *types.Var,
) (api.StoreTargetEmission, error) {
	reference, err := context.Names().PackageVariable(variable)
	if err != nil {
		return api.StoreTargetEmission{}, err
	}
	if !reference.ProviderBoundary() {
		return api.NewCanonicalStorageTargetEmission(
			reference.Expression(context.Factory()), variable.Type(), reference.Requests(),
		)
	}
	receiver := api.DirectExpression(reference.StateExpression(context.Factory()), reference.Requests()...)
	return propertyStorage(context, children, receiver, reference.FieldName(), variable.Type())
}

func ReadPackageVariable(
	context api.Context,
	children api.ChildEmitter,
	source ast.Node,
	variable *types.Var,
) (api.ExpressionEmission, error) {
	target, err := PackageVariable(context, children, variable)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	return target.ReadValue(context, source)
}

type providerStorage struct {
	children api.ChildEmitter
}

func (storage providerStorage) FromProviderStorage(
	context api.Context,
	_ ast.Node,
	sourceType types.Type,
	value api.ExpressionEmission,
) (api.ExpressionEmission, error) {
	projected, _, err := FromProviderValue(context, storage.children, nil, "", sourceType, value)
	return projected, err
}

func (storage providerStorage) ToProviderStorage(
	context api.Context,
	_ ast.Node,
	sourceType types.Type,
	value api.ExpressionEmission,
) (api.ExpressionEmission, error) {
	projected, _, err := ToProviderValue(context, storage.children, nil, "", sourceType, value)
	return projected, err
}

func AddressStructField(
	context api.Context,
	children api.ChildEmitter,
	source ast.Node,
	ownerType types.Type,
	field *types.Var,
	receiver api.ExpressionEmission,
) (api.ExpressionEmission, bool, error) {
	selected, providerOwned, err := StructField(context, ownerType, field)
	if err != nil || !providerOwned {
		return api.ExpressionEmission{}, providerOwned, err
	}
	raw, err := api.NewPropertyStoreTargetEmission(
		context.Factory(),
		receiver,
		selected.Member(),
		field.Type(),
	)
	if err != nil {
		return api.ExpressionEmission{}, true, err
	}
	projected, err := AddressStorage(context, children, source, raw)
	return projected, true, err
}

func AddressStorage(
	context api.Context,
	children api.ChildEmitter,
	source ast.Node,
	target api.StoreTargetEmission,
) (api.ExpressionEmission, error) {
	raw, err := target.CaptureLocation(context)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	provider, err := providerRepresentationContext(context, nil)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	providerStorage, err := children.RepresentedType(
		provider.WithRole(api.RoleStorageType), source, raw.SourceType(),
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	location, err := api.NewExpressionEmission(raw.Before(), raw.Value(), raw.Requests())
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	address, err := pointermarker.Operation(
		context,
		tsoniccore.SymbolAddressOf,
		[]api.TypeEmission{providerStorage},
		[]api.ExpressionEmission{location},
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	return projectStoragePointer(context, providerStorage, children, source, raw.SourceType(), address)
}

func projectStoragePointer(
	context api.Context,
	providerStorage api.TypeEmission,
	children api.ChildEmitter,
	source ast.Node,
	fieldType types.Type,
	pointer api.ExpressionEmission,
) (api.ExpressionEmission, error) {
	fromProvider, fromChanged, err := FromProviderValue(
		context, children, nil, "", fieldType, api.DirectExpression(context.Factory().Identifier("$providerField")),
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	toProvider, toChanged, err := ToProviderValue(
		context, children, nil, "", fieldType, api.DirectExpression(context.Factory().Identifier("$productField")),
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	if !fromChanged && !toChanged {
		return pointer, nil
	}
	productStorage, err := children.RepresentedType(context.WithRole(api.RoleUnaryOperand), source, fieldType)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	return pointermarker.Operation(
		context,
		tsoniccore.SymbolProjectPointer,
		[]api.TypeEmission{providerStorage, productStorage},
		[]api.ExpressionEmission{
			pointer,
			api.DirectExpression(
				conversionArrow(
					context,
					"$providerField",
					providerStorage.Value(),
					productStorage.Value(),
					fromProvider,
				),
				fromProvider.Requests()...,
			),
			api.DirectExpression(
				conversionArrow(
					context,
					"$productField",
					productStorage.Value(),
					providerStorage.Value(),
					toProvider,
				),
				toProvider.Requests()...,
			),
		},
	)
}

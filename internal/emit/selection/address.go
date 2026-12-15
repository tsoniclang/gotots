package selection

import (
	"go/ast"
	"go/types"

	"github.com/tsoniclang/gotots/internal/contracts/tsoniccore"
	"github.com/tsoniclang/gotots/internal/emit/api"
	pointermarker "github.com/tsoniclang/gotots/internal/emit/marker/pointer"
	definedtype "github.com/tsoniclang/gotots/internal/emit/type/defined"
	"github.com/tsoniclang/gotots/internal/emit/value/namedstructstorage"
	"github.com/tsoniclang/gotots/internal/emit/value/providerboundary"
)

func FieldAddress(
	context api.Context,
	children api.ChildEmitter,
	source *ast.SelectorExpr,
	selected *types.Selection,
	element types.Type,
) (api.ExpressionEmission, error) {
	resolved, ok := fieldPath(context, selected)
	if !ok ||
		!Valid(context, source, selected, types.FieldVal) ||
		!types.Identical(resolved.effective, element) {
		return api.ExpressionEmission{},
			api.Unsupported(context, api.CategoryExpression, source)
	}
	return addressSource(context, children, source, resolved)
}

func FieldStoreTarget(
	context api.Context,
	children api.ChildEmitter,
	source *ast.SelectorExpr,
	selected *types.Selection,
) (api.StoreTargetEmission, error) {
	resolved, ok := fieldPath(context, selected)
	if !ok || !Valid(context, source, selected, types.FieldVal) {
		return api.StoreTargetEmission{},
			api.Unsupported(context, api.CategoryExpression, source)
	}
	var (
		receiver api.ExpressionEmission
		err      error
	)
	facts, hasFacts := context.TypesInfo().TypeAndValue(source.X)
	if hasFacts && facts.Addressable() {
		target, err := children.StoreTarget(
			context.
				WithRole(api.RoleAssignmentTarget).
				WithExpectedType(resolved.root),
			source.X,
		)
		if err != nil {
			return api.StoreTargetEmission{}, err
		}
		receiver, err = target.MutableValue(
			context.WithRole(api.RoleAssignmentTarget),
			source.X,
		)
		if err != nil {
			return api.StoreTargetEmission{}, err
		}
	} else {
		receiver, err = children.Expression(
			context.
				WithRole(api.RoleAssignmentTarget).
				WithExpectedType(resolved.root),
			source.X,
		)
		if err != nil {
			return api.StoreTargetEmission{}, err
		}
	}
	return fieldStore(context, children, source, resolved, receiver)
}

func LiteralFieldStore(
	context api.Context,
	children api.ChildEmitter,
	source ast.Node,
	root *types.Named,
	receiver api.ExpressionEmission,
	fields []api.ContextualStructField,
) (api.StoreTargetEmission, error) {
	if len(fields) == 0 {
		return api.StoreTargetEmission{}, &api.InvariantError{Role: context.Role(), Reason: "empty literal field path"}
	}
	resolved := path{root: root, fields: make([]*types.Var, len(fields))}
	for index, field := range fields {
		resolved.fields[index] = field.Selected()
	}
	resolved.effective = fields[len(fields)-1].Selected().Type()
	return fieldStore(context, children, source, resolved, receiver)
}

func fieldStore(
	context api.Context,
	children api.ChildEmitter,
	source ast.Node,
	resolved path,
	receiver api.ExpressionEmission,
) (api.StoreTargetEmission, error) {
	var err error
	receiverType := resolved.root
	for _, field := range resolved.fields[:len(resolved.fields)-1] {
		receiver, receiverType, err = projectMutableFieldValue(
			context,
			children,
			source,
			receiverType,
			receiver,
			field,
		)
		if err != nil {
			return api.StoreTargetEmission{}, err
		}
	}
	if _, _, _, pointer := pointerType(receiverType); pointer {
		receiver, receiverType, err = dereferenceValue(
			context,
			children,
			source,
			receiverType,
			receiver,
		)
		if err != nil {
			return api.StoreTargetEmission{}, err
		}
	}
	field := resolved.fields[len(resolved.fields)-1]
	if !fieldInType(receiverType, field) ||
		!types.Identical(field.Type(), resolved.effective) {
		return api.StoreTargetEmission{},
			api.Unsupported(context, api.CategoryExpression, source)
	}
	target, providerOwned, err := providerboundary.StructFieldStoreTarget(
		context.WithRole(api.RoleAssignmentTarget),
		children,
		source,
		receiverType,
		field,
		receiver,
	)
	if err != nil || providerOwned {
		return target, err
	}
	target, storageSelected, err := namedstructstorage.FieldTarget(
		context.WithRole(api.RoleAssignmentTarget),
		source,
		receiverType,
		field,
		receiver,
	)
	if err != nil || storageSelected {
		return target, err
	}
	name, err := context.Names().Member(field)
	if err != nil {
		return api.StoreTargetEmission{}, err
	}
	return api.NewPropertyStoreTargetEmission(
		context.Factory(),
		receiver,
		name,
		field.Type(),
	)
}

func addressSource(
	context api.Context,
	children api.ChildEmitter,
	source *ast.SelectorExpr,
	resolved path,
) (api.ExpressionEmission, error) {
	rootSource, resolved, ok := expandAddressPath(context, source.X, resolved)
	if !ok {
		return api.ExpressionEmission{},
			api.Unsupported(context, api.CategoryExpression, source)
	}
	if _, _, _, pointer := pointerType(resolved.root); !pointer {
		_, selected, err := prefixField(context, resolved.root, resolved.fields[0])
		if err != nil {
			return api.ExpressionEmission{}, err
		}
		if selected {
			resolved.root = types.NewPointer(resolved.root)
			address, err := children.Address(context.WithRole(api.RoleFieldReceiver).WithExpectedType(resolved.root), rootSource)
			if err != nil {
				return api.ExpressionEmission{}, err
			}
			return projectAddress(context, children, source, resolved, address)
		}
	}
	root, err := children.Expression(
		context.
			WithRole(api.RoleFieldReceiver).
			WithExpectedType(resolved.root),
		rootSource,
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	return projectAddress(context, children, source, resolved, root)
}

func projectAddress(
	context api.Context,
	children api.ChildEmitter,
	source ast.Node,
	resolved path,
	root api.ExpressionEmission,
) (api.ExpressionEmission, error) {
	current := root
	currentType := resolved.root
	for index, field := range resolved.fields {
		_, parent, defined, pointer := pointerType(currentType)
		if !pointer {
			parent = currentType
		}
		owner, selected, err := prefixField(context, parent, field)
		if err != nil {
			return api.ExpressionEmission{}, err
		}
		if owner != nil && !selected {
			current, err = observePrefix(context, owner, current)
			if err != nil {
				return api.ExpressionEmission{}, err
			}
		}
		if pointer {
			if selected {
				if defined {
					model, _ := definedtype.ResolvePointer(currentType)
					current, err = model.Project(context, current)
					if err != nil {
						return api.ExpressionEmission{}, err
					}
				}
				guarded, err := pointermarker.Guard(context, current)
				if err != nil {
					return api.ExpressionEmission{}, err
				}
				current, err = namedstructstorage.LocationProjection(context, owner, guarded, true)
				if err != nil || index == len(resolved.fields)-1 {
					return current, err
				}
				currentType = types.NewPointer(field.Type())
				continue
			}
			current, currentType, err = loadAddressParent(
				context,
				children,
				source,
				currentType,
				current,
			)
			if err != nil {
				return api.ExpressionEmission{}, err
			}
		}
		if !fieldInType(currentType, field) {
			return api.ExpressionEmission{},
				api.Unsupported(context, api.CategoryExpression, source)
		}
		if index == len(resolved.fields)-1 {
			return addressField(
				context,
				children,
				source,
				currentType,
				current,
				field,
			)
		}
		_, nextPrefix, err := prefixField(context, field.Type(), resolved.fields[index+1])
		if err != nil {
			return api.ExpressionEmission{}, err
		}
		if nextPrefix {
			current, err = addressField(context, children, source, currentType, current, field)
			if err != nil {
				return api.ExpressionEmission{}, err
			}
			currentType = types.NewPointer(field.Type())
			continue
		}
		current, currentType, err = projectMutableFieldValue(
			context,
			children,
			source,
			currentType,
			current,
			field,
		)
		if err != nil {
			return api.ExpressionEmission{}, err
		}
	}
	return api.ExpressionEmission{},
		api.Unsupported(context, api.CategoryExpression, source)
}

func observePrefix(context api.Context, owner *types.Named, value api.ExpressionEmission) (api.ExpressionEmission, error) {
	provider, err := context.Names().ProviderOwnedDeclaration(owner.Obj())
	if err != nil || provider {
		return value, err
	}
	dependency, err := api.NewArtifactDependencyRequest(owner.Obj(), api.ArtifactFacetStaticSurface)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	return api.NewExpressionEmission(value.Before(), value.Value(), append(value.Requests(), dependency))
}

func prefixField(context api.Context, parent types.Type, field *types.Var) (*types.Named, bool, error) {
	if !field.Embedded() {
		return nil, false, nil
	}
	owner, first, ok := namedstructstorage.Prefix(context, parent)
	if !ok || first != field {
		return nil, false, nil
	}
	selected, err := context.ResolveNamedStructOperation(owner.Obj(), api.NamedStructOperationEnclosing)
	return owner, selected, err
}

func addressField(
	context api.Context,
	children api.ChildEmitter,
	source ast.Node,
	receiverType types.Type,
	receiver api.ExpressionEmission,
	field *types.Var,
) (api.ExpressionEmission, error) {
	providerAddress, providerOwned, err := providerboundary.AddressStructField(
		context.WithRole(api.RoleUnaryOperand),
		children,
		source,
		receiverType,
		field,
		receiver,
	)
	if err != nil || providerOwned {
		return providerAddress, err
	}
	target, _, err := namedstructstorage.FieldTarget(
		context.WithRole(api.RoleUnaryOperand),
		source,
		receiverType,
		field,
		receiver,
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	if !target.Valid() {
		name, nameErr := context.Names().Member(field)
		if nameErr != nil {
			return api.ExpressionEmission{}, nameErr
		}
		target, err = api.NewPropertyStoreTargetEmission(
			context.Factory(),
			receiver,
			name,
			field.Type(),
		)
		if err != nil {
			return api.ExpressionEmission{}, err
		}
	}
	if target.IsAccessor() {
		return api.ExpressionEmission{}, api.Unsupported(
			context,
			api.CategoryExpression,
			source,
		)
	}
	target, err = target.CaptureLocation(context)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	logicalType, err := children.RepresentedType(
		context.WithRole(api.RoleUnaryOperand),
		source,
		field.Type(),
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	addressType := logicalType
	if target.UsesCanonicalStorage() {
		addressType, err = context.Values().StorageType(
			context.WithRole(api.RoleStorageType),
			source,
			field.Type(),
		)
		if err != nil {
			return api.ExpressionEmission{}, err
		}
	}
	address, err := pointermarker.Operation(
		context,
		tsoniccore.SymbolAddressOf,
		[]api.TypeEmission{addressType},
		[]api.ExpressionEmission{api.DirectExpression(
			target.Value(),
			target.Requests()...,
		)},
	)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	address, err = api.NewExpressionEmission(
		append(target.Before(), address.Before()...),
		address.Value(),
		address.Requests(),
	)
	if err != nil || !target.UsesCanonicalStorage() {
		return address, err
	}
	return context.Values().ProjectStoragePointer(
		context.WithRole(api.RoleUnaryOperand),
		source,
		field.Type(),
		address,
	)
}

func loadAddressParent(
	context api.Context,
	children api.ChildEmitter,
	source ast.Node,
	sourceType types.Type,
	pointer api.ExpressionEmission,
) (api.ExpressionEmission, types.Type, error) {
	_, element, defined, ok := pointerType(sourceType)
	if !ok {
		return api.ExpressionEmission{}, nil,
			api.Unsupported(context, api.CategoryExpression, source)
	}
	if defined {
		model, _ := definedtype.ResolvePointer(sourceType)
		var err error
		pointer, err = model.Project(context, pointer)
		if err != nil {
			return api.ExpressionEmission{}, nil, err
		}
	}
	targetElement, err := children.RepresentedType(
		context.WithRole(api.RoleFieldReceiver),
		source,
		element,
	)
	if err != nil {
		return api.ExpressionEmission{}, nil, err
	}
	guarded, err := pointermarker.Guard(context, pointer)
	if err != nil {
		return api.ExpressionEmission{}, nil, err
	}
	loaded, err := pointermarker.Operation(
		context,
		tsoniccore.SymbolLoadPointer,
		[]api.TypeEmission{targetElement},
		[]api.ExpressionEmission{guarded},
	)
	return loaded, element, err
}

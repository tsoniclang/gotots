package namedstruct

import (
	"go/types"

	"github.com/tsoniclang/gotots/internal/emit/api"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

type recordLayout uint8

const (
	positionalRecord recordLayout = iota
	directStorage
	projectedStorage
)

type layoutEmission struct {
	kind         recordLayout
	declarations []tsgo.Statement
	members      []tsgo.ClassElement
	fields       []layoutField
	storageType  tsgo.TypeNode
	requests     []api.RootRequest
}

type layoutField struct {
	field       field
	logicalType tsgo.TypeNode
	storageType tsgo.TypeNode
}

func emitLayout(
	context api.Context,
	children api.ChildEmitter,
	sourceType types.Type,
	className string,
	fields []field,
	storageOperation *operationAssembly,
	moduleExport bool,
	typeParameters []tsgo.TypeParameterDeclaration,
	typeArguments []tsgo.TypeNode,
) (layoutEmission, error) {
	storage := storageOperation != nil
	selected, requests, err := emitLayoutFields(
		context,
		children,
		fields,
		storage,
	)
	if err != nil {
		return layoutEmission{}, err
	}
	if !storage {
		members := []tsgo.ClassElement{directConstructor(context, selected)}
		return layoutEmission{
			members:  members,
			fields:   selected,
			requests: requests,
		}, nil
	}
	if len(storageOperation.capabilities) != 0 {
		return layoutEmission{}, &api.InvariantError{
			Role:   context.Role(),
			Reason: "storage projection cannot own primitive generic capabilities",
		}
	}
	storageName := className + "$Storage"
	storageType := context.Factory().TypeReferenceNode(
		context.Factory().Identifier(storageName),
		typeArguments,
	)
	kind, err := storageLayout(context, sourceType, len(selected), len(typeParameters) != 0)
	if err != nil {
		return layoutEmission{}, err
	}
	members, memberRequests, err := storageMembers(
		context,
		kind,
		className,
		storageType,
		selected,
		typeParameters,
		typeArguments,
	)
	if err != nil {
		return layoutEmission{}, err
	}
	var declarations []tsgo.Statement
	var schemaRequests []api.RootRequest
	if len(typeParameters) == 0 {
		declarations, schemaRequests, err = storageSchema(context, storageName, selected, moduleExport)
		if err != nil {
			return layoutEmission{}, err
		}
	} else {
		declarations = []tsgo.Statement{storageAlias(context, storageName, selected, moduleExport, typeParameters)}
	}
	return layoutEmission{
		kind:         kind,
		declarations: declarations,
		members:      members,
		fields:       selected,
		storageType:  storageType,
		requests:     api.CombineRequests(requests, memberRequests, schemaRequests),
	}, nil
}

func storageLayout(context api.Context, sourceType types.Type, fields int, generic bool) (recordLayout, error) {
	structure, ok := sourceType.Underlying().(*types.Struct)
	if !ok || generic || fields != structure.NumFields() {
		return projectedStorage, nil
	}
	direct, err := identityRecord(context, sourceType, make(map[types.Type]bool))
	if err != nil || !direct {
		return projectedStorage, err
	}
	return directStorage, nil
}

func identityRecord(context api.Context, sourceType types.Type, proven map[types.Type]bool) (bool, error) {
	sourceType = types.Unalias(sourceType)
	if proven[sourceType] {
		return true, nil
	}
	structure, ok := sourceType.Underlying().(*types.Struct)
	if !ok || structure.NumFields() == 0 || types.NewMethodSet(sourceType).Len() != 0 {
		return false, nil
	}
	named, _ := sourceType.(*types.Named)
	if named != nil {
		if named.TypeParams().Len() != 0 {
			return false, nil
		}
		if owner := named.Obj(); owner.Pkg() != nil && owner.Parent() == owner.Pkg().Scope() {
			external, err := context.Names().EnvironmentOwnedDeclaration(owner)
			if err != nil || external {
				return false, err
			}
		}
	}
	for index := range structure.NumFields() {
		member := structure.Field(index)
		if member.Name() == "_" || !member.Exported() && (context.SourceImplementationContract() ||
			named != nil && member.Pkg() != named.Obj().Pkg()) {
			return false, nil
		}
		projected, err := context.Values().RequiresStorageProjection(context, member.Type())
		if err != nil {
			return false, err
		}
		if projected {
			direct, err := identityRecord(context, member.Type(), proven)
			if err != nil || !direct {
				return false, err
			}
		}
	}
	proven[sourceType] = true
	return true, nil
}

func emitLayoutFields(
	context api.Context,
	children api.ChildEmitter,
	fields []field,
	storage bool,
) ([]layoutField, []api.RootRequest, error) {
	result := make([]layoutField, 0, len(fields))
	var requests []api.RootRequest
	for _, sourceField := range fields {
		fieldContext := context.WithRole(api.RoleStructFieldType)
		logical, err := children.RepresentedType(
			fieldContext,
			sourceField.typeSource,
			sourceField.object.Type(),
		)
		if err != nil {
			return nil, nil, err
		}
		storageType := logical
		if storage {
			storageType, err = context.Values().StorageType(
				context.WithRole(api.RoleStorageType),
				sourceField.typeSource,
				sourceField.object.Type(),
			)
			if err != nil {
				return nil, nil, err
			}
		}
		result = append(result, layoutField{
			field:       sourceField,
			logicalType: logical.Value(),
			storageType: storageType.Value(),
		})
		requests = append(
			requests,
			api.CombineRequests(
				logical.Requests(),
				storageType.Requests(),
			)...,
		)
	}
	return result, requests, nil
}

func directConstructor(
	context api.Context,
	fields []layoutField,
) tsgo.ConstructorDeclaration {
	parameters := make([]tsgo.ParameterDeclaration, 0, len(fields))
	for _, selected := range fields {
		var modifiers []tsgo.ModifierLike
		if !selected.field.blank {
			modifiers = []tsgo.ModifierLike{context.Factory().PublicKeyword()}
		}
		parameters = append(parameters, context.Factory().ParameterDeclaration(
			modifiers,
			nil,
			context.Factory().Identifier(selected.field.name),
			nil,
			selected.logicalType,
			nil,
		))
	}
	return context.Factory().ConstructorDeclaration(
		[]tsgo.ModifierLike{context.Factory().PublicKeyword()},
		nil,
		parameters,
		nil,
		context.Factory().Block(nil, true),
	)
}

func storageAlias(
	context api.Context,
	name string,
	fields []layoutField,
	moduleExport bool,
	typeParameters []tsgo.TypeParameterDeclaration,
) tsgo.TypeAliasDeclaration {
	var modifiers []tsgo.ModifierLike
	if moduleExport {
		modifiers = []tsgo.ModifierLike{context.Factory().ExportKeyword()}
	}
	return context.Factory().TypeAliasDeclaration(
		modifiers,
		context.Factory().Identifier(name),
		typeParameters,
		storageShape(context, fields),
	)
}

func storageShape(context api.Context, fields []layoutField) tsgo.TypeLiteralNode {
	members := make([]tsgo.TypeElement, 0, len(fields))
	for _, selected := range fields {
		members = append(members,
			context.Factory().PropertySignatureDeclaration(
				nil,
				context.Factory().Identifier(selected.field.name),
				nil,
				selected.storageType,
				context.Factory().OmittedExpression(),
			),
		)
	}
	return context.Factory().TypeLiteralNode(members)
}

func storageMembers(
	context api.Context,
	kind recordLayout,
	className string,
	storageType tsgo.TypeNode,
	fields []layoutField,
	typeParameters []tsgo.TypeParameterDeclaration,
	typeArguments []tsgo.TypeNode,
) ([]tsgo.ClassElement, []api.RootRequest, error) {
	if kind == directStorage {
		factory := context.Factory()
		members := []tsgo.ClassElement{
			factory.ConstructorDeclaration([]tsgo.ModifierLike{factory.PrivateKeyword()}, nil, nil, nil, factory.Block(nil, true)),
		}
		for _, field := range fields {
			members = append(members, factory.PropertyDeclaration(
				[]tsgo.ModifierLike{factory.DeclareKeyword()}, factory.Identifier(field.field.name), nil, field.logicalType, nil,
			))
		}
		return append(members, storageConversions(context, kind, className, storageType, typeParameters, typeArguments)...), nil, nil
	}
	constructor := context.Factory().ConstructorDeclaration(
		[]tsgo.ModifierLike{context.Factory().PublicKeyword()},
		nil,
		[]tsgo.ParameterDeclaration{context.Factory().ParameterDeclaration(
			[]tsgo.ModifierLike{
				context.Factory().PrivateKeyword(),
				context.Factory().ReadonlyKeyword(),
			},
			nil,
			context.Factory().Identifier("$storage"),
			nil,
			storageType,
			nil,
		)},
		nil,
		context.Factory().Block(nil, true),
	)
	members := append([]tsgo.ClassElement{constructor}, storageConversions(context, kind, className, storageType, typeParameters, typeArguments)...)
	var requests []api.RootRequest
	if len(typeParameters) != 0 {
		return members, requests, nil
	}
	for _, selected := range fields {
		if selected.field.blank {
			continue
		}
		getter, setter, fieldRequests, err := storageFieldMembers(
			context,
			selected,
		)
		if err != nil {
			return nil, nil, err
		}
		members = append(members, getter, setter)
		requests = append(requests, fieldRequests...)
	}
	return members, requests, nil
}

package namedstructstorage

import (
	"go/types"

	"github.com/tsoniclang/gotots/internal/emit/api"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

const PrefixMember = "$prefix"

func Prefix(context api.Context, parent types.Type) (*types.Named, *types.Var, bool) {
	owner, ok := concreteRecord(parent)
	if !ok {
		return nil, nil, false
	}
	structure, ok := owner.Underlying().(*types.Struct)
	if !ok || structure.NumFields() == 0 {
		return nil, nil, false
	}
	sizes := context.TypesSizes()
	var preceding []*types.Var
	for field := range structure.Fields() {
		preceding = append(preceding, field)
		if sizes.Sizeof(field.Type()) == 0 {
			continue
		}
		if !field.Embedded() {
			break
		}
		if _, ok := concreteRecord(field.Type()); !ok {
			break
		}
		offsets := sizes.Offsetsof(preceding)
		if offsets[len(offsets)-1] == 0 && sizes.Sizeof(field.Type()) > 0 &&
			sizes.Sizeof(owner) >= sizes.Sizeof(field.Type()) && sizes.Alignof(owner)%sizes.Alignof(field.Type()) == 0 {
			return owner, field, true
		}
		break
	}
	return nil, nil, false
}

func concreteRecord(source types.Type) (*types.Named, bool) {
	named, ok := types.Unalias(source).(*types.Named)
	if !ok || named.TypeParams().Len() != 0 || named.Obj().Pkg() == nil || named.Obj().Parent() != named.Obj().Pkg().Scope() {
		return nil, false
	}
	_, ok = named.Underlying().(*types.Struct)
	return named, ok
}

func EnclosingPath(context api.Context, from, to types.Type) []*types.Named {
	input, ok := types.Unalias(from).(*types.Pointer)
	if !ok {
		return nil
	}
	output, ok := types.Unalias(to).(*types.Pointer)
	if !ok {
		return nil
	}
	var path []*types.Named
	current := output.Elem()
	for !types.Identical(current, input.Elem()) {
		owner, field, found := Prefix(context, current)
		if !found {
			return nil
		}
		path = append(path, owner)
		if types.ConvertibleTo(from, types.NewPointer(field.Type())) {
			return path
		}
		current = field.Type()
	}
	return path
}

func LocationProjection(context api.Context, owner *types.Named, pointer api.ExpressionEmission, forward bool) (api.ExpressionEmission, error) {
	reference, err := context.Names().NamedStructOperation(owner.Obj(), api.NamedStructOperationEnclosing)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	member, err := api.NamedStructOperationMemberName(api.NamedStructOperationEnclosing)
	if err != nil {
		return api.ExpressionEmission{}, err
	}
	if forward {
		member = PrefixMember
	}
	factory := context.Factory()
	return api.NewExpressionEmission(pointer.Before(), factory.CallExpression(
		factory.PropertyAccessExpression(reference.Expression(factory), nil, factory.Identifier(member), tsgo.NodeFlagsNone),
		nil, nil, []tsgo.Expression{pointer.Value()}, tsgo.NodeFlagsNone,
	), api.CombineRequests(reference.Requests(), pointer.Requests()))
}

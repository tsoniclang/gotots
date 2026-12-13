package slicevalue

import (
	"go/types"

	"github.com/tsoniclang/gotots/internal/emit/api"
	runtimeslice "github.com/tsoniclang/gotots/internal/emit/runtime/slice"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

func Swap(context api.Context, element types.Type, receiver api.ExpressionEmission, left, right tsgo.Expression) ([]tsgo.Statement, []api.RootRequest, error) {
	factory := context.Factory()
	slice := factory.Identifier("$slice")
	saved := factory.Identifier("$saved")
	before := append(receiver.Before(), sliceVariable(context, tsgo.NodeFlagsConst, slice.Text(), receiver.Value()))
	get := func(index tsgo.Expression) tsgo.Expression {
		return sliceCall(context, slice, runtimeslice.MemberName(runtimeslice.MemberGet), index)
	}
	switch element.Underlying().(type) {
	case *types.Struct, *types.Array:
		first, err := loadElement(context, nil, element, get(left))
		if err != nil {
			return nil, nil, err
		}
		second, err := loadElement(context, nil, element, get(right))
		if err != nil {
			return nil, nil, err
		}
		copied, err := context.Values().Transfer(context.WithRole(api.RoleSliceElement), nil, element, element, api.ValueTransferCopy, first)
		if err != nil {
			return nil, nil, err
		}
		firstWrite, err := context.StableAssignments().AssignStable(context, nil, element, first.Value(), second)
		if err != nil {
			return nil, nil, err
		}
		secondWrite, err := context.StableAssignments().AssignStable(context, nil, element, second.Value(), api.DirectExpression(saved))
		if err != nil {
			return nil, nil, err
		}
		before = append(before, copied.Before()...)
		before = append(before, sliceVariable(context, tsgo.NodeFlagsConst, saved.Text(), copied.Value()))
		for _, write := range []api.ExpressionEmission{firstWrite, secondWrite} {
			before = append(before, write.Before()...)
			before = append(before, factory.ExpressionStatement(write.Value()))
		}
		return before, api.CombineRequests(receiver.Requests(), copied.Requests(), firstWrite.Requests(), secondWrite.Requests()), nil
	}
	set := func(index, value tsgo.Expression) tsgo.Statement {
		return factory.ExpressionStatement(sliceCall(context, slice, runtimeslice.MemberName(runtimeslice.MemberSet), index, value))
	}
	return append(before, sliceVariable(context, tsgo.NodeFlagsConst, saved.Text(), get(left)),
		set(left, get(right)), set(right, saved)), receiver.Requests(), nil
}

package capability

import (
	"go/constant"
	"go/types"
	"math"

	"github.com/tsoniclang/gotots/internal/emit/api"
	constantvalue "github.com/tsoniclang/gotots/internal/emit/constant"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

func emitLayout(
	context api.Context,
	selection api.GenericOperationSelection,
	signature *types.Signature,
	arguments []tsgo.Expression,
) (api.ExpressionEmission, error) {
	operation := selection.Operation()
	if len(arguments) != 1 || signature.Params().Len() != 1 || signature.Results().Len() != 1 ||
		!types.Identical(signature.Results().At(0).Type(), types.Typ[types.Uintptr]) {
		return api.ExpressionEmission{}, shapeError(context, operation)
	}
	witness, ok := types.Unalias(signature.Params().At(0).Type()).(*types.Pointer)
	if !ok || api.ContainsGenericTypeParameter(witness.Elem()) {
		return api.ExpressionEmission{}, shapeError(context, operation)
	}
	operand := witness.Elem()
	sizes := context.TypesSizes()
	var value int64
	switch operation {
	case api.GenericOperationSizeof:
		value = sizes.Sizeof(operand)
	case api.GenericOperationAlignof:
		value = sizes.Alignof(operand)
	case api.GenericOperationOffsetof:
		value = fieldOffset(sizes, operand, selection.FieldPath())
	default:
		return api.ExpressionEmission{}, shapeError(context, operation)
	}
	if value < 0 {
		return api.ExpressionEmission{}, invariant(context, "concrete Go layout is not representable")
	}
	return constantvalue.EmitValue(context, nil, types.Typ[types.Uintptr], constant.MakeInt64(value))
}

func fieldOffset(sizes types.Sizes, receiver types.Type, path []int) int64 {
	if pointer, ok := receiver.Underlying().(*types.Pointer); ok {
		receiver = pointer.Elem()
	}
	var offset int64
	for _, index := range path {
		record, ok := receiver.Underlying().(*types.Struct)
		if !ok || index < 0 || index >= record.NumFields() {
			return -1
		}
		fields := make([]*types.Var, index+1)
		for position := range fields {
			fields[position] = record.Field(position)
		}
		next := sizes.Offsetsof(fields)[index]
		if next < 0 || next > math.MaxInt64-offset {
			return -1
		}
		offset += next
		receiver = fields[index].Type()
	}
	return offset
}

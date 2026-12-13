package compositeliteral

import (
	"go/ast"
	"go/types"

	"github.com/tsoniclang/gotots/internal/emit/api"
	"github.com/tsoniclang/gotots/internal/emit/value/structconstruction"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

func groupFields(
	context api.Context,
	children api.ChildEmitter,
	source *ast.CompositeLit,
	elements []element,
) ([]tsgo.Statement, []element, error) {
	promoted := false
	for _, item := range elements {
		if len(item.path) > 1 {
			promoted = true
			break
		}
	}
	if !promoted {
		return nil, elements, nil
	}
	groups := make(map[int][]int)
	order := make([]int, 0, len(elements))
	captureThrough := -1
	for position, item := range elements {
		index := item.path[0].Index()
		group := groups[index]
		if len(group) == 0 {
			order = append(order, index)
		} else if index != order[len(order)-1] {
			captureThrough = position
		}
		groups[index] = append(group, position)
	}
	var before []tsgo.Statement
	if captureThrough >= 0 && context.EvaluationOrder() == api.EvaluationOrderPreserveGo {
		var err error
		before, err = captureElements(context, elements[:captureThrough+1])
		if err != nil {
			return nil, nil, err
		}
	}
	result := make([]element, 0, len(order))
	for _, index := range order {
		group := groups[index]
		first := elements[group[0]]
		if len(first.path) == 1 {
			result = append(result, first)
			continue
		}
		fieldType := types.Unalias(first.path[0].Selected().Type())
		structure, ok := fieldType.Underlying().(*types.Struct)
		if !ok {
			return nil, nil, &api.InvariantError{Role: context.Role(), Reason: "promoted literal path leaves a struct"}
		}
		named, _ := fieldType.(*types.Named)
		nested := make([]element, 0, len(group))
		for _, position := range group {
			child := elements[position]
			child.path = child.path[1:]
			nested = append(nested, child)
		}
		value, err := construct(context, children, source, named, structure, nested)
		if err != nil {
			return nil, nil, err
		}
		result = append(result, element{path: first.path[:1], source: source, value: value})
	}
	return before, result, nil
}

func captureElements(context api.Context, elements []element) ([]tsgo.Statement, error) {
	before := make([]tsgo.Statement, 0, len(elements))
	for index, item := range elements {
		var captured tsgo.Expression
		var err error
		before, captured, err = structconstruction.CaptureField(context, before, item.value)
		if err != nil {
			return nil, err
		}
		elements[index].value = api.DirectExpression(captured, item.value.Requests()...)
	}
	return before, nil
}

package instance

import (
	"go/ast"
	"go/types"

	"github.com/tsoniclang/gotots/internal/emit/api"
)

func MethodSelector(info api.TypeInfoView, expression ast.Expr) (*ast.SelectorExpr, *types.Selection) {
	base := callableBase(expression)
	selector, ok := base.(*ast.SelectorExpr)
	if !ok {
		return nil, nil
	}
	selected := info.SelectionOf(selector)
	if selected == nil || selected.Kind() == types.FieldVal {
		return nil, nil
	}
	if base != expression {
		if _, ok := info.InstanceOf(selector.Sel); !ok {
			return nil, nil
		}
	}
	return selector, selected
}

func MethodEvidence(info api.TypeInfoView, selector *ast.SelectorExpr, method *types.Func) (*types.Signature, api.TypeArgumentList, bool) {
	if method == nil || selector == nil || info.UseOf(selector.Sel) != method {
		return nil, api.TypeArgumentList{}, false
	}
	selected := method.Signature()
	if selected.Recv() == nil {
		return nil, api.TypeArgumentList{}, false
	}
	if selected.TypeParams().Len() == 0 {
		return selected, api.TypeArgumentList{}, true
	}
	instance, ok := info.InstanceOf(selector.Sel)
	signature, valid := instance.Type.(*types.Signature)
	if !ok || !valid || signature.Recv() == nil || signature.TypeParams().Len() != 0 ||
		instance.TypeArgs.Len() != selected.TypeParams().Len() {
		return nil, api.TypeArgumentList{}, false
	}
	selection := info.SelectionOf(selector)
	if selection == nil || selection.Obj() != method {
		return nil, api.TypeArgumentList{}, false
	}
	expected := selected.Recv().Type()
	if selection.Kind() == types.MethodExpr {
		expected = selection.Recv()
	}
	if !types.Identical(signature.Recv().Type(), expected) {
		return nil, api.TypeArgumentList{}, false
	}
	if selection.Kind() == types.MethodExpr {
		signature = types.NewSignatureType(selected.Recv(), nil, nil, signature.Params(), signature.Results(), signature.Variadic())
	}
	return signature, instance.TypeArgs, true
}

func callableBase(source ast.Expr) ast.Expr {
	switch selected := source.(type) {
	case *ast.IndexExpr:
		return ast.Unparen(selected.X)
	case *ast.IndexListExpr:
		return ast.Unparen(selected.X)
	}
	return source
}

func FunctionEvidence(
	info api.TypeInfoView,
	source ast.Expr,
) (*types.Func, api.TypeInstance, bool) {
	if !info.Valid() || source == nil {
		return nil, api.TypeInstance{}, false
	}
	base := callableBase(source)
	var identifier *ast.Ident
	switch selected := base.(type) {
	case *ast.Ident:
		identifier = selected
	case *ast.SelectorExpr:
		if info.SelectionOf(selected) != nil {
			return nil, api.TypeInstance{}, false
		}
		identifier = selected.Sel
	default:
		return nil, api.TypeInstance{}, false
	}
	instance, instantiated := info.InstanceOf(identifier)
	owner, function := info.UseOf(identifier).(*types.Func)
	if !instantiated || !function || owner.Origin() == nil {
		return nil, api.TypeInstance{}, false
	}
	return owner.Origin(), instance, true
}

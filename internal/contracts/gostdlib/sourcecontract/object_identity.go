package sourcecontract

import (
	"go/types"

	environmentcontract "github.com/tsoniclang/gotots/internal/contracts/environment"
	"github.com/tsoniclang/gotots/internal/contracts/gostdlib"
)

func ObjectIdentity(object types.Object) (string, error) {
	if object == types.Universe.Lookup("error") {
		return gostdlib.LanguageErrorInterfaceIdentity, nil
	}
	contract, err := environmentcontract.Describe(object)
	if err != nil {
		return "", err
	}
	return contract.Identity(), nil
}

func CanonicalProfileObject(object types.Object, adapterInterface types.Type, pointerFactory bool) (types.Type, bool) {
	if object == nil || object.Pkg() == nil || object.Parent() != object.Pkg().Scope() {
		return nil, false
	}
	if adapterInterface == nil {
		variable, ok := object.(*types.Var)
		return object.Type(), ok && !variable.IsField() && !pointerFactory
	}
	declaration, ok := object.(*types.TypeName)
	if !ok || declaration.IsAlias() {
		return nil, false
	}
	concrete, ok := declaration.Type().(*types.Named)
	if !ok || concrete.TypeParams().Len() != 0 || types.IsInterface(concrete) {
		return nil, false
	}
	target, ok := adapterInterface.(*types.Named)
	if !ok || target.TypeParams().Len() != 0 {
		return nil, false
	}
	contract, ok := target.Underlying().(*types.Interface)
	var source types.Type = concrete
	if pointerFactory {
		if _, record := concrete.Underlying().(*types.Struct); !record {
			return nil, false
		}
		source = types.NewPointer(concrete)
	}
	return source, ok && types.Implements(source, contract)
}

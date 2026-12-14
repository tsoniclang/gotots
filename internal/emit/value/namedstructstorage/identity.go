package namedstructstorage

import (
	"go/types"

	"github.com/tsoniclang/gotots/internal/emit/api"
)

func Identity(context api.Context, sourceType types.Type) (bool, error) {
	return identityRecord(context, sourceType, make(map[types.Type]bool))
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

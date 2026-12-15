package api

import (
	"fmt"
	"go/types"
	"slices"

	"github.com/tsoniclang/gotots/internal/contracts/gostdlib"
	"github.com/tsoniclang/gotots/internal/emit/api/enclosingindex"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

type GoRuntimeType uint8

const (
	GoRuntimeTypeInvalid GoRuntimeType = iota
	GoRuntimeTypeBuiltinError
	GoRuntimeTypeError
	GoRuntimeTypePanicNilError
	GoRuntimeTypePanicNilPointer
)

func (k GoRuntimeType) Valid() bool {
	return k == GoRuntimeTypeBuiltinError ||
		k == GoRuntimeTypeError ||
		k == GoRuntimeTypePanicNilError ||
		k == GoRuntimeTypePanicNilPointer
}

type GoRuntimeContract interface {
	Owns(*types.Package) bool
	Classify(types.Type) GoRuntimeType
}

func (c Context) WithGoRuntimeContract(contract GoRuntimeContract) Context {
	if contract == nil {
		panic("Go runtime contract is nil")
	}
	c.goRuntime = contract
	return c
}

func (c Context) GoRuntimeType(sourceType types.Type) GoRuntimeType {
	if c.goRuntime == nil {
		return GoRuntimeTypeInvalid
	}
	return c.goRuntime.Classify(sourceType)
}

type enclosingIndexBinding struct {
	factory NameReference
	local   string
}

func (c Context) WithEnclosingIndex() Context {
	c.enclosingIndex = &enclosingIndexBinding{}
	return c
}

func (c Context) EnclosingIndex() (NameReference, bool, error) {
	binding := c.enclosingIndex
	if binding == nil {
		return NameReference{}, false, nil
	}
	if binding.local == "" {
		names, ok := c.Names().(ImplementationNames)
		if !ok {
			return NameReference{}, false, &InvariantError{Role: c.Role(), Reason: "enclosing index requires module names"}
		}
		factory, err := names.ImplementationImport(enclosingindex.Module, enclosingindex.Export)
		if err != nil {
			return NameReference{}, false, err
		}
		local, err := c.Names().Temporary(TemporaryEnclosingIndex)
		if err != nil {
			return NameReference{}, false, err
		}
		binding.factory, binding.local = factory, local
	}
	reference, err := NewNameReference(binding.local, binding.factory.Requests()...)
	return reference, true, err
}

func (c Context) EnclosingIndexDeclaration() tsgo.Statement {
	binding := c.enclosingIndex
	if binding == nil || binding.local == "" {
		return nil
	}
	return enclosingindex.Declaration(c.Factory(), binding.local, binding.factory.Expression(c.Factory()))
}

type GeneratedArtifactKind uint8

const (
	GeneratedArtifactInvalid                        GeneratedArtifactKind = 0
	GeneratedArtifactAnonymousStruct                GeneratedArtifactKind = 1
	GeneratedArtifactMapSpecialization              GeneratedArtifactKind = 2
	GeneratedArtifactInterfaceAdapter               GeneratedArtifactKind = 3
	GeneratedArtifactAnonymousInterface             GeneratedArtifactKind = 4
	GeneratedArtifactInterfaceMethodToken           GeneratedArtifactKind = 5
	GeneratedArtifactInterfaceDynamicTypeToken      GeneratedArtifactKind = 6
	GeneratedArtifactGenericCapability              GeneratedArtifactKind = 7
	GeneratedArtifactCallableABI                    GeneratedArtifactKind = 8
	GeneratedArtifactInterfaceMethodCallable        GeneratedArtifactKind = 9
	GeneratedArtifactProviderInterfaceBridge        GeneratedArtifactKind = 11
	GeneratedArtifactProviderStatefulRepresentation GeneratedArtifactKind = 12
	GeneratedArtifactDeferredCallableRegistry       GeneratedArtifactKind = 13
	GeneratedArtifactGenericConcretization          GeneratedArtifactKind = 14
	GeneratedArtifactReflectionType                 GeneratedArtifactKind = 15
)

func (k GeneratedArtifactKind) Valid() bool {
	return k == GeneratedArtifactAnonymousStruct ||
		k == GeneratedArtifactMapSpecialization ||
		k == GeneratedArtifactInterfaceAdapter ||
		k == GeneratedArtifactAnonymousInterface ||
		k == GeneratedArtifactInterfaceMethodToken ||
		k == GeneratedArtifactInterfaceDynamicTypeToken ||
		k == GeneratedArtifactGenericCapability ||
		k == GeneratedArtifactCallableABI ||
		k == GeneratedArtifactInterfaceMethodCallable ||
		k == GeneratedArtifactProviderInterfaceBridge ||
		k == GeneratedArtifactProviderStatefulRepresentation ||
		k == GeneratedArtifactDeferredCallableRegistry ||
		k == GeneratedArtifactGenericConcretization ||
		k == GeneratedArtifactReflectionType
}

type GeneratedArtifactPlacement uint8

const (
	GeneratedArtifactPlacementInvalid GeneratedArtifactPlacement = iota
	GeneratedArtifactPlacementCompilation
	GeneratedArtifactPlacementLexical
	GeneratedArtifactPlacementContract
)

func (p GeneratedArtifactPlacement) Valid() bool {
	return p == GeneratedArtifactPlacementCompilation ||
		p == GeneratedArtifactPlacementLexical ||
		p == GeneratedArtifactPlacementContract
}

type GeneratedArtifact struct {
	kind            GeneratedArtifactKind
	sourceType      types.Type
	artifact        string
	targetName      string
	placement       GeneratedArtifactPlacement
	outputPath      string
	lexicalOwner    ArtifactOwner
	anchor          *types.TypeName
	generic         GenericOperationSelection
	runtime         RuntimeSymbol
	concretization  *GenericConcretization
	reflectionType  *types.TypeName
	providerProfile []gostdlib.ProviderCallableProfileInterface
}

func NewCompilationProviderProfileBridgeArtifact(
	sourceType *types.Named,
	profile []gostdlib.ProviderCallableProfileInterface,
	artifact string,
	targetName string,
	outputPath string,
) (*GeneratedArtifact, error) {
	if !validGeneratedArtifactType(
		GeneratedArtifactProviderInterfaceBridge,
		sourceType,
	) || len(profile) == 0 || artifact == "" || targetName == "" ||
		outputPath == "" {
		return nil, &RootRequestError{
			Reason: "compilation provider-profile bridge artifact is invalid",
		}
	}
	for _, selected := range profile {
		if !selected.Valid() {
			return nil, &RootRequestError{
				Reason: "compilation provider-profile bridge contract is invalid",
			}
		}
	}
	return &GeneratedArtifact{
		kind:            GeneratedArtifactProviderInterfaceBridge,
		sourceType:      sourceType,
		artifact:        artifact,
		targetName:      targetName,
		placement:       GeneratedArtifactPlacementCompilation,
		outputPath:      outputPath,
		providerProfile: slices.Clone(profile),
	}, nil
}

func NewReflectionTypeArtifact(
	sourceType types.Type,
	reflectionType *types.TypeName,
	artifact string,
	targetName string,
	outputPath string,
	owner ArtifactOwner,
	anchor *types.TypeName,
) (*GeneratedArtifact, error) {
	if reflectionType == nil || reflectionType.IsAlias() {
		return nil, &RootRequestError{Reason: "reflection-type artifact is invalid"}
	}
	contract, ok := reflectionType.Type().Underlying().(*types.Interface)
	if !ok || !contract.Complete().IsMethodSet() {
		return nil, &RootRequestError{Reason: "reflection-type contract is invalid"}
	}
	result := &GeneratedArtifact{
		kind:           GeneratedArtifactReflectionType,
		sourceType:     sourceType,
		artifact:       artifact,
		targetName:     targetName,
		placement:      GeneratedArtifactPlacementCompilation,
		outputPath:     outputPath,
		reflectionType: reflectionType,
		lexicalOwner:   owner,
		anchor:         anchor,
	}
	if anchor != nil {
		result.placement = GeneratedArtifactPlacementLexical
	}
	if !result.Valid() {
		return nil, &RootRequestError{Reason: "reflection-type placement or type is invalid"}
	}
	return result, nil
}

func NewCompilationGeneratedArtifact(
	kind GeneratedArtifactKind,
	sourceType types.Type,
	artifact string,
	targetName string,
	outputPath string,
) (*GeneratedArtifact, error) {
	if kind == GeneratedArtifactGenericCapability ||
		kind == GeneratedArtifactCallableABI ||
		kind == GeneratedArtifactInterfaceMethodCallable ||
		kind == GeneratedArtifactInterfaceMethodToken ||
		!validGeneratedArtifactType(kind, sourceType) ||
		artifact == "" ||
		targetName == "" ||
		outputPath == "" {
		return nil, &RootRequestError{
			Reason: "compilation generated artifact is invalid",
		}
	}
	return &GeneratedArtifact{
		kind:       kind,
		sourceType: sourceType,
		artifact:   artifact,
		targetName: targetName,
		placement:  GeneratedArtifactPlacementCompilation,
		outputPath: outputPath,
	}, nil
}

func NewCompilationInterfaceMethodTokenArtifact(
	signature *types.Signature,
	artifact string,
	targetName string,
	outputPath string,
	runtime RuntimeSymbol,
) (*GeneratedArtifact, error) {
	if !validGeneratedArtifactType(
		GeneratedArtifactInterfaceMethodToken,
		signature,
	) ||
		ContainsGenericTypeParameter(signature) ||
		artifact == "" ||
		targetName == "" ||
		outputPath == "" ||
		!validInterfaceMethodRuntime(runtime) {
		return nil, &RootRequestError{
			Reason: "compilation interface-method-token artifact is invalid",
		}
	}
	return &GeneratedArtifact{
		kind:       GeneratedArtifactInterfaceMethodToken,
		sourceType: signature,
		artifact:   artifact,
		targetName: targetName,
		placement:  GeneratedArtifactPlacementCompilation,
		outputPath: outputPath,
		runtime:    runtime,
	}, nil
}

func NewContractGeneratedArtifact(
	kind GeneratedArtifactKind,
	sourceType types.Type,
	artifact string,
	targetName string,
) (*GeneratedArtifact, error) {
	if (kind != GeneratedArtifactCallableABI &&
		kind != GeneratedArtifactInterfaceMethodCallable) ||
		!validGeneratedArtifactType(kind, sourceType) ||
		artifact == "" ||
		targetName == "" {
		return nil, &RootRequestError{
			Reason: "contract generated artifact is invalid",
		}
	}
	return &GeneratedArtifact{
		kind:       kind,
		sourceType: sourceType,
		artifact:   artifact,
		targetName: targetName,
		placement:  GeneratedArtifactPlacementContract,
	}, nil
}

func NewLexicalGeneratedArtifact(
	kind GeneratedArtifactKind,
	sourceType types.Type,
	artifact string,
	targetName string,
	lexicalOwner ArtifactOwner,
	anchor *types.TypeName,
) (*GeneratedArtifact, error) {
	sourcePackage := lexicalOwner.Package()
	_, sourceOwned := lexicalOwner.Source()
	_, _, initializerOwned := lexicalOwner.PackageInitializer()
	if kind == GeneratedArtifactInterfaceDynamicTypeToken || kind == GeneratedArtifactGenericCapability ||
		kind == GeneratedArtifactCallableABI ||
		kind == GeneratedArtifactInterfaceMethodCallable ||
		!validGeneratedArtifactType(kind, sourceType) ||
		artifact == "" ||
		targetName == "" ||
		(!sourceOwned && !initializerOwned) ||
		anchor == nil ||
		sourcePackage == nil ||
		anchor.Pkg() != sourcePackage ||
		anchor.Parent() == nil ||
		anchor.Parent() == anchor.Pkg().Scope() {
		return nil, &RootRequestError{
			Reason: "lexical generated artifact is invalid",
		}
	}
	return &GeneratedArtifact{
		kind:         kind,
		sourceType:   sourceType,
		artifact:     artifact,
		targetName:   targetName,
		placement:    GeneratedArtifactPlacementLexical,
		lexicalOwner: lexicalOwner,
		anchor:       anchor,
	}, nil
}

func NewCompilationGenericCapabilityArtifact(
	selection GenericOperationSelection,
	signature *types.Signature,
	artifact string,
	targetName string,
	outputPath string,
) (*GeneratedArtifact, error) {
	if !selection.Valid() ||
		!validGenericOperationSignature(signature) ||
		artifact == "" ||
		targetName == "" ||
		outputPath == "" {
		return nil, &RootRequestError{
			Reason: "compilation generic-capability artifact is invalid",
		}
	}
	return &GeneratedArtifact{
		kind:       GeneratedArtifactGenericCapability,
		sourceType: signature,
		artifact:   artifact,
		targetName: targetName,
		placement:  GeneratedArtifactPlacementCompilation,
		outputPath: outputPath,
		generic:    selection,
	}, nil
}

func NewCompilationGenericConcretizationArtifact(
	concretization *GenericConcretization,
	artifact string,
	targetName string,
	outputPath string,
) (*GeneratedArtifact, error) {
	if !concretization.Valid() ||
		concretization.Placement() != GeneratedArtifactPlacementCompilation ||
		artifact == "" || targetName == "" || outputPath == "" {
		return nil, &RootRequestError{
			Reason: "compilation generic-concretization artifact is invalid",
		}
	}
	return &GeneratedArtifact{
		kind:           GeneratedArtifactGenericConcretization,
		sourceType:     concretization.Signature(),
		artifact:       artifact,
		targetName:     targetName,
		placement:      GeneratedArtifactPlacementCompilation,
		outputPath:     outputPath,
		concretization: concretization,
	}, nil
}

func NewLexicalGenericConcretizationArtifact(
	concretization *GenericConcretization,
	artifact string,
	targetName string,
) (*GeneratedArtifact, error) {
	if !concretization.Valid() ||
		concretization.Placement() != GeneratedArtifactPlacementLexical ||
		artifact == "" || targetName == "" {
		return nil, &RootRequestError{
			Reason: "lexical generic-concretization artifact is invalid",
		}
	}
	return &GeneratedArtifact{
		kind:           GeneratedArtifactGenericConcretization,
		sourceType:     concretization.Signature(),
		artifact:       artifact,
		targetName:     targetName,
		placement:      GeneratedArtifactPlacementLexical,
		lexicalOwner:   concretization.LexicalOwner(),
		anchor:         concretization.LexicalAnchor(),
		concretization: concretization,
	}, nil
}

func NewLexicalGenericCapabilityArtifact(
	selection GenericOperationSelection,
	signature *types.Signature,
	artifact string,
	targetName string,
	lexicalOwner ArtifactOwner,
	anchor *types.TypeName,
) (*GeneratedArtifact, error) {
	sourcePackage := lexicalOwner.Package()
	_, sourceOwned := lexicalOwner.Source()
	_, _, initializerOwned := lexicalOwner.PackageInitializer()
	if !selection.Valid() ||
		!validGenericOperationSignature(signature) ||
		artifact == "" ||
		targetName == "" ||
		(!sourceOwned && !initializerOwned) ||
		anchor == nil ||
		sourcePackage == nil ||
		anchor.Pkg() != sourcePackage ||
		anchor.Parent() == nil ||
		anchor.Parent() == anchor.Pkg().Scope() {
		return nil, &RootRequestError{
			Reason: "lexical generic-capability artifact is invalid",
		}
	}
	return &GeneratedArtifact{
		kind:         GeneratedArtifactGenericCapability,
		sourceType:   signature,
		artifact:     artifact,
		targetName:   targetName,
		placement:    GeneratedArtifactPlacementLexical,
		lexicalOwner: lexicalOwner,
		anchor:       anchor,
		generic:      selection,
	}, nil
}

type GeneratedArtifactError struct {
	Artifact *GeneratedArtifact
	Cause    error
}

func (e *GeneratedArtifactError) Error() string {
	if e.Artifact == nil {
		return fmt.Sprintf("emit generated artifact: %v", e.Cause)
	}
	anchor := ""
	if selected := e.Artifact.LexicalAnchor(); selected != nil {
		anchor = ", lexical anchor " + selected.Name()
	}
	operation := ""
	if _, selected, ok := e.Artifact.GenericCapability(); ok {
		operation = ", operation " + selected.Operation().String()
	}
	sourceType := types.TypeString(
		e.Artifact.SourceType(),
		func(sourcePackage *types.Package) string {
			if sourcePackage == nil {
				return ""
			}
			return sourcePackage.Path()
		},
	)
	return fmt.Sprintf(
		"emit generated artifact %q (kind %d, key %s, type %s, placement %d%s%s): %v",
		e.Artifact.TargetName(),
		e.Artifact.Kind(),
		e.Artifact.ArtifactKey(),
		sourceType,
		e.Artifact.Placement(),
		anchor,
		operation,
		e.Cause,
	)
}

func (e *GeneratedArtifactError) Unwrap() error {
	return e.Cause
}

func WrapGeneratedArtifactError(
	artifact *GeneratedArtifact,
	err error,
) error {
	if err == nil {
		return nil
	}
	return &GeneratedArtifactError{Artifact: artifact, Cause: err}
}

func localTypeComponents(sourceType types.Type) []*types.TypeName {
	seen := make(map[*types.TypeName]struct{})
	var result []*types.TypeName
	collectLocalTypeComponents(sourceType, seen, &result)
	return result
}

func collectLocalTypeComponents(
	sourceType types.Type,
	seen map[*types.TypeName]struct{},
	result *[]*types.TypeName,
) {
	if sourceType == nil {
		return
	}
	sourceType = types.Unalias(sourceType)
	switch source := sourceType.(type) {
	case *types.Named:
		object := source.Obj()
		if object != nil && object.Pkg() != nil &&
			object.Parent() != object.Pkg().Scope() {
			if _, duplicate := seen[object]; !duplicate {
				seen[object] = struct{}{}
				*result = append(*result, object)
			}
		}
		for index := range source.TypeArgs().Len() {
			collectLocalTypeComponents(source.TypeArgs().At(index), seen, result)
		}
	case *types.Pointer:
		collectLocalTypeComponents(source.Elem(), seen, result)
	case *types.Slice:
		collectLocalTypeComponents(source.Elem(), seen, result)
	case *types.Array:
		collectLocalTypeComponents(source.Elem(), seen, result)
	case *types.Map:
		collectLocalTypeComponents(source.Key(), seen, result)
		collectLocalTypeComponents(source.Elem(), seen, result)
	case *types.Chan:
		collectLocalTypeComponents(source.Elem(), seen, result)
	case *types.Struct:
		for index := range source.NumFields() {
			collectLocalTypeComponents(source.Field(index).Type(), seen, result)
		}
	case *types.Signature:
		collectLocalTupleTypeComponents(source.Params(), seen, result)
		collectLocalTupleTypeComponents(source.Results(), seen, result)
	case *types.Interface:
		source = source.Complete()
		for index := range source.NumMethods() {
			collectLocalTypeComponents(source.Method(index).Type(), seen, result)
		}
	}
}

func collectLocalTupleTypeComponents(
	tuple *types.Tuple,
	seen map[*types.TypeName]struct{},
	result *[]*types.TypeName,
) {
	if tuple == nil {
		return
	}
	for index := range tuple.Len() {
		collectLocalTypeComponents(tuple.At(index).Type(), seen, result)
	}
}

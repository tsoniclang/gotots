package callableimplementation

import (
	"go/types"
	"path"
	"slices"

	implementationcontract "github.com/tsoniclang/gotots/internal/contracts/implementation"
	"github.com/tsoniclang/gotots/internal/emit/api"
	"github.com/tsoniclang/gotots/internal/load"
)

type BodySelection struct {
	Package      string
	Name         string
	Export       string
	Variant      Variant
	Dependencies []string
	Output       string
}

func Author(program *load.Program, compilation CompilationDocument, body BodySelection) (Document, error) {
	if program == nil || len(program.Roots()) != 1 {
		return Document{}, &Error{Operation: "author", Reason: "expected a single selected Go root"}
	}
	selected := program.Roots()[0]
	if body.Package != "" {
		selected = program.PackageByPath(body.Package)
	}
	if selected == nil || selected.Kind() != load.PackageSource {
		return Document{}, &Error{Operation: "author", Subject: body.Package, Reason: "selected source package is absent"}
	}
	callables, err := sourceCallables(selected)
	if err != nil {
		return Document{}, err
	}
	byName := make(map[string]string, len(callables))
	for identity, callable := range callables {
		name := callable.function.Name()
		if receiver := callable.function.Signature().Recv(); receiver != nil {
			receiverType := types.Unalias(receiver.Type())
			if pointer, ok := receiverType.(*types.Pointer); ok {
				receiverType = types.Unalias(pointer.Elem())
			}
			named, ok := receiverType.(*types.Named)
			if !ok {
				return Document{}, &Error{Operation: "author", Subject: identity, Reason: "receiver is not a named declaration"}
			}
			name = named.Obj().Name() + "." + name
		}
		byName[name] = identity
	}
	identity, found := byName[body.Name]
	if !found {
		return Document{}, &Error{Operation: "select callable", Subject: body.Name, Reason: "no declared function or method with a body in " + selected.Path()}
	}
	target := callables[identity]
	if body.Variant == VariantKernel && len(api.GenericDeclarationParameters(target.function)) == 0 {
		return Document{}, &Error{Operation: "select callable", Subject: body.Name, Reason: "kernel variant requires a generic declaration"}
	}
	dependencies := make([]string, len(body.Dependencies))
	for index, name := range body.Dependencies {
		dependency, ok := byName[name]
		if !ok {
			return Document{}, &Error{Operation: "select dependency", Subject: name, Reason: "no declared function or method with a body in " + selected.Path()}
		}
		dependencies[index] = dependency
	}
	slices.Sort(dependencies)
	build := program.BuildProfile()
	document := Document{
		SchemaVersion:       SchemaVersion,
		SourceProgramDigest: program.SourceDigest(),
		Package: PackageDocument{
			ImportPath: selected.Path(), ModulePath: selected.ModulePath(), ModuleVersion: selected.ModuleVersion(),
		},
		Build: BuildDocument{
			GoVersion: build.ToolchainVersion(), GOOS: build.GOOS(), GOARCH: build.GOARCH(),
			CGOEnabled: build.CgoEnabled(), BuildTags: build.Tags(),
		},
		Compilation: compilation,
		Source:      path.Base(body.Output),
		Output:      body.Output,
		Envelope:    implementationcontract.Envelope{Kind: implementationcontract.EnvelopeExact},
		Callables: []CallableDocument{{
			SourceIdentity: identity, SourceSignature: target.signature, SourceBodyDigest: target.bodyDigest,
			SourceDependencies: dependencies, Variant: body.Variant, Export: body.Export,
		}},
	}
	if err := validateDocument(document); err != nil {
		return Document{}, err
	}
	return document, nil
}

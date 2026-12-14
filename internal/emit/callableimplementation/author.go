package callableimplementation

import (
	"cmp"
	"fmt"
	"go/types"
	"path/filepath"
	"slices"
	"strings"

	"github.com/tsoniclang/gotots/internal/emit/api"
	"github.com/tsoniclang/gotots/internal/load"
	"github.com/tsoniclang/gotots/internal/output"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

type packageDeclarations struct {
	pkg        *load.Package
	byName     map[string]string
	byIdentity map[string]sourceCallable
}

func declarations(pkg *load.Package) (*packageDeclarations, error) {
	callables, err := sourceCallables(pkg)
	if err != nil {
		return nil, err
	}
	names := make(map[string]string, len(callables))
	for identity, callable := range callables {
		function := callable.function
		name := function.Name()
		if receiver := function.Signature().Recv(); receiver != nil {
			receiverType := types.Unalias(receiver.Type())
			pointer, isPointer := receiverType.(*types.Pointer)
			if isPointer {
				receiverType = types.Unalias(pointer.Elem())
			}
			named, ok := receiverType.(*types.Named)
			if !ok {
				return nil, &Error{Operation: "author", Subject: identity, Reason: "receiver is not a named declaration"}
			}
			owner := named.Obj().Name()
			if isPointer {
				owner = "(*" + owner + ")"
			}
			name = owner + "." + name
		}
		names[pkg.Path()+"#"+name] = identity
	}
	return &packageDeclarations{pkg: pkg, byName: names, byIdentity: callables}, nil
}

type moduleAuthor struct {
	program     *load.Program
	compilation CompilationDocument
	packages    map[string]*packageDeclarations
}

func (author moduleAuthor) lookup(selector string) (*packageDeclarations, error) {
	path, name, found := strings.Cut(selector, "#")
	if !found || path == "" || name == "" {
		return nil, fmt.Errorf("expected full Go import path#declaration, got %q", selector)
	}
	if decls := author.packages[path]; decls != nil {
		return decls, nil
	}
	pkg := author.program.PackageByPath(path)
	if pkg == nil || pkg.Kind() != load.PackageSource {
		return nil, fmt.Errorf("selected source package %q is absent", path)
	}
	decls, err := declarations(pkg)
	if err != nil {
		return nil, err
	}
	author.packages[path] = decls
	return decls, nil
}

func (author moduleAuthor) module(doc *Document, functions []tsgo.DocumentedFunction) error {
	var owner *packageDeclarations
	for _, function := range functions {
		var selector string
		var dependencies []string
		variant := VariantSource
		for _, tag := range function.Tags {
			fields := strings.Fields(tag.Text)
			switch tag.Name {
			case "go":
				if selector != "" || len(fields) == 0 || len(fields) > 2 || len(fields) == 2 && fields[1] != "kernel" {
					return fmt.Errorf("%s: expected one @go target and optional kernel", function.Name)
				}
				selector = fields[0]
				if len(fields) == 2 {
					variant = VariantKernel
				}
			case "goUses":
				if len(fields) != 1 {
					return fmt.Errorf("%s: expected one @goUses target", function.Name)
				}
				dependencies = append(dependencies, fields[0])
			}
		}
		if !function.Exported && selector == "" && len(dependencies) == 0 {
			continue
		}
		if !function.Exported || selector == "" {
			return fmt.Errorf("%s: @go must annotate each named function export and no private helper", function.Name)
		}
		decls, err := author.lookup(selector)
		if err != nil {
			return err
		}
		if owner != nil && owner != decls {
			return fmt.Errorf("one module must target a single Go package")
		}
		owner = decls
		identity, found := owner.byName[selector]
		if !found {
			return fmt.Errorf("no declared function or method with body matching %q", selector)
		}
		target := owner.byIdentity[identity]
		if variant == VariantKernel && len(api.GenericDeclarationParameters(target.function)) == 0 {
			return fmt.Errorf("%s: kernel requires a generic declaration", selector)
		}
		uses := make([]string, len(dependencies))
		for index, name := range dependencies {
			dependency, ok := owner.byName[name]
			if !ok {
				return fmt.Errorf("%s: no exact dependency %q in the same package", selector, name)
			}
			uses[index] = dependency
		}
		slices.Sort(uses)
		doc.Callables = append(doc.Callables, CallableDocument{SourceIdentity: identity, SourceSignature: target.signature, SourceBodyDigest: target.bodyDigest, SourceDependencies: uses, Variant: variant, Export: function.Name})
	}
	if owner == nil {
		return fmt.Errorf("no @go implementations")
	}
	pkg := owner.pkg
	build := author.program.BuildProfile()
	doc.SchemaVersion = SchemaVersion
	doc.SourceProgramDigest = author.program.SourceDigest()
	doc.Package = PackageDocument{ImportPath: pkg.Path(), ModulePath: pkg.ModulePath(), ModuleVersion: pkg.ModuleVersion()}
	doc.Build = BuildDocument{GoVersion: build.ToolchainVersion(), GOOS: build.GOOS(), GOARCH: build.GOARCH(), CGOEnabled: build.CgoEnabled(), BuildTags: build.Tags()}
	doc.Compilation = author.compilation
	doc.Output = output.CallableImplementationRootPath + "/" + filepath.ToSlash(doc.Source)
	slices.SortFunc(doc.Callables, func(left, right CallableDocument) int { return cmp.Compare(left.SourceIdentity, right.SourceIdentity) })
	return validateDocument(*doc)
}

package load

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"

	environmentcontract "github.com/tsoniclang/gotots/internal/contracts/environment"
	"github.com/tsoniclang/gotots/internal/toolchain"
)

type Request struct {
	Directory            string
	Pattern              string
	ContractDependencies bool
	BuildProfile         BuildProfile
	GoTool               toolchain.Go
	ToolCacheRoot        string
	Overlay              map[string][]byte
}

type File struct {
	path   string
	syntax *ast.File
}

type Package struct {
	path          string
	name          string
	modulePath    string
	moduleVersion string
	sourceRoot    string
	contractKey   string
	kind          PackageKind
	files         []File
	otherFiles    []string
	fileSet       *token.FileSet
	typesPackage  *types.Package
	typesInfo     *types.Info
	typesSizes    types.Sizes
	syntaxParents map[ast.Node]ast.Node
	embeds        map[*types.Var]EmbedValue
	program       *Program
}

type Program struct {
	roots               []*Package
	packages            []*Package
	environmentPackages []*Package
	byPath              map[string]*Package
	byTypes             map[*types.Package]*Package
	environmentByTypes  map[*types.Package]*Package
	buildProfile        BuildProfile
	goTool              toolchain.Go
	sourceDigest        string
}

type PackageKind uint8

const (
	PackageInvalid PackageKind = iota
	PackageSource
	PackageStandardLibraryContract
	PackageExternalContract
)

func (k PackageKind) Valid() bool {
	return k == PackageSource ||
		k == PackageStandardLibraryContract ||
		k == PackageExternalContract
}

func (k PackageKind) EnvironmentContract() bool {
	return k == PackageStandardLibraryContract ||
		k == PackageExternalContract
}

type Error struct {
	Pattern string
	Reason  string
}

func (e *Error) Error() string {
	if e.Pattern == "" {
		return "load Go package: " + e.Reason
	}
	return fmt.Sprintf("load Go package %q: %s", e.Pattern, e.Reason)
}

func One(ctx context.Context, request Request) (*Package, error) {
	program, err := Load(ctx, request)
	if err != nil {
		return nil, err
	}
	return program.roots[0], nil
}

func Load(ctx context.Context, request Request) (*Program, error) {
	if ctx == nil {
		return nil, &Error{Pattern: request.Pattern, Reason: "context is nil"}
	}
	if request.Directory == "" {
		return nil, &Error{Pattern: request.Pattern, Reason: "directory is empty"}
	}
	if request.Pattern == "" {
		return nil, &Error{Reason: "pattern is empty"}
	}
	selectedGo := request.GoTool
	var err error
	if !selectedGo.Valid() {
		cacheRoot := request.ToolCacheRoot
		if cacheRoot == "" {
			cacheRoot = filepath.Join(request.Directory, ".temp", "cache", "toolchain")
		}
		selectedGo, err = toolchain.ResolveGo("", cacheRoot)
		if err != nil {
			return nil, &Error{Pattern: request.Pattern, Reason: err.Error()}
		}
	}
	buildProfile, err := resolveBuildProfile(
		request.BuildProfile,
		selectedGo.Version(),
		selectedGo.DefaultGOOS(),
		selectedGo.DefaultGOARCH(),
	)
	if err != nil {
		return nil, err
	}
	fileSet := token.NewFileSet()
	loaded, err := GoPackages(selectedGo, buildProfile, PackageRequest{
		Context:   ctx,
		Directory: request.Directory,
		FileSet:   fileSet,
		Mode: packages.NeedName |
			packages.NeedFiles |
			packages.NeedCompiledGoFiles |
			packages.NeedImports |
			packages.NeedDeps |
			packages.NeedTypes |
			packages.NeedSyntax |
			packages.NeedTypesInfo |
			packages.NeedTypesSizes |
			packages.NeedModule |
			packages.NeedEmbedFiles |
			packages.NeedEmbedPatterns,
		Overlay: request.Overlay,
	}, request.Pattern)
	if err != nil {
		return nil, &Error{Pattern: request.Pattern, Reason: err.Error()}
	}
	if len(loaded) != 1 {
		return nil, &Error{
			Pattern: request.Pattern,
			Reason:  fmt.Sprintf("selected %d packages, want exactly 1", len(loaded)),
		}
	}
	if problems := packageProblems(loaded); len(problems) != 0 {
		return nil, &Error{Pattern: request.Pattern, Reason: strings.Join(problems, "; ")}
	}

	selectedSet := make(map[*packages.Package]struct{}, len(loaded))
	for _, root := range loaded {
		selectedSet[root] = struct{}{}
	}
	var sourcePackages []*packages.Package
	var environmentPackages []*packages.Package
	ownsSource := func(current *packages.Package) bool {
		_, selected := selectedSet[current]
		return selected ||
			current.Module == nil && environmentcontract.StandardLibrarySource(current.PkgPath) ||
			current.Module != nil && (!request.ContractDependencies || current.Module.Main)
	}
	packages.Visit(loaded, func(current *packages.Package) bool {
		if ownsSource(current) {
			sourcePackages = append(sourcePackages, current)
			return true
		}
		return false
	}, nil)
	packages.Visit(loaded, nil, func(current *packages.Package) {
		if ownsSource(current) {
			return
		}
		environmentPackages = append(environmentPackages, current)
	})
	sort.Slice(sourcePackages, func(left, right int) bool {
		return sourcePackages[left].PkgPath < sourcePackages[right].PkgPath
	})
	sort.Slice(environmentPackages, func(left, right int) bool {
		return environmentPackages[left].PkgPath <
			environmentPackages[right].PkgPath
	})

	program := &Program{
		packages: make([]*Package, 0, len(sourcePackages)),
		environmentPackages: make(
			[]*Package,
			0,
			len(environmentPackages),
		),
		byPath: make(
			map[string]*Package,
			len(sourcePackages)+len(environmentPackages),
		),
		byTypes: make(map[*types.Package]*Package, len(sourcePackages)),
		environmentByTypes: make(
			map[*types.Package]*Package,
			len(environmentPackages),
		),
		buildProfile: buildProfile,
		goTool:       selectedGo,
	}
	toolchainKey := currentToolchainKey(buildProfile)
	byLoaded := make(map[*packages.Package]*Package, len(sourcePackages))
	for _, current := range sourcePackages {
		if current.Module == nil {
			if !environmentcontract.StandardLibrarySource(current.PkgPath) ||
				current.Dir != filepath.Join(selectedGo.Root(), "src", filepath.FromSlash(current.PkgPath)) {
				return nil, &Error{
					Pattern: request.Pattern,
					Reason:  current.PkgPath + " is not a source-owned package of the selected toolchain",
				}
			}
		}
		sourcePackage, err := wrapPackage(
			request.Pattern,
			current,
			fileSet,
		)
		if err != nil {
			return nil, err
		}
		if _, duplicate := program.byPath[sourcePackage.path]; duplicate {
			return nil, &Error{
				Pattern: request.Pattern,
				Reason:  "duplicate package path " + sourcePackage.path,
			}
		}
		program.packages = append(program.packages, sourcePackage)
		program.byPath[sourcePackage.path] = sourcePackage
		program.byTypes[sourcePackage.typesPackage] = sourcePackage
		if current.Module == nil {
			sourcePackage.contractKey = toolchainKey
			sourcePackage.sourceRoot = filepath.Join(selectedGo.Root(), "src")
		}
		sourcePackage.program = program
		byLoaded[current] = sourcePackage
	}
	for _, current := range environmentPackages {
		kind := PackageStandardLibraryContract
		contractKey := toolchainKey
		if current.Module != nil {
			kind = PackageExternalContract
			contractKey = moduleContractKey(
				current.Module.Path,
				current.Module.Version,
			)
		}
		environmentPackage, err := wrapEnvironmentPackage(
			request.Pattern,
			current,
			fileSet,
			kind,
			contractKey,
		)
		if err != nil {
			return nil, err
		}
		if _, duplicate := program.byPath[environmentPackage.path]; duplicate {
			return nil, &Error{
				Pattern: request.Pattern,
				Reason:  "duplicate package path " + environmentPackage.path,
			}
		}
		program.environmentPackages = append(
			program.environmentPackages,
			environmentPackage,
		)
		program.byPath[environmentPackage.path] = environmentPackage
		program.environmentByTypes[environmentPackage.typesPackage] =
			environmentPackage
		environmentPackage.program = program
	}
	program.roots = make([]*Package, 0, len(loaded))
	for _, root := range loaded {
		sourcePackage := byLoaded[root]
		if sourcePackage == nil {
			return nil, &Error{
				Pattern: request.Pattern,
				Reason:  "selected package is absent from the source universe",
			}
		}
		program.roots = append(program.roots, sourcePackage)
	}
	program.sourceDigest, err = sealSourceSnapshot(
		request.Pattern,
		sourcePackages,
		buildProfile,
		selectedGo,
		request.Overlay,
	)
	if err != nil {
		return nil, err
	}
	return program, nil
}

func wrapEnvironmentPackage(
	pattern string,
	selected *packages.Package,
	fileSet *token.FileSet,
	kind PackageKind,
	contractKey string,
) (*Package, error) {
	if selected == nil ||
		selected.Fset != fileSet ||
		selected.Types == nil ||
		selected.TypesSizes == nil ||
		selected.PkgPath == "" ||
		selected.Name == "" ||
		!kind.EnvironmentContract() ||
		contractKey == "" {
		return nil, &Error{
			Pattern: pattern,
			Reason:  "environment package lacks coherent contract evidence",
		}
	}
	modulePath := ""
	moduleVersion := ""
	sourceRoot := ""
	if selected.Module != nil {
		modulePath = selected.Module.Path
		moduleVersion = selected.Module.Version
		sourceRoot = selected.Module.Dir
	}
	return &Package{
		path:          selected.PkgPath,
		name:          selected.Name,
		modulePath:    modulePath,
		moduleVersion: moduleVersion,
		sourceRoot:    sourceRoot,
		contractKey:   contractKey,
		kind:          kind,
		fileSet:       selected.Fset,
		typesPackage:  selected.Types,
		typesInfo:     &types.Info{},
		typesSizes:    selected.TypesSizes,
	}, nil
}

func currentToolchainKey(profile BuildProfile) string {
	key, err := environmentcontract.ToolchainKey(profile)
	if err != nil {
		panic(err)
	}
	return key
}

func moduleContractKey(modulePath string, moduleVersion string) string {
	digest := sha256.Sum256([]byte(modulePath + "\x00" + moduleVersion))
	return hex.EncodeToString(digest[:])
}

func wrapPackage(
	pattern string,
	selected *packages.Package,
	fileSet *token.FileSet,
) (*Package, error) {
	if selected.Fset != fileSet || selected.Types == nil ||
		selected.TypesInfo == nil || selected.TypesSizes == nil {
		return nil, &Error{
			Pattern: pattern,
			Reason:  "source-available package lacks coherent syntax or type evidence",
		}
	}
	if len(selected.Syntax) != len(selected.CompiledGoFiles) {
		return nil, &Error{
			Pattern: pattern,
			Reason: fmt.Sprintf(
				"syntax/file mismatch in %s: %d syntax trees for %d compiled files",
				selected.PkgPath,
				len(selected.Syntax),
				len(selected.CompiledGoFiles),
			),
		}
	}
	files := make([]File, len(selected.Syntax))
	for index := range selected.Syntax {
		files[index] = File{
			path:   selected.CompiledGoFiles[index],
			syntax: selected.Syntax[index],
		}
	}
	syntaxParents, err := buildSyntaxParents(files)
	if err != nil {
		return nil, &Error{
			Pattern: pattern,
			Reason:  selected.PkgPath + ": " + err.Error(),
		}
	}
	var modulePath string
	var moduleVersion string
	var sourceRoot string
	if selected.Module != nil {
		modulePath = selected.Module.Path
		moduleVersion = selected.Module.Version
		sourceRoot = selected.Module.Dir
	}
	embeds, err := resolvePackageEmbeds(selected)
	if err != nil {
		return nil, &Error{
			Pattern: pattern,
			Reason:  selected.PkgPath + ": " + err.Error(),
		}
	}
	return &Package{
		path:          selected.PkgPath,
		name:          selected.Name,
		modulePath:    modulePath,
		moduleVersion: moduleVersion,
		sourceRoot:    sourceRoot,
		kind:          PackageSource,
		files:         files,
		otherFiles:    slices.Clone(selected.OtherFiles),
		fileSet:       selected.Fset,
		typesPackage:  selected.Types,
		typesInfo:     selected.TypesInfo,
		typesSizes:    selected.TypesSizes,
		syntaxParents: syntaxParents,
		embeds:        embeds,
	}, nil
}

func packageProblems(roots []*packages.Package) []string {
	var problems []string
	packages.Visit(roots, nil, func(current *packages.Package) {
		for _, problem := range current.Errors {
			problems = append(problems, current.PkgPath+": "+problem.Msg)
		}
	})
	sort.Strings(problems)
	return problems
}

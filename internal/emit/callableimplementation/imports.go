package callableimplementation

import (
	"encoding/json"
	"go/types"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/tsoniclang/gotots/internal/emit/api"
	"github.com/tsoniclang/gotots/internal/emit/declaration/index"
	"github.com/tsoniclang/gotots/internal/emit/naming"
	"github.com/tsoniclang/gotots/internal/load"
	"github.com/tsoniclang/gotots/internal/output"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

type bindingInput struct {
	sourcePath   string
	outputPath   string
	sourceDigest string
}

type bindingOptions struct {
	NoResolve bool     `json:"noResolve"`
	NoLib     bool     `json:"noLib"`
	Types     []string `json:"types"`
}

func (prepared *Prepared) bindImplementations() (map[string]*tsgo.ImplementationBindings, error) {
	inputs := make([]bindingInput, len(prepared.modules))
	for position, module := range prepared.modules {
		inputs[position] = bindingInput{module.sourcePath, module.outputPath, module.sourceDigest}
	}
	client, err := tsgo.StartClientWithTool(prepared.tool, filepath.Dir(inputs[0].sourcePath))
	if err != nil {
		return nil, err
	}
	bindings, err := bindImplementationModules(client, inputs)
	closeErr := client.Close()
	if err != nil {
		return nil, err
	}
	return bindings, closeErr
}

func bindImplementationModules(client *tsgo.Client, inputs []bindingInput) (map[string]*tsgo.ImplementationBindings, error) {
	if len(inputs) == 0 {
		return nil, nil
	}
	files := make([]string, len(inputs))
	for index, input := range inputs {
		files[index] = input.sourcePath
	}
	config, err := json.Marshal(struct {
		Files   []string       `json:"files"`
		Options bindingOptions `json:"compilerOptions"`
	}{files, bindingOptions{NoResolve: true, NoLib: true, Types: []string{}}})
	if err != nil {
		return nil, err
	}
	root, err := os.MkdirTemp("", "gotots-imports-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(root)
	configPath := filepath.Join(root, "tsconfig.json")
	if err := os.WriteFile(configPath, config, 0o600); err != nil {
		return nil, err
	}
	project, err := client.OpenProject(configPath)
	if err != nil {
		return nil, err
	}
	if err := project.CheckImplementationSyntax(); err != nil {
		return nil, err
	}
	bindings := make(map[string]*tsgo.ImplementationBindings, len(inputs))
	for _, module := range inputs {
		selected, err := project.BindImplementation(module.sourcePath, module.sourceDigest)
		if err != nil {
			return nil, contractError("bind imports", module.outputPath, err)
		}
		bindings[module.outputPath] = selected
	}
	return bindings, nil
}

func materializeImplementationModules(client *tsgo.Client, root string, modules []StagedModule) error {
	var inputs []bindingInput
	for _, module := range modules {
		inputs = append(inputs, bindingInput{module.sourcePath, module.outputPath, module.sourceDigest})
	}
	bindings, err := bindImplementationModules(client, inputs)
	if err != nil {
		return err
	}
	for _, module := range modules {
		selected, err := bindings[module.outputPath].SelectedSource(client)
		if err != nil {
			return contractError("select implementation source", module.outputPath, err)
		}
		path := filepath.Join(root, filepath.FromSlash(module.outputPath))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return contractError("create implementation directory", path, err)
		}
		if err := os.WriteFile(path, []byte(selected), 0o644); err != nil {
			return contractError("write implementation source", path, err)
		}
	}
	return nil
}

type importedSymbol struct {
	module string
	export string
	member string
}

func (certificate *Certificate) BindReferences(registry *naming.Registry, sites []index.Site) (map[*types.Func][]api.RootRequest, error) {
	uses := make(map[importedSymbol][]*types.Func)
	modules := make(map[string]bool)
	implementations := certificate.Implementations()
	for _, consumer := range implementations {
		for _, link := range consumer.references {
			source := consumer.module.outputPath
			if link.Specifier != "" {
				if !strings.HasPrefix(link.Specifier, ".") || !strings.HasSuffix(link.Specifier, ".js") {
					continue
				}
				source = path.Join(path.Dir(source), strings.TrimSuffix(link.Specifier, ".js")+".ts")
			}
			modules[source] = true
			symbol := importedSymbol{module: source, export: link.Export}
			uses[symbol] = append(uses[symbol], consumer.function)
			if link.Member != "" {
				symbol.member = link.Member
				uses[symbol] = append(uses[symbol], consumer.function)
			}
		}
	}
	requests := make(map[*types.Func][]api.RootRequest)
	for _, selected := range implementations {
		symbol := importedSymbol{module: selected.module.outputPath, export: selected.export}
		if err := requestBinding(requests, uses[symbol], selected.function, api.ArtifactFacetCallableSignature); err != nil {
			return nil, err
		}
	}
	assemblies := make(map[*load.Package]string)
	for _, site := range sites {
		object := site.Object
		var facet api.ArtifactFacet
		owner := object
		var method *types.Func
		switch selected := object.(type) {
		case *types.Func:
			facet = api.ArtifactFacetCallableSignature
			if kind, ok := registry.SourceMethodTargetKind(selected); ok && selected.Signature().Recv() != nil && kind == api.MethodTargetClassMember {
				method = selected
				owner = api.MethodReceiverTypeName(method)
			}
		case *types.TypeName:
			facet = api.ArtifactFacetInstanceTypeSurface
		case *types.Const:
			facet = api.ArtifactFacetValueSurface
		default:
			continue
		}
		target, ok := registry.Target(owner)
		if !ok {
			continue
		}
		assembly := assemblies[site.Source]
		if assembly == "" {
			var err error
			assembly, err = output.PackageAssemblyPath(site.Source)
			if err != nil {
				return nil, err
			}
			assemblies[site.Source] = assembly
		}
		if !modules[target.SourcePath] && !modules[assembly] {
			continue
		}
		symbol := importedSymbol{module: target.SourcePath, export: target.Name}
		if method != nil {
			name, err := registry.DeclaredMethodName(method)
			if err != nil {
				return nil, err
			}
			symbol.member = name
		}
		consumers := uses[symbol]
		if owner.Exported() && assembly != target.SourcePath {
			symbol.module = assembly
			consumers = append(consumers, uses[symbol]...)
		}
		if err := requestBinding(requests, consumers, object, facet); err != nil {
			return nil, err
		}
	}
	return requests, nil
}

func requestBinding(requests map[*types.Func][]api.RootRequest, consumers []*types.Func, object types.Object, facet api.ArtifactFacet) error {
	if len(consumers) == 0 {
		return nil
	}
	request, err := api.NewArtifactDependencyRequest(object, facet)
	if err != nil {
		return err
	}
	for _, consumer := range consumers {
		if consumer != object {
			requests[consumer] = append(requests[consumer], request)
		}
	}
	return nil
}

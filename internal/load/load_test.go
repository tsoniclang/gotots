package load

import (
	"context"
	"go/ast"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/tsoniclang/gotots/internal/toolchain"
)

func TestLoadUsesExactSelectedGoExecutable(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell fixture is Unix-only")
	}
	realGo, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	logPath := filepath.Join(directory, "selected-go.log")
	t.Setenv("GOTOTS_TEST_GO_LOG", logPath)
	wrapper := filepath.Join(directory, "arbitrary-go-name")
	source := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"$GOTOTS_TEST_GO_LOG\"\nexec " +
		loadShellQuote(realGo) + " \"$@\"\n"
	if err := os.WriteFile(wrapper, []byte(source), 0o755); err != nil {
		t.Fatal(err)
	}
	selectedGo, err := toolchain.ResolveGo(
		wrapper,
		exactPackageToolCache(t),
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(logPath, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	projectDirectory := filepath.Join("..", "..", "testdata", "projects", "single-package")
	program, err := Load(context.Background(), Request{
		Directory: projectDirectory,
		Pattern:   ".",
		GoTool:    selectedGo,
	})
	if err != nil {
		t.Fatal(err)
	}
	if program.GoTool().Identity() != selectedGo.Identity() {
		t.Fatal("loaded program lost the selected Go tool identity")
	}
	invocations, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(invocations), "list") {
		t.Fatalf("selected Go executable did not service package loading:\n%s", invocations)
	}
}

func TestOneReturnsOneCoherentSyntaxAndTypeGraph(t *testing.T) {
	projectDirectory := filepath.Join("..", "..", "testdata", "projects", "single-package")
	loaded, err := One(context.Background(), Request{
		Directory: projectDirectory,
		Pattern:   ".",
	})
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Path() != "example.com/add" {
		t.Fatalf("package path = %q, want example.com/add", loaded.Path())
	}

	files := loaded.Files()
	if len(files) != 1 {
		t.Fatalf("syntax files = %d, want 1", len(files))
	}
	if filepath.Base(files[0].Path()) != "add.go" {
		t.Fatalf("source path = %q, want add.go", files[0].Path())
	}
	function, ok := files[0].Syntax().Decls[0].(*ast.FuncDecl)
	if !ok {
		t.Fatalf("first declaration = %T, want *ast.FuncDecl", files[0].Syntax().Decls[0])
	}
	signature, ok := loaded.TypesInfo().Defs[function.Name].Type().(*types.Signature)
	if !ok {
		t.Fatalf("definition for %s is not a function signature", function.Name.Name)
	}
	binary := function.Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.BinaryExpr)
	leftObject := loaded.TypesInfo().Uses[binary.X.(*ast.Ident)]
	rightObject := loaded.TypesInfo().Uses[binary.Y.(*ast.Ident)]
	if leftObject != signature.Params().At(0) || rightObject != signature.Params().At(1) {
		t.Fatal("parameter definitions and body uses do not share one go/types graph")
	}
	if width := loaded.TypesSizes().Sizeof(types.Typ[types.Int]); width != 4 && width != 8 {
		t.Fatalf("int width = %d bytes, want 4 or 8", width)
	}
}

func loadShellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
}

func TestOneFailsClosedOnTypeErrors(t *testing.T) {
	projectDirectory := filepath.Join("..", "..", "testdata", "projects", "type-error")
	_, err := One(context.Background(), Request{
		Directory: projectDirectory,
		Pattern:   ".",
	})
	if err == nil {
		t.Fatal("load succeeded for a package with a type error")
	}
	if _, ok := err.(*Error); !ok {
		t.Fatalf("error = %T, want *load.Error", err)
	}
}

func TestLoadRetainsExactEnvironmentContractPackages(t *testing.T) {
	project := t.TempDir()
	if err := os.WriteFile(
		filepath.Join(project, "go.mod"),
		[]byte("module example.com/environmentfixture\n\ngo 1.28\n"),
		0o644,
	); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		filepath.Join(project, "source.go"),
		[]byte(`package environmentfixture

import "context"

func Use(value context.Context) error { return value.Err() }
`),
		0o644,
	); err != nil {
		t.Fatal(err)
	}
	program, err := Load(context.Background(), Request{
		Directory: project,
		Pattern:   ".",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(program.Packages()) != 1 {
		t.Fatalf("source packages = %d, want 1", len(program.Packages()))
	}
	contract := program.PackageByPath("context")
	if contract == nil {
		t.Fatal("context environment contract is absent")
	}
	if contract.Kind() != PackageStandardLibraryContract ||
		len(contract.Files()) != 0 ||
		contract.Types() == nil ||
		contract.TypesSizes() == nil ||
		contract.ToolchainKey() == "" {
		t.Fatalf("context contract = %#v", contract)
	}
	if got := program.EnvironmentForTypes(contract.Types()); got != contract {
		t.Fatalf("environment identity lookup = %#v, want context contract", got)
	}
	if got := program.PackageForTypes(contract.Types()); got != nil {
		t.Fatalf("environment package leaked into source lookup: %#v", got)
	}
	if contract.Types().Scope().Lookup("Context") == nil {
		t.Fatal("context contract lost exact go/types declarations")
	}
	if program.PackageByPath("internal/strconv") != nil {
		t.Fatal("private dependency of an environment contract entered the source graph")
	}
	if err := os.WriteFile(filepath.Join(project, "number.go"), []byte(`package environmentfixture

import "strconv"

func Number(value string) (int, error) { return strconv.Atoi(value) }
`), 0o644); err != nil {
		t.Fatal(err)
	}
	withNumber, err := Load(context.Background(), Request{Directory: project, Pattern: "."})
	if err != nil {
		t.Fatal(err)
	}
	numbers := withNumber.PackageByPath("strconv")
	if numbers == nil || numbers.Kind() != PackageSource || numbers.ToolchainKey() == "" {
		t.Fatal("explicit strconv did not load as selected toolchain source")
	}
	for _, dependency := range numbers.Types().Imports() {
		switch dependency.Path() {
		case "internal/strconv", "internal/stringslite":
			nested := withNumber.PackageForTypes(dependency)
			if nested == nil || nested.ToolchainKey() != numbers.ToolchainKey() ||
				len(nested.Files()) == 0 || withNumber.EnvironmentForTypes(dependency) != nil {
				t.Fatalf("%s did not retain exclusive source ownership", dependency.Path())
			}
		}
	}
}

func TestLoadCanSelectExactExternalModuleContracts(t *testing.T) {
	project := t.TempDir()
	dependency := filepath.Join(project, "dependency")
	if err := os.MkdirAll(dependency, 0o755); err != nil {
		t.Fatal(err)
	}
	for path, content := range map[string]string{
		"go.mod": `module example.com/application

go 1.28

require example.com/dependency v1.2.3

replace example.com/dependency => ./dependency
`,
		"source.go": `package application

import "example.com/dependency"

func Use() dependency.Value { return dependency.New() }
`,
		"dependency/go.mod": `module example.com/dependency

go 1.28
`,
		"dependency/dependency.go": `package dependency

type Value struct{ Count int }

func New() Value { return Value{Count: 1} }
`,
	} {
		if err := os.WriteFile(
			filepath.Join(project, path),
			[]byte(content),
			0o644,
		); err != nil {
			t.Fatal(err)
		}
	}
	program, err := Load(context.Background(), Request{
		Directory:            project,
		Pattern:              ".",
		ContractDependencies: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(program.Packages()) != 1 {
		t.Fatalf("source packages = %d, want main module only", len(program.Packages()))
	}
	contract := program.PackageByPath("example.com/dependency")
	if contract == nil ||
		contract.Kind() != PackageExternalContract ||
		len(contract.Files()) != 0 ||
		contract.ExternalContractKey() == "" ||
		contract.ModulePath() != "example.com/dependency" ||
		contract.ModuleVersion() != "v1.2.3" {
		t.Fatalf("external contract = %#v", contract)
	}
	if program.EnvironmentForTypes(contract.Types()) != contract {
		t.Fatal("external contract lost exact go/types identity")
	}
}

func TestProgramRetainsOneCoherentSourceAvailableDependencyGraph(t *testing.T) {
	projectDirectory := filepath.Join("..", "..", "testdata", "projects", "demand-program")
	loaded, err := Load(context.Background(), Request{
		Directory: projectDirectory,
		Pattern:   "./api",
	})
	if err != nil {
		t.Fatal(err)
	}
	packages := loaded.Packages()
	if len(packages) != 3 {
		t.Fatalf("source-available packages = %d, want api, mathx, service", len(packages))
	}
	for index, path := range []string{
		"example.com/demand/api",
		"example.com/demand/mathx",
		"example.com/demand/service",
	} {
		if packages[index].Path() != path {
			t.Fatalf("package %d = %q, want %q", index, packages[index].Path(), path)
		}
		if packages[index].ModulePath() != "example.com/demand" ||
			packages[index].ModuleVersion() != "" {
			t.Fatalf(
				"package %s module = %s@%s",
				path,
				packages[index].ModulePath(),
				packages[index].ModuleVersion(),
			)
		}
	}
	if roots := loaded.Roots(); len(roots) != 1 ||
		roots[0].Path() != "example.com/demand/api" {
		t.Fatalf("roots = %v, want api", roots)
	}

	apiPackage := loaded.PackageByPath("example.com/demand/api")
	servicePackage := loaded.PackageByPath("example.com/demand/service")
	if apiPackage == nil || servicePackage == nil {
		t.Fatal("api or service package is absent")
	}
	var runDeclaration *ast.FuncDecl
	for _, declaration := range apiPackage.Files()[0].Syntax().Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if ok && function.Name.Name == "Run" {
			runDeclaration = function
			break
		}
	}
	if runDeclaration == nil {
		t.Fatal("Run declaration not found")
	}
	result := runDeclaration.Body.List[0].(*ast.ReturnStmt).Results[0].(*ast.BinaryExpr)
	call := result.X.(*ast.CallExpr)
	selector := call.Fun.(*ast.SelectorExpr)
	if apiPackage.TypesInfo().Uses[selector.Sel] !=
		servicePackage.Types().Scope().Lookup("Compute") {
		t.Fatal("cross-package selector does not share the loaded go/types object")
	}
	if loaded.PackageForTypes(servicePackage.Types()) != servicePackage {
		t.Fatal("types.Package reverse lookup did not preserve package identity")
	}
}

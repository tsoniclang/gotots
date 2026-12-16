package config

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/tsoniclang/gotots/internal/target/tsgo"
	"github.com/tsoniclang/gotots/internal/toolchain"
)

func TestLoadResolvesStrictProjectAndCLIOverrides(t *testing.T) {
	root := t.TempDir()
	configDirectory := filepath.Join(root, "project")
	writeProjectConfig(t, filepath.Join(configDirectory, "gotots.json"), `{
	  "schemaVersion": 6,
  "distribution": {"root": "../distribution"},
  "source": {"root": "../source", "package": "./cmd/app", "mode": "main"},
  "go": {"goos": "linux", "goarch": "amd64", "cgo": false, "tags": ["noasm"]},
  "tools": `+testToolsDocument(t)+`,
  "semantics": {"evaluationOrder": "direct"},
  "providers": {"standardLibrary": true, "externals": false},
	  "implementations": {
	    "certificationSources": ["implementations/core.d.ts"],
	    "packages": ["implementations/fast/contract.json"],
    "root": "implementations/hot"
  },
  "output": {"directory": "generated"}
}
`)
	execution := "assumptions.json"
	writeProjectConfig(t, filepath.Join(configDirectory, execution), `{
  "sourceProgramDigest": "`+strings.Repeat("c", 64)+`",
  "package": "./cmd/app", "mode": "main",
  "boundedIntegers": "native", "goroutines": "inline"
}`)
	output := "alternate"
	toolCache := filepath.Join(".temp", "cache", "selected-tools")
	project, err := Load(Request{
		ConfigPath: filepath.Join(configDirectory, "gotots.json"),
		Overrides: Overrides{
			ExecutionImplementation: &execution,
			OutputDirectory:         &output,
			ToolCacheRoot:           &toolCache,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if project.SourceRoot() != filepath.Join(root, "source") ||
		project.DistributionRoot() != filepath.Join(root, "distribution") ||
		project.OutputDirectory() != filepath.Join(configDirectory, "alternate") {
		t.Fatalf("resolved paths = %q, %q, %q", project.SourceRoot(), project.DistributionRoot(), project.OutputDirectory())
	}
	if project.PackagePattern() != "./cmd/app" || project.RootMode() != RootModeMain ||
		project.IntegerRepresentation().String() != "fixed64-bigint" || !project.InlineGoroutines() {
		t.Fatalf("resolved semantics are incorrect: %#v", project)
	}
	if got := project.BuildProfile().Tags(); !slices.Equal(got, []string{"noasm"}) {
		t.Fatalf("build tags = %v", got)
	}
	if !project.GoTool().Valid() || !project.TSGoTool().Valid() ||
		project.BuildProfile().ToolchainVersion() != project.GoTool().Version() {
		t.Fatal("resolved project did not retain one exact Go and TS-Go selection")
	}
	if project.ToolCacheRoot() != filepath.Join(configDirectory, toolCache) {
		t.Fatalf("tool cache = %q", project.ToolCacheRoot())
	}
	if got := project.PackageImplementations(); !slices.Equal(got, []string{
		filepath.Join(configDirectory, "implementations", "fast", "contract.json"),
	}) {
		t.Fatalf("package implementations = %v", got)
	}
	if got := project.ImplementationRoot(); got != filepath.Join(configDirectory, "implementations", "hot") {
		t.Fatalf("callable implementations = %v", got)
	}
	if got := project.ImplementationCertificationSources(); !slices.Equal(got, []string{
		filepath.Join(configDirectory, "implementations", "core.d.ts"),
	}) {
		t.Fatalf("implementation certification sources = %v", got)
	}
	if !project.StandardLibraryEnabled() || project.ExternalsEnabled() {
		t.Fatal("provider selection differs")
	}
}

func TestLoadDefaultsToolsAndBuildProfileFromSelectedGo(t *testing.T) {
	repository, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "gotots.json")
	writeProjectConfig(t, path, `{
	  "schemaVersion": 6,
  "distribution": {"root": `+quoteJSON(t, repository)+`},
  "source": {"root": ".", "package": ".", "mode": "main"},
  "go": {"cgo": false, "tags": []},
  "semantics": {"evaluationOrder": "direct"},
  "providers": {"standardLibrary": false, "externals": false},
  "implementations": {"packages": []},
  "output": {"directory": "generated"}
}
`)
	project, err := Load(Request{ConfigPath: path})
	if err != nil {
		t.Fatal(err)
	}
	if !project.GoTool().Valid() || !project.TSGoTool().Valid() {
		t.Fatal("default tool selection is invalid")
	}
	if project.BuildProfile().ToolchainVersion() != project.GoTool().Version() ||
		project.BuildProfile().GOOS() != project.GoTool().DefaultGOOS() ||
		project.BuildProfile().GOARCH() != project.GoTool().DefaultGOARCH() {
		t.Fatalf("default build profile did not come from selected Go: %#v", project.BuildProfile())
	}
}

func TestExecutionAssumptionsAreIndependentAndSourceBound(t *testing.T) {
	var selected document
	applyDefaults(&selected)
	digest := strings.Repeat("3", 64)
	for _, item := range []struct {
		domain string
		spawn  string
		layout string
	}{
		{"none", "inline", "bigint"},
		{"native", "reject", "fixed64-bigint"},
		{"all", "inline", "number"},
		{"all", "reject", "number"},
		{"none", "reject", ""},
		{"invalid", "inline", ""},
		{"native", "unknown", ""},
	} {
		selected.Implementations.Execution = &executionDocument{
			SourceProgramDigest: digest, Package: ".", Mode: RootModeMain,
			BoundedIntegers: item.domain, Goroutines: item.spawn,
		}
		contract, err := resolveExecution("", selected, nil)
		if item.layout == "" {
			if err == nil {
				t.Fatalf("accepted invalid declaration: %v", item)
			}
			continue
		}
		project := Project{execution: contract}
		if err != nil || project.IntegerRepresentation().String() != item.layout ||
			project.InlineGoroutines() != (item.spawn == "inline") || project.ExecutionSource() != digest {
			t.Fatalf("execution selection %v: %v", item, err)
		}
	}
	for _, invalid := range []executionDocument{
		{Package: "./other", Mode: RootModeMain, SourceProgramDigest: digest},
		{Package: ".", Mode: RootModeExported, SourceProgramDigest: digest},
		{Package: ".", Mode: RootModeMain, SourceProgramDigest: "abc"},
	} {
		invalid.BoundedIntegers, invalid.Goroutines = "native", "inline"
		selected.Implementations.Execution = &invalid
		if _, err := resolveExecution("", selected, nil); err == nil {
			t.Fatalf("accepted crossed execution declaration: %v", invalid)
		}
	}
}

func TestLoadRejectsCgoWithoutSelectedExternalToolContract(t *testing.T) {
	repository, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "gotots.json")
	writeProjectConfig(t, path, `{
	  "schemaVersion": 6,
  "distribution": {"root": `+quoteJSON(t, repository)+`},
  "source": {"root": ".", "package": ".", "mode": "main"},
  "go": {"cgo": true, "tags": []},
  "semantics": {"evaluationOrder": "direct"},
  "providers": {"standardLibrary": false, "externals": false},
  "implementations": {"packages": []},
  "output": {"directory": "generated"}
}
`)
	if _, err := Load(Request{ConfigPath: path}); err == nil ||
		!strings.Contains(err.Error(), "external-tool contract") {
		t.Fatalf("cgo selection error = %v", err)
	}
}

func TestLoadSelectsExternalImplementationContractsFromCLI(t *testing.T) {
	projectDirectory := t.TempDir()
	externalBundle := filepath.Join(t.TempDir(), "fast", "contract.json")
	path := filepath.Join(projectDirectory, "gotots.json")
	writeProjectConfig(t, path, `{
	  "schemaVersion": 6,
  "distribution": {"root": "distribution"},
  "source": {"root": "source", "package": ".", "mode": "main"},
  "go": {"goos": "`+runtime.GOOS+`", "goarch": "`+runtime.GOARCH+`", "cgo": false, "tags": []},
  "tools": `+testToolsDocument(t)+`,
  "semantics": {"evaluationOrder": "direct"},
  "providers": {"standardLibrary": false, "externals": false},
	  "implementations": {
	    "certificationSources": ["local/core.d.ts"],
	    "packages": ["local/package.json"],
    "root": "local/callables"
  },
  "output": {"directory": "output"}
}
`)
	project, err := Load(Request{
		ConfigPath: path,
		Overrides: Overrides{
			PackageImplementationsSet: true,
			PackageImplementations:    []string{externalBundle},
			ImplementationRoot:        new(externalBundle + ".callable"),
			CertificationSourcesSet:   true,
			CertificationSources:      []string{externalBundle + ".d.ts"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := project.PackageImplementations(); !slices.Equal(got, []string{externalBundle}) {
		t.Fatalf("package implementations = %v", got)
	}
	if got := project.ImplementationRoot(); got != externalBundle+".callable" {
		t.Fatalf("callable implementations = %v", got)
	}
	if got := project.ImplementationCertificationSources(); !slices.Equal(got, []string{externalBundle + ".d.ts"}) {
		t.Fatalf("implementation certification sources = %v", got)
	}
}

func TestLoadRejectsUnknownFieldAndVersion(t *testing.T) {
	for name, source := range map[string]string{
		"unknown":          `{"schemaVersion": 6,"surprise":true}`,
		"version":          `{"schemaVersion":2}`,
		"integer override": `{"schemaVersion":6,"semantics":{"integers":"number"}}`,
		"schema five":      `{"schemaVersion":5}`,
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "gotots.json")
			writeProjectConfig(t, path, source)
			if _, err := Load(Request{ConfigPath: path}); err == nil {
				t.Fatal("invalid project config was accepted")
			}
		})
	}
}

func TestLoadRejectsRemovedConfigurationWithMigrationDiagnostic(t *testing.T) {
	for _, testCase := range []struct {
		name    string
		payload string
		want    string
	}{
		{
			name:    "schema four",
			payload: `{"schemaVersion":4}`,
			want:    "schema 4 was replaced by schema 6",
		},
		{
			name:    "manual callables",
			payload: `{"schemaVersion":6,"implementations":{"callables":[]}}`,
			want:    "callables",
		},
		{
			name:    "schema three",
			payload: `{"schemaVersion":3}`,
			want:    "schema 3 was replaced by schema 6",
		},
		{
			name:    "schema two",
			payload: `{"schemaVersion":2}`,
			want:    "schema 2 was replaced by schema 6",
		},
		{
			name:    "implementation bundles",
			payload: `{"schemaVersion": 6,"implementations":{"bundles":[]}}`,
			want:    "implementations.bundles",
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "gotots.json")
			writeProjectConfig(t, path, testCase.payload)
			_, err := Load(Request{ConfigPath: path})
			if err == nil || !strings.Contains(err.Error(), "migrate config") ||
				!strings.Contains(err.Error(), testCase.want) {
				t.Fatalf("migration error = %v", err)
			}
		})
	}
}

func TestLoadRejectsUnusedImplementationCertificationSources(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gotots.json")
	writeProjectConfig(t, path, `{
  "schemaVersion": 6,
  "distribution": {"root": "distribution"},
  "source": {"root": "source", "package": ".", "mode": "main"},
  "go": {"goos": "`+runtime.GOOS+`", "goarch": "`+runtime.GOARCH+`", "cgo": false, "tags": []},
  "tools": `+testToolsDocument(t)+`,
  "semantics": {"evaluationOrder": "direct"},
  "providers": {"standardLibrary": false, "externals": false},
  "implementations": {
    "certificationSources": ["core.d.ts"],
    "packages": []
  },
  "output": {"directory": "generated"}
}
`)
	_, err := Load(Request{ConfigPath: path})
	if err == nil || !strings.Contains(err.Error(), "no selected implementation consumer") {
		t.Fatalf("unused certification source error = %v", err)
	}
}

func TestSemanticDigestIgnoresOperationalRelocation(t *testing.T) {
	first := loadMinimalProject(t, filepath.Join(t.TempDir(), "one"), "out-a")
	second := loadMinimalProject(t, filepath.Join(t.TempDir(), "two"), "out-b")
	evidence := EvidenceDigests{
		Source:                  "source-digest",
		PackageImplementations:  "package-implementation-digest",
		CallableImplementations: "callable-implementation-digest",
	}
	firstDigest, err := first.SemanticDigest(evidence)
	if err != nil {
		t.Fatal(err)
	}
	secondDigest, err := second.SemanticDigest(evidence)
	if err != nil {
		t.Fatal(err)
	}
	if firstDigest != secondDigest {
		t.Fatalf("relocation changed semantic digest: %s != %s", firstDigest, secondDigest)
	}
	changed, err := second.SemanticDigest(EvidenceDigests{
		Source:                  "source-digest",
		PackageImplementations:  "changed",
		CallableImplementations: "callable-implementation-digest",
	})
	if err != nil {
		t.Fatal(err)
	}
	if changed == firstDigest {
		t.Fatal("implementation evidence did not change semantic digest")
	}
}

func TestSemanticDigestIncludesSelectedToolBuildIdentity(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell fixture is Unix-only")
	}
	realGo, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	selectedGo, err := toolchain.ResolveGo(
		realGo,
		projectTestToolCache(t),
	)
	if err != nil {
		t.Fatal(err)
	}
	repository, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	selectedTSGo, err := tsgo.ResolveTool(selectedGo, repository, "")
	if err != nil {
		t.Fatal(err)
	}
	projects := make([]Project, 2)
	for index := range projects {
		directory := t.TempDir()
		wrapper := filepath.Join(directory, "selected-go")
		source := "#!/bin/sh\n# identity " + string(rune('a'+index)) + "\nexec " +
			configShellQuote(realGo) + " \"$@\"\n"
		if err := os.WriteFile(wrapper, []byte(source), 0o755); err != nil {
			t.Fatal(err)
		}
		projects[index] = loadProjectWithTools(
			t,
			directory,
			wrapper,
			selectedTSGo.Path(),
		)
	}
	evidence := EvidenceDigests{Source: "source-digest"}
	first, err := projects[0].SemanticDigest(evidence)
	if err != nil {
		t.Fatal(err)
	}
	second, err := projects[1].SemanticDigest(evidence)
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatal("different selected Go build identities produced one semantic digest")
	}
}

func TestCanonicalResolvedConfigRoundTrips(t *testing.T) {
	original := loadMinimalProject(t, filepath.Join(t.TempDir(), "original"), "output")
	payload, err := original.CanonicalJSON()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "resolved.json")
	writeProjectConfig(t, path, string(payload))
	roundTripped, err := Load(Request{ConfigPath: path})
	if err != nil {
		t.Fatal(err)
	}
	if roundTripped.SourceRoot() != original.SourceRoot() ||
		roundTripped.DistributionRoot() != original.DistributionRoot() ||
		roundTripped.OutputDirectory() != original.OutputDirectory() ||
		roundTripped.PackagePattern() != original.PackagePattern() ||
		roundTripped.RootMode() != original.RootMode() {
		t.Fatalf("round-tripped project differs: %#v != %#v", roundTripped, original)
	}
}

func TestOptionRegistryCoversEveryProjectField(t *testing.T) {
	want := documentPaths(reflect.TypeOf(document{}), "")
	descriptors := Descriptors()
	got := make([]string, len(descriptors))
	flags := make(map[string]struct{}, len(descriptors))
	for index, descriptor := range descriptors {
		got[index] = descriptor.JSONPath()
		if descriptor.Flag() == "" {
			t.Fatalf("%s has no CLI flag", descriptor.JSONPath())
		}
		if _, duplicate := flags[descriptor.Flag()]; duplicate {
			t.Fatalf("duplicate CLI flag %q", descriptor.Flag())
		}
		flags[descriptor.Flag()] = struct{}{}
	}
	if !slices.Equal(got, want) {
		t.Fatalf("descriptor JSON paths = %v, want %v", got, want)
	}
}

func documentPaths(selected reflect.Type, prefix string) []string {
	var result []string
	for index := range selected.NumField() {
		field := selected.Field(index)
		name := field.Tag.Get("json")
		if name == "schemaVersion" {
			continue
		}
		path := name
		if prefix != "" {
			path = prefix + "." + name
		}
		fieldType := field.Type
		if fieldType.Kind() == reflect.Struct {
			result = append(result, documentPaths(fieldType, path)...)
			continue
		}
		result = append(result, path)
	}
	slices.Sort(result)
	return result
}

func loadMinimalProject(t *testing.T, directory string, output string) Project {
	t.Helper()
	path := filepath.Join(directory, "gotots.json")
	writeProjectConfig(t, path, `{
	  "schemaVersion": 6,
  "distribution": {"root": "distribution"},
  "source": {"root": "source", "package": ".", "mode": "main"},
  "go": {"goos": "`+runtime.GOOS+`", "goarch": "`+runtime.GOARCH+`", "cgo": false, "tags": []},
  "tools": `+testToolsDocument(t)+`,
  "semantics": {"evaluationOrder": "direct"},
  "providers": {"standardLibrary": false, "externals": false},
  "implementations": {
    "packages": ["package-implementation.json"],
    "root": "implementation"
  },
  "output": {"directory": "`+output+`"}
}
`)
	project, err := Load(Request{ConfigPath: path})
	if err != nil {
		t.Fatal(err)
	}
	return project
}

func loadProjectWithTools(t *testing.T, directory, goPath, tsgoPath string) Project {
	t.Helper()
	path := filepath.Join(directory, "gotots.json")
	writeProjectConfig(t, path, `{
	  "schemaVersion": 6,
  "distribution": {"root": "distribution"},
  "source": {"root": "source", "package": ".", "mode": "main"},
  "go": {"goos": "`+runtime.GOOS+`", "goarch": "`+runtime.GOARCH+`", "cgo": false, "tags": []},
  "tools": {"go": `+quoteJSON(t, goPath)+`, "tsgo": `+quoteJSON(t, tsgoPath)+`},
  "semantics": {"evaluationOrder": "direct"},
  "providers": {"standardLibrary": false, "externals": false},
  "implementations": {"packages": []},
  "output": {"directory": "generated"}
}
`)
	project, err := Load(Request{ConfigPath: path})
	if err != nil {
		t.Fatal(err)
	}
	return project
}

func writeProjectConfig(t *testing.T, path string, source string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
}

func testToolsDocument(t *testing.T) string {
	t.Helper()
	goPath, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	selectedGo, err := toolchain.ResolveGo(
		goPath,
		projectTestToolCache(t),
	)
	if err != nil {
		t.Fatal(err)
	}
	repository, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	selectedTSGo, err := tsgo.ResolveTool(selectedGo, repository, "")
	if err != nil {
		t.Fatal(err)
	}
	return `{"go":` + quoteJSON(t, goPath) + `,"tsgo":` + quoteJSON(t, selectedTSGo.Path()) + `}`
}

func projectTestToolCache(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(root, ".temp", "cache", "toolchain-tests")
}

func quoteJSON(t *testing.T, value string) string {
	t.Helper()
	payload, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(payload)
}

func configShellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
}

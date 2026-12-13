package tsgo

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestPinnedContractMatchesCheckedInInputs(t *testing.T) {
	contract, err := VerifyPinnedContract(schemaDirectory())
	if err != nil {
		t.Fatal(err)
	}
	if contract.Revision() != "9cb19ed126c7a88004cb64ef52b2ecbf26f56b42" {
		t.Fatalf("revision = %q", contract.Revision())
	}
	if contract.ProtocolVersion() != 10 {
		t.Fatalf("protocol version = %d", contract.ProtocolVersion())
	}
	if contract.ToolVersion() != "v0.0.0-20261211212002-9cb19ed126c7" {
		t.Fatalf("tool version = %q", contract.ToolVersion())
	}
	if contract.ToolSum() != "h1:b/nd3GJRFBvavIWuzAW+ZP9HQdkENRNtl6lYvzlFxQM=" {
		t.Fatalf("tool sum = %q", contract.ToolSum())
	}
	if pinnedToolModule != contract.Module() ||
		pinnedToolPackage != contract.ToolPackage() ||
		pinnedToolVersion != contract.ToolVersion() {
		t.Fatal("generated tool identity differs from the pinned manifest")
	}
	requiredPaths := []string{
		"upstream/ast.json",
		"upstream/ast.schema.json",
		"upstream/ast.ts",
		"upstream/encoder.generated.ts",
		"upstream/encoder.ts",
		"upstream/languageVariant.d.ts",
		"upstream/msgpack.ts",
		"upstream/nodeFlags.d.ts",
		"upstream/protocol.generated.ts",
		"upstream/protocol.ts",
		"upstream/scriptKind.d.ts",
		"upstream/syntaxKind.d.ts",
		"upstream/tokenFlags.d.ts",
		"upstream/wtf8.ts",
	}
	files := contract.Files()
	paths := make([]string, len(files))
	for index, file := range files {
		paths[index] = file.Path()
	}
	if !slices.Equal(paths, requiredPaths) {
		t.Fatalf("pinned paths = %q, want %q", paths, requiredPaths)
	}
}

func TestPinnedContractFilesAreIsolated(t *testing.T) {
	contract, err := VerifyPinnedContract(schemaDirectory())
	if err != nil {
		t.Fatal(err)
	}
	files := contract.Files()
	files[0] = ContractFile{}
	if contract.Files()[0].Path() == "" {
		t.Fatal("Files exposed mutable backing storage")
	}
}

func pinnedRepository(t *testing.T, contract Contract) string {
	t.Helper()
	root := os.Getenv("GOTOTS_TYPESCRIPT_ROOT")
	if !filepath.IsAbs(root) {
		t.Fatalf("GOTOTS_TYPESCRIPT_ROOT must identify a checkout of %s at %s", contract.Repository(), contract.Revision())
	}
	head, err := exec.Command("git", "-C", root, "rev-parse", "HEAD").Output()
	if err != nil || strings.TrimSpace(string(head)) != contract.Revision() {
		t.Fatalf("expected TypeScript revision %s, got %q (%v)", contract.Revision(), head, err)
	}
	changes, err := exec.Command("git", "-C", root, "status", "--porcelain", "--", "tools/scripts/tsc", "packages/typescript").Output()
	if err != nil || len(changes) != 0 {
		t.Fatalf("unclean TypeScript reference: %q (%v)", changes, err)
	}
	return root
}

func TestCheckedInInputsMatchPinnedRepository(t *testing.T) {
	contract, err := VerifyPinnedContract(schemaDirectory())
	if err != nil {
		t.Fatal(err)
	}
	repository := pinnedRepository(t, contract)

	for _, file := range contract.Files() {
		checkedIn, err := os.ReadFile(filepath.Join(
			schemaDirectory(),
			filepath.FromSlash(file.Path()),
		))
		if err != nil {
			t.Fatal(err)
		}
		upstream, err := os.ReadFile(filepath.Join(
			repository,
			filepath.FromSlash(file.SourcePath()),
		))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(checkedIn, upstream) {
			t.Fatalf("%s differs from %s", file.Path(), file.SourcePath())
		}
	}
}

func TestPinnedContractRejectsInputDrift(t *testing.T) {
	fixture := copySchemaDirectory(t)
	path := filepath.Join(fixture, "upstream", "protocol.ts")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	data[0] ^= 1
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}

	_, err = VerifyPinnedContract(fixture)
	var contractError *ContractError
	if !errors.As(err, &contractError) {
		t.Fatalf("error = %v, want ContractError", err)
	}
}

func TestPinnedContractRejectsUnlistedInput(t *testing.T) {
	fixture := copySchemaDirectory(t)
	if err := os.WriteFile(
		filepath.Join(fixture, "upstream", "extra.ts"),
		[]byte("export {};"),
		0o644,
	); err != nil {
		t.Fatal(err)
	}

	if _, err := VerifyPinnedContract(fixture); err == nil {
		t.Fatal("VerifyPinnedContract accepted an unlisted input")
	}
}

func TestPinnedContractRejectsUnknownManifestField(t *testing.T) {
	fixture := copySchemaDirectory(t)
	path := filepath.Join(fixture, "manifest.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var manifestValue map[string]any
	if err := json.Unmarshal(data, &manifestValue); err != nil {
		t.Fatal(err)
	}
	manifestValue["unexpected"] = true
	data, err = json.Marshal(manifestValue)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := VerifyPinnedContract(fixture); err == nil {
		t.Fatal("VerifyPinnedContract accepted an unknown manifest field")
	}
}

func schemaDirectory() string {
	return filepath.Join("..", "..", "..", "schema", "tsgo")
}

func copySchemaDirectory(t *testing.T) string {
	t.Helper()
	source := schemaDirectory()
	destination := filepath.Join(t.TempDir(), "tsgo")
	err := filepath.WalkDir(source, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		target := filepath.Join(destination, relative)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return destination
}

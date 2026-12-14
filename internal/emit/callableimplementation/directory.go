package callableimplementation

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	implementationcontract "github.com/tsoniclang/gotots/internal/contracts/implementation"
	"github.com/tsoniclang/gotots/internal/load"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

const LockName = "implementations.lock.json"

type Lock struct {
	Modules []Document `json:"modules"`
}

func (lock Lock) Encode() ([]byte, error) {
	data, err := json.MarshalIndent(lock, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

func decodeStrict[DocumentType any](data []byte, destination *DocumentType) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return err
	}
	var extra json.RawMessage
	if err := decoder.Decode(&extra); err != io.EOF {
		return fmt.Errorf("expected one JSON value")
	}
	return nil
}

func ReadLock(root string) (Lock, error) {
	var lock Lock
	data, err := os.ReadFile(filepath.Join(root, LockName))
	if err != nil {
		return Lock{}, contractError("read lock", root, err)
	}
	if err := decodeStrict(data, &lock); err != nil {
		return Lock{}, contractError("decode lock", root, err)
	}
	canonical, err := lock.Encode()
	if err != nil || !bytes.Equal(canonical, data) || len(lock.Modules) == 0 {
		return Lock{}, &Error{Operation: "read lock", Subject: root, Reason: "expected canonical nonempty implementation lock"}
	}
	return lock, nil
}

func files(root string) ([]Document, error) {
	if !filepath.IsAbs(root) {
		return nil, fmt.Errorf("implementation root must be absolute")
	}
	modules := make(map[string]*Document)
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("non-regular implementation input: %s", path)
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		name := filepath.ToSlash(relative)
		if name == LockName {
			return nil
		}
		var stem string
		switch {
		case strings.HasSuffix(name, ".d.ts"):
			stem = strings.TrimSuffix(name, ".d.ts")
		case strings.HasSuffix(name, ".ts"):
			stem = strings.TrimSuffix(name, ".ts")
		case strings.HasSuffix(name, ".envelope.json"):
			stem = strings.TrimSuffix(name, ".envelope.json")
		default:
			return fmt.Errorf("unexpected file in implementation root: %s", name)
		}
		doc := modules[stem]
		if doc == nil {
			doc = &Document{Envelope: implementationcontract.Envelope{Kind: implementationcontract.EnvelopeExact}}
			modules[stem] = doc
		}
		switch name {
		case stem + ".ts":
			doc.Source = name
		case stem + ".d.ts":
			doc.CertificationSources = []string{name}
		default:
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			var envelope implementationcontract.Envelope
			if err := decodeStrict(data, &envelope); err != nil {
				return contractError("read envelope", name, err)
			}
			if !envelope.Valid() || envelope.Kind == implementationcontract.EnvelopeExact {
				return fmt.Errorf("expected explicit bounded non-exact envelope: %s", name)
			}
			doc.Envelope = envelope
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(modules) == 0 {
		return nil, fmt.Errorf("implementation root contains no modules")
	}
	result := make([]Document, 0, len(modules))
	for stem, doc := range modules {
		if doc.Source == "" {
			return nil, fmt.Errorf("missing implementation %s.ts", stem)
		}
		result = append(result, *doc)
	}
	slices.SortFunc(result, func(left, right Document) int { return strings.Compare(left.Source, right.Source) })
	return result, nil
}

func Author(root string, tool tsgo.Tool, program *load.Program, compilation CompilationDocument) (lock Lock, resultErr error) {
	modules, err := files(root)
	if err != nil {
		return Lock{}, contractError("discover", root, err)
	}
	if program == nil || !compilation.valid() {
		return Lock{}, &Error{Operation: "author", Reason: "missing program or compilation profile"}
	}
	client, err := tsgo.StartClientWithTool(tool, root)
	if err != nil {
		return Lock{}, err
	}
	defer func() {
		if err := client.Close(); resultErr == nil && err != nil {
			resultErr = err
		}
	}()
	author := moduleAuthor{program: program, compilation: compilation, packages: make(map[string]*packageDeclarations)}
	owners := make(map[string]string)
	for index := range modules {
		doc := &modules[index]
		path := filepath.Join(root, filepath.FromSlash(doc.Source))
		content, err := os.ReadFile(path)
		if err != nil {
			return Lock{}, contractError("read source", path, err)
		}
		digest := sha256.Sum256(content)
		doc.SourceDigest = hex.EncodeToString(digest[:])
		functions, err := client.FunctionDocumentation(path, content)
		if err != nil {
			return Lock{}, contractError("inspect annotations", path, err)
		}
		if err := author.module(doc, functions); err != nil {
			return Lock{}, contractError("resolve annotations", doc.Source, err)
		}
		for _, claim := range doc.Callables {
			if previous, ok := owners[claim.SourceIdentity]; ok {
				return Lock{}, &Error{Operation: "resolve annotations", Subject: claim.SourceIdentity, Reason: "multiple implementation owners: " + previous + " and " + doc.Source}
			}
			owners[claim.SourceIdentity] = doc.Source
		}
	}
	return Lock{Modules: modules}, nil
}

func (lock Lock) Check(root string) error {
	data, err := lock.Encode()
	if err != nil {
		return err
	}
	selected, err := os.ReadFile(filepath.Join(root, LockName))
	if err == nil && bytes.Equal(data, selected) {
		return nil
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return contractError("read lock", root, err)
	}
	return &Error{Operation: "check lock", Subject: root, Reason: "stale or missing implementation lock; review with gotots implementations check and renew with gotots implementations update"}
}

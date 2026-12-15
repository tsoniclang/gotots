package config

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/tsoniclang/gotots/internal/emit"
)

type executionDocument struct {
	Package             string   `json:"package"`
	Mode                RootMode `json:"mode"`
	SourceProgramDigest string   `json:"sourceProgramDigest"`
	BoundedIntegers     string   `json:"boundedIntegers"`
	Goroutines          string   `json:"goroutines"`
}

func resolveExecution(base string, selected document, override *string) (*executionDocument, error) {
	const subject = "implementations.execution"
	contract := selected.Implementations.Execution
	if override != nil {
		path, err := resolvePath(base, *override)
		if err != nil {
			return nil, err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, projectError("read execution declaration", path, err.Error())
		}
		decoder := json.NewDecoder(bytes.NewReader(data))
		decoder.DisallowUnknownFields()
		contract = new(executionDocument)
		if err := decoder.Decode(contract); err != nil {
			return nil, projectError("decode config", subject, err.Error())
		}
		if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
			return nil, projectError("decode config", subject, "expected a single declaration")
		}
	}
	if contract == nil {
		return nil, nil
	}
	if contract.Package != *selected.Source.Package || contract.Mode != RootMode(*selected.Source.Mode) {
		return nil, projectError("validate config", subject, "package and mode must match source")
	}
	digest, err := hex.DecodeString(contract.SourceProgramDigest)
	if err != nil || len(digest) != 32 || hex.EncodeToString(digest) != contract.SourceProgramDigest {
		return nil, projectError("validate config", subject, "expected lowercase SHA-256 sourceProgramDigest")
	}
	if !contract.integerLayout().Valid() {
		return nil, projectError("validate config", subject, "boundedIntegers must be none, native or all")
	}
	if contract.Goroutines != "inline" && contract.Goroutines != "reject" {
		return nil, projectError("validate config", subject, "goroutines must be inline or reject")
	}
	if contract.Goroutines == "reject" && contract.BoundedIntegers == "none" {
		return nil, projectError("validate config", subject, "no execution assumptions selected")
	}
	return contract, nil
}

func (contract *executionDocument) integerLayout() emit.IntegerRepresentation {
	if contract == nil {
		return emit.IntegerRepresentationBigInt
	}
	switch contract.BoundedIntegers {
	case "none":
		return emit.IntegerRepresentationBigInt
	case "native":
		return emit.IntegerRepresentationFixed64BigInt
	case "all":
		return emit.IntegerRepresentationNumber
	default:
		return emit.IntegerRepresentationInvalid
	}
}

func (p Project) ValidateExecution(sourceDigest string) error {
	if p.execution != nil && p.execution.SourceProgramDigest != sourceDigest {
		return projectError("bind execution", "implementations.execution",
			fmt.Sprintf("sourceProgramDigest mismatch; review selected source %s", sourceDigest))
	}
	return nil
}

func (p Project) InlineGoroutines() bool {
	return p.execution != nil && p.execution.Goroutines == "inline"
}

func (p Project) ExecutionSource() string {
	if p.execution == nil {
		return ""
	}
	return p.execution.SourceProgramDigest
}

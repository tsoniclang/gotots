package tsgo

import (
	"fmt"
	"strconv"
)

type sourceFileDescriptor struct {
	FileName        string `json:"fileName"`
	Path            string `json:"path"`
	ContentHash     string `json:"contentHash"`
	ParseOptionsKey string `json:"parseOptionsKey"`
	ScriptKind      uint32 `json:"scriptKind"`
	NodeID          string `json:"nodeId"`
}

type symbolReference struct {
	ID       uint64                `json:"id"`
	Kind     uint32                `json:"kind"`
	File     *sourceFileDescriptor `json:"file,omitempty"`
	Snapshot uint64                `json:"snapshot,omitempty"`
	Project  uint64                `json:"project,omitempty"`
}

type compactSymbolReference struct {
	ID   uint64 `json:"id"`
	File string `json:"file,omitempty"`
}

func (reference symbolReference) compact() compactSymbolReference {
	result := compactSymbolReference{ID: reference.ID}
	if reference.File != nil {
		result.File = reference.File.NodeID
	}
	return result
}

func (p *ProjectInspection) ownsSymbol(reference symbolReference) bool {
	if reference.ID == 0 {
		return false
	}
	switch reference.Kind {
	case 0:
		file := reference.File
		if file == nil || reference.Snapshot != 0 || reference.Project != 0 {
			return false
		}
		nodeID, err := strconv.ParseUint(file.NodeID, 10, 64)
		return err == nil && nodeID != 0 && file.FileName != "" && file.Path != "" &&
			file.ContentHash != "" && file.ParseOptionsKey != ""
	case 1:
		return reference.File == nil && reference.Snapshot == p.snapshot && reference.Project == p.project
	default:
		return false
	}
}

func (p *ProjectInspection) signatureParameters(signature signatureResponse) ([]symbolResponse, error) {
	if len(signature.Parameters) == 0 {
		return nil, nil
	}
	var parameters []symbolResponse
	if err := requestProjectJSON(
		p.client,
		"getParametersOfSignature",
		checkerSignatureParams{
			Snapshot:  p.snapshot,
			Project:   p.project,
			Signature: signature.ID,
		},
		&parameters,
	); err != nil {
		return nil, err
	}
	if len(parameters) != len(signature.Parameters) {
		return nil, fmt.Errorf("signature %d has inconsistent parameter counts", signature.ID)
	}
	for index, parameter := range parameters {
		if !p.ownsSymbol(parameter.Reference) || parameter.Reference.compact() != signature.Parameters[index] {
			return nil, fmt.Errorf("signature %d has inconsistent parameter %d", signature.ID, index)
		}
	}
	return parameters, nil
}

func (p *ProjectInspection) signatureParameterType(signature signatureResponse, index int, operation string) (typeResponse, error) {
	parameters, err := p.signatureParameters(signature)
	if err != nil {
		return typeResponse{}, err
	}
	return p.projectSymbolType(parameters[index].Reference, operation)
}

type ProjectTypeIdentity struct {
	symbol   compactSymbolReference
	nullable bool
}

func (identity ProjectTypeIdentity) IncludesNullish() bool {
	return identity.nullable
}

func (i ProjectTypeIdentity) Matches(target ProjectExport) bool {
	return i.symbol.ID != 0 && i.symbol == target.typeSymbol
}

func (p *ProjectInspection) projectTypeIdentity(
	typeID uint32,
) (ProjectTypeIdentity, error) {
	nonNullable, err := p.nonNullableType(typeID)
	if err != nil {
		return ProjectTypeIdentity{}, err
	}
	var symbol *symbolResponse
	if err := requestProjectJSON(
		p.client,
		"getSymbolOfType",
		getTypePropertyParams{Snapshot: p.snapshot, Project: p.project, Type: nonNullable},
		&symbol,
	); err != nil {
		return ProjectTypeIdentity{}, err
	}
	if symbol == nil || !p.ownsSymbol(symbol.Reference) {
		return ProjectTypeIdentity{}, &ProjectInspectionError{
			Operation: "project type identity",
			Reason:    "parameter type has no symbol",
		}
	}
	return ProjectTypeIdentity{symbol: symbol.Reference.compact(), nullable: nonNullable != typeID}, nil
}

func (p *ProjectInspection) typeArguments(typeID uint32) ([]typeResponse, error) {
	var selected []typeResponse
	if err := requestProjectJSON(
		p.client,
		"getTypeArguments",
		checkerTypeParams{
			Snapshot: p.snapshot,
			Project:  p.project,
			Type:     typeID,
		},
		&selected,
	); err != nil {
		return nil, err
	}
	return selected, nil
}

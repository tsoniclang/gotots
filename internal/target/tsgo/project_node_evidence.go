package tsgo

import (
	"fmt"
	"strconv"
	"strings"
)

func ParseNodeHandle(handle string) (BodyReferenceDeclaration, error) {
	fields := strings.SplitN(handle, ".", 4)
	if len(fields) != 4 || !strings.HasPrefix(fields[2], "#") || fields[3] == "" {
		return BodyReferenceDeclaration{}, fmt.Errorf("invalid declaration handle")
	}
	index, indexErr := strconv.ParseUint(fields[0], 10, 32)
	kind, kindErr := strconv.ParseUint(fields[1], 10, 32)
	file, fileErr := strconv.ParseUint(fields[2][1:], 10, 64)
	if indexErr != nil || kindErr != nil || fileErr != nil || index == 0 || kind == 0 || file == 0 {
		return BodyReferenceDeclaration{}, fmt.Errorf("invalid declaration identity")
	}
	return BodyReferenceDeclaration{
		Path:   fields[3],
		FileID: file,
		Index:  uint32(index),
		Kind:   SyntaxKind(kind),
	}, nil
}

func (site BodyReferenceDeclaration) Handle() string {
	return fmt.Sprintf("%d.%d.#%d.%s", site.Index, site.Kind, site.FileID, site.Path)
}

func (source projectSourceEvidence) contains(site BodyReferenceDeclaration) bool {
	return source.fileID == site.FileID && site.Index < uint32(len(source.nodes)) &&
		source.nodes[site.Index].kind == uint32(site.Kind)
}

func (p *ProjectInspection) checkedSource(site BodyReferenceDeclaration) (projectSourceEvidence, error) {
	source, err := p.projectSourceEvidence(site.Path)
	if err != nil {
		return projectSourceEvidence{}, err
	}
	if !source.contains(site) {
		return projectSourceEvidence{}, projectNodeEvidenceError(site.Handle(), "declaration does not identify its official source node")
	}
	return source, nil
}

func (p *ProjectInspection) declarationSource(handle string) (BodyReferenceDeclaration, projectSourceEvidence, error) {
	site, err := ParseNodeHandle(handle)
	if err != nil {
		return BodyReferenceDeclaration{}, projectSourceEvidence{}, err
	}
	source, err := p.checkedSource(site)
	return site, source, err
}

func (source projectSourceEvidence) directChildren(parent uint32) []uint32 {
	children := make([]uint32, 0)
	for index := 1; index < len(source.nodes); index++ {
		if source.nodes[index].parent == parent {
			children = append(children, uint32(index))
		}
	}
	return children
}

func (source projectSourceEvidence) firstChild(parent uint32) uint32 {
	for index := uint32(1); index < uint32(len(source.nodes)); index++ {
		if source.nodes[index].parent == parent {
			return index
		}
	}
	return 0
}

func (source projectSourceEvidence) node(
	index uint32,
	kind uint32,
) (projectNodeEvidence, bool) {
	if index == 0 ||
		index >= uint32(len(source.nodes)) ||
		source.nodes[index].kind != kind {
		return projectNodeEvidence{}, false
	}
	return source.nodes[index], true
}

func (inspection *ProjectInspection) typeAtProjectNode(
	sourcePath string,
	index uint32,
	subject string,
) (typeResponse, error) {
	return inspection.projectNodeType(
		"getTypeAtLocation",
		sourcePath,
		index,
		subject,
	)
}

func (inspection *ProjectInspection) typeFromProjectTypeNode(
	sourcePath string,
	index uint32,
	subject string,
) (typeResponse, error) {
	return inspection.projectNodeType(
		"getTypeFromTypeNode",
		sourcePath,
		index,
		subject,
	)
}

func (inspection *ProjectInspection) projectNodeType(
	operation string,
	sourcePath string,
	index uint32,
	subject string,
) (typeResponse, error) {
	if index == 0 {
		return typeResponse{}, projectNodeEvidenceError(subject, "node is absent")
	}
	source, err := inspection.projectSourceEvidence(sourcePath)
	if err != nil {
		return typeResponse{}, err
	}
	if index >= uint32(len(source.nodes)) {
		return typeResponse{}, projectNodeEvidenceError(
			subject,
			"node is outside the source",
		)
	}
	var selected *typeResponse
	if err := requestProjectJSON(
		inspection.client,
		operation,
		getTypeAtLocationParams{
			Snapshot: inspection.snapshot,
			Project:  inspection.project,
			Location: source.location(index),
		},
		&selected,
	); err != nil {
		return typeResponse{}, err
	}
	if selected == nil || selected.ID == 0 {
		return typeResponse{}, projectNodeEvidenceError(
			subject,
			"checker type is absent",
		)
	}
	return *selected, nil
}

func (inspection *ProjectInspection) symbolAtProjectNode(
	sourcePath string,
	index uint32,
	subject string,
) (symbolResponse, error) {
	source, err := inspection.projectSourceEvidence(sourcePath)
	if err != nil {
		return symbolResponse{}, err
	}
	if index == 0 || index >= uint32(len(source.nodes)) {
		return symbolResponse{}, projectNodeEvidenceError(
			subject,
			"node is outside the source",
		)
	}
	var selected *symbolResponse
	if err := requestProjectJSON(
		inspection.client,
		"getSymbolAtLocation",
		getSymbolAtLocationParams{
			Snapshot: inspection.snapshot,
			Project:  inspection.project,
			Location: source.location(index),
		},
		&selected,
	); err != nil {
		return symbolResponse{}, err
	}
	if selected == nil || !inspection.ownsSymbol(selected.Reference) || selected.Name == "" {
		return symbolResponse{}, projectNodeEvidenceError(
			subject,
			"checker symbol is absent",
		)
	}
	return *selected, nil
}

func (source projectSourceEvidence) location(index uint32) string {
	return fmt.Sprintf("%d.#%d", index, source.fileID)
}

func projectNodeEvidenceError(subject string, reason string) error {
	return &ProjectInspectionError{
		Operation: "node evidence",
		Path:      subject,
		Reason:    reason,
	}
}

type getTypeAtLocationParams struct {
	Snapshot uint64 `json:"snapshot"`
	Project  uint64 `json:"project"`
	Location string `json:"location"`
}

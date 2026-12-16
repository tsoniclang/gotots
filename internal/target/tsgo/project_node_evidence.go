package tsgo

import (
	"encoding/binary"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"
)

type DocumentationTag struct {
	Name string
	Text string
}

type DocumentedFunction struct {
	Name     string
	Exported bool
	Tags     []DocumentationTag
}

func (client *Client) FunctionDocumentation(file string, content []byte) ([]DocumentedFunction, error) {
	if !utf8.Valid(content) {
		return nil, fmt.Errorf("invalid UTF-8 in %s", file)
	}
	params := struct {
		FileName string `json:"fileName"`
		Text     string `json:"sourceText"`
	}{filepath.ToSlash(file), string(content)}
	var reply sourceFileResponse
	if err := requestProjectJSON(client, "createSourceFile", params, &reply); err != nil {
		return nil, err
	}
	source, err := decodeProjectSourceEvidence(reply.Data)
	if err != nil {
		return nil, err
	}
	lease := struct {
		ID uint64 `json:"lease"`
	}{binary.LittleEndian.Uint64(source.wire[headerOffsetSourceFileLease:])}
	var released bool
	if err := requestProjectJSON(client, "releaseSourceFile", lease, &released); err != nil {
		return nil, err
	}
	if !released || source.text != params.Text {
		return nil, fmt.Errorf("invalid source evidence for %s", file)
	}
	return source.functionDocumentation(file)
}

func (source projectSourceEvidence) nodeText(index uint32) (string, error) {
	data := source.nodes[index].data
	read := func(offset int) int { return int(binary.LittleEndian.Uint32(source.wire[offset:])) }
	extended := read(headerOffsetExtendedData)
	var textIndex int
	switch {
	case data>>30 == nodeDataTypeString>>30:
		textIndex = int(data & nodeStringIndexMask)
	case data>>30 == nodeDataTypeExtended>>30 && source.nodes[index].kind == uint32(SyntaxKindStringLiteral):
		start := extended + int(data&nodeExtendedDataMask)
		if start+8 > read(headerOffsetStructuredData) || start+8 > len(source.wire) {
			return "", fmt.Errorf("truncated string literal at node %d", index)
		}
		textIndex = read(start)
	default:
		return "", fmt.Errorf("expected text at node %d", index)
	}
	return officialString(source.wire, read(headerOffsetStringTableOffsets), read(headerOffsetStringTable), extended, textIndex)
}

func (source projectSourceEvidence) functionDocumentation(file string) ([]DocumentedFunction, error) {
	statements, err := source.statementIndexes(file)
	if err != nil {
		return nil, err
	}
	children := make([][]uint32, len(source.nodes))
	for index, node := range source.nodes {
		if index > 0 {
			children[node.parent] = append(children[node.parent], uint32(index))
		}
	}
	var functions []DocumentedFunction
	owners := make(map[uint32]int)
	for _, statement := range statements {
		if source.nodes[statement].kind != uint32(SyntaxKindFunctionDeclaration) {
			continue
		}
		var function DocumentedFunction
		var body, defaultExport bool
		for _, child := range children[statement] {
			switch source.nodes[child].kind {
			case uint32(SyntaxKindBlock):
				body = true
			case uint32(SyntaxKindIdentifier):
				function.Name, err = source.nodeText(child)
				if err != nil {
					return nil, err
				}
			case kindNodeList:
				for _, modifier := range children[child] {
					switch SyntaxKind(source.nodes[modifier].kind) {
					case SyntaxKindExportKeyword:
						function.Exported = true
					case SyntaxKindDefaultKeyword:
						defaultExport = true
					}
				}
			}
		}
		if function.Exported && (!body || function.Name == "" || defaultExport) {
			return nil, fmt.Errorf("expected named function export with a body in %s", file)
		}
		owners[statement] = len(functions)
		functions = append(functions, function)
	}
	for index, node := range source.nodes {
		if node.kind != uint32(SyntaxKindJSDocUnknownTag) {
			continue
		}
		var tag DocumentationTag
		var text strings.Builder
		for _, child := range children[index] {
			switch source.nodes[child].kind {
			case uint32(SyntaxKindIdentifier):
				tag.Name, err = source.nodeText(child)
				if err != nil {
					return nil, err
				}
			case kindNodeList:
				for _, part := range children[child] {
					if source.nodes[part].kind != uint32(SyntaxKindJSDocText) {
						if tag.Name == "go" || tag.Name == "goFile" {
							return nil, fmt.Errorf("expected plain @%s text in %s", tag.Name, file)
						}
						continue
					}
					value, err := source.nodeText(part)
					if err != nil {
						return nil, err
					}
					text.WriteString(value)
				}
			}
		}
		if tag.Name == "goUses" {
			return nil, fmt.Errorf("%s: @goUses is not supported; use normal TypeScript references", file)
		}
		tag.Text = strings.TrimSpace(text.String())
		doc := source.nodes[node.parent].parent
		owner, ok := owners[source.nodes[doc].parent]
		if !ok || source.nodes[doc].kind != uint32(SyntaxKindJSDoc) {
			if tag.Name == "go" || tag.Name == "goFile" {
				return nil, fmt.Errorf("misplaced @%s in %s", tag.Name, file)
			}
			continue
		}
		functions[owner].Tags = append(functions[owner].Tags, tag)
	}
	return functions, nil
}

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

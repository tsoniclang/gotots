package tsgo

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"path/filepath"
	"unicode/utf8"
)

type projectNodeEvidence struct {
	kind   uint32
	parent uint32
	data   uint32
}

type projectSourceEvidence struct {
	fileID uint64
	nodes  []projectNodeEvidence
	text   string
	wire   []byte
}

type officialEncodedNode interface {
	officialEncoding() []byte
}

type officialSourceFile struct {
	nodeCore
	wire []byte
}

func (*officialSourceFile) isDeclarationBase() {}
func (*officialSourceFile) isNodeBase()        {}
func (*officialSourceFile) isSourceFile()      {}

func (s *officialSourceFile) Statements() []Statement {
	panic("official source file is opaque outside TS-Go encoding")
}

func (s *officialSourceFile) EndOfFileToken() EndOfFile {
	panic("official source file is opaque outside TS-Go encoding")
}

func (s *officialSourceFile) SourceData() SourceFileData {
	panic("official source file is opaque outside TS-Go encoding")
}

func (s *officialSourceFile) targetEncoding() nodeEncoding {
	panic("official source file must use its official TS-Go encoding")
}

func (s *officialSourceFile) officialEncoding() []byte {
	return bytes.Clone(s.wire)
}

func (p *ProjectInspection) SourceFile(sourceFile string) (SourceFile, error) {
	if p == nil || p.client == nil || p.snapshot == 0 || p.project == 0 {
		return nil, &ProjectInspectionError{
			Operation: "source file",
			Path:      sourceFile,
			Reason:    "project inspection is invalid",
		}
	}
	absolute, err := filepath.Abs(sourceFile)
	if err != nil {
		return nil, projectInspectionError("source file", sourceFile, err)
	}
	path := filepath.ToSlash(absolute)
	evidence, err := p.projectSourceEvidence(path)
	if err != nil {
		return nil, err
	}
	if len(evidence.wire) == 0 {
		return nil, &ProjectInspectionError{
			Operation: "source file",
			Path:      path,
			Reason:    "official AST encoding is absent",
		}
	}
	offset := int(binary.LittleEndian.Uint32(evidence.wire[headerOffsetNodes:])) + nodeLen
	root := evidence.wire[offset : offset+nodeLen]
	return &officialSourceFile{
		nodeCore: nodeCore{
			kind:  SyntaxKindSourceFile,
			pos:   int32(binary.LittleEndian.Uint32(root[nodeOffsetPos:])),
			end:   int32(binary.LittleEndian.Uint32(root[nodeOffsetEnd:])),
			flags: NodeFlags(binary.LittleEndian.Uint32(root[nodeOffsetFlags:])),
		},
		wire: bytes.Clone(evidence.wire),
	}, nil
}

func (p *ProjectInspection) projectSourceEvidence(
	sourcePath string,
) (projectSourceEvidence, error) {
	if source, ok := p.sources[sourcePath]; ok {
		return source, nil
	}
	var encoded *sourceFileResponse
	if err := requestProjectJSON(
		p.client,
		"getSourceFile",
		getSourceFileParams{
			Snapshot: p.snapshot,
			Project:  p.project,
			File:     sourcePath,
		},
		&encoded,
	); err != nil {
		return projectSourceEvidence{}, err
	}
	if encoded == nil || encoded.Data == "" {
		return projectSourceEvidence{}, &ProjectInspectionError{
			Operation: "source evidence",
			Path:      sourcePath,
			Reason:    "source file is absent from the project",
		}
	}
	source, err := decodeProjectSourceEvidence(encoded.Data)
	if err != nil {
		return projectSourceEvidence{}, &ProjectInspectionError{
			Operation: "source evidence",
			Path:      sourcePath,
			Reason:    err.Error(),
		}
	}
	p.sources[sourcePath] = source
	return source, nil
}

func decodeProjectSourceEvidence(
	encoded string,
) (projectSourceEvidence, error) {
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return projectSourceEvidence{}, fmt.Errorf("decode official AST: %w", err)
	}
	if len(raw) < headerSize {
		return projectSourceEvidence{}, fmt.Errorf(
			"official AST header has %d bytes, want at least %d",
			len(raw),
			headerSize,
		)
	}
	metadata := binary.LittleEndian.Uint32(raw[headerOffsetMetadata:])
	if version := metadata >> 24; version != protocolVersion {
		return projectSourceEvidence{}, fmt.Errorf(
			"official AST protocol version is %d, want %d",
			version,
			protocolVersion,
		)
	}
	fileID := binary.LittleEndian.Uint64(raw[headerOffsetSourceFileId:])
	if fileID == 0 || binary.LittleEndian.Uint32(raw[headerOffsetBinderData:]) != 0 {
		return projectSourceEvidence{}, fmt.Errorf("invalid project source ID or unexpected binder section")
	}
	nodesOffset := int(binary.LittleEndian.Uint32(raw[headerOffsetNodes:]))
	if nodesOffset < headerSize || nodesOffset > len(raw) ||
		(len(raw)-nodesOffset)%nodeLen != 0 {
		return projectSourceEvidence{}, fmt.Errorf(
			"official AST node region is invalid",
		)
	}
	nodeCount := (len(raw) - nodesOffset) / nodeLen
	if nodeCount < 2 {
		return projectSourceEvidence{}, fmt.Errorf("official AST has no source node")
	}
	nodes := make([]projectNodeEvidence, nodeCount)
	for index := range nodeCount {
		offset := nodesOffset + index*nodeLen
		nodes[index] = projectNodeEvidence{
			kind: binary.LittleEndian.Uint32(
				raw[offset+nodeOffsetKind:],
			),
			parent: binary.LittleEndian.Uint32(
				raw[offset+nodeOffsetParent:],
			),
			data: binary.LittleEndian.Uint32(
				raw[offset+nodeOffsetData:],
			),
		}
		if nodes[index].parent >= uint32(nodeCount) {
			return projectSourceEvidence{}, fmt.Errorf(
				"official AST node %d has invalid parent %d",
				index,
				nodes[index].parent,
			)
		}
	}
	text, err := decodeOfficialSourceText(raw, nodes)
	if err != nil {
		return projectSourceEvidence{}, err
	}
	return projectSourceEvidence{fileID: fileID, nodes: nodes, text: text, wire: raw}, nil
}

func (source projectSourceEvidence) selectListElements(omit map[uint32]bool) ([]byte, error) {
	base := int(binary.LittleEndian.Uint32(source.wire[headerOffsetNodes:]))
	wire := make([]byte, base+nodeLen, len(source.wire))
	copy(wire, source.wire)
	positions := make([]uint32, len(source.nodes))
	tails := make([]uint32, len(source.nodes))
	for index := uint32(1); index < uint32(len(source.nodes)); index++ {
		node := source.nodes[index]
		if node.parent >= index || (index != 1 && node.parent == 0) {
			return nil, fmt.Errorf("official AST node %d is outside its source tree", index)
		}
		parent := positions[node.parent]
		if node.parent != 0 && parent == 0 {
			continue
		}
		if omit[index] {
			if source.nodes[node.parent].kind != kindNodeList {
				return nil, fmt.Errorf("official AST node %d is not a list element", index)
			}
			count := wire[base+int(parent)*nodeLen+nodeOffsetData:]
			size := binary.LittleEndian.Uint32(count)
			if size == 0 {
				return nil, fmt.Errorf("official AST list %d is empty", node.parent)
			}
			binary.LittleEndian.PutUint32(count, size-1)
			continue
		}
		next := uint32((len(wire) - base) / nodeLen)
		positions[index] = next
		previous := tails[node.parent]
		if previous != 0 {
			binary.LittleEndian.PutUint32(wire[base+int(previous)*nodeLen+nodeOffsetNext:], next)
		}
		tails[node.parent] = next
		start := base + int(index)*nodeLen
		offset := len(wire)
		wire = append(wire, source.wire[start:start+nodeLen]...)
		binary.LittleEndian.PutUint32(wire[offset+nodeOffsetParent:], parent)
		binary.LittleEndian.PutUint32(wire[offset+nodeOffsetNext:], 0)
	}
	return wire, nil
}

func decodeOfficialSourceText(
	raw []byte,
	nodes []projectNodeEvidence,
) (string, error) {
	if len(nodes) < 2 || nodes[1].kind != uint32(SyntaxKindSourceFile) ||
		nodes[1].data>>30 != 2 {
		return "", fmt.Errorf("official AST source node has no extended data")
	}
	stringOffsets := int(binary.LittleEndian.Uint32(raw[headerOffsetStringTableOffsets:]))
	stringData := int(binary.LittleEndian.Uint32(raw[headerOffsetStringTable:]))
	extendedData := int(binary.LittleEndian.Uint32(raw[headerOffsetExtendedData:]))
	structuredData := int(binary.LittleEndian.Uint32(raw[headerOffsetStructuredData:]))
	nodesOffset := int(binary.LittleEndian.Uint32(raw[headerOffsetNodes:]))
	if stringOffsets < headerSize || stringOffsets > stringData ||
		stringData > extendedData || extendedData > structuredData ||
		structuredData > nodesOffset || nodesOffset > len(raw) {
		return "", fmt.Errorf("official AST source sections are invalid")
	}
	extendedOffset := extendedData + int(nodes[1].data&nodeExtendedDataMask)
	if extendedOffset < extendedData || extendedOffset+4 > structuredData {
		return "", fmt.Errorf("official AST source text evidence is outside extended data")
	}
	textIndex := int(binary.LittleEndian.Uint32(raw[extendedOffset:]))
	return officialString(raw, stringOffsets, stringData, extendedData, textIndex)
}

func officialString(raw []byte, stringOffsets, stringData, extendedData, textIndex int) (string, error) {
	offsetEntry := stringOffsets + textIndex*4
	if offsetEntry < stringOffsets || offsetEntry+8 > stringData {
		return "", fmt.Errorf("official AST source text index is invalid")
	}
	start := int(binary.LittleEndian.Uint32(raw[offsetEntry:]))
	end := int(binary.LittleEndian.Uint32(raw[offsetEntry+4:]))
	stringBytes := extendedData - stringData
	if end < start || end > stringBytes {
		return "", fmt.Errorf("official AST source text range is invalid")
	}
	text := raw[stringData+start : stringData+end]
	if !utf8.Valid(text) {
		return "", fmt.Errorf("official AST source text is not UTF-8")
	}
	return string(text), nil
}

func (p *ProjectInspection) projectMemberAccess(
	declarations []string,
) (ProjectMemberAccess, error) {
	var result ProjectMemberAccess
	for _, handle := range declarations {
		declaration, source, err := p.declarationSource(handle)
		if err != nil {
			return ProjectMemberAccessInvalid, err
		}
		access, err := source.declarationAccess(declaration.Index, uint32(declaration.Kind))
		if err != nil {
			return ProjectMemberAccessInvalid, err
		}
		if result != ProjectMemberAccessInvalid && result != access {
			return ProjectMemberAccessInvalid, fmt.Errorf(
				"declarations disagree on accessibility",
			)
		}
		result = access
	}
	if result == ProjectMemberAccessInvalid {
		return ProjectMemberAccessInvalid, fmt.Errorf(
			"declaration accessibility is absent",
		)
	}
	return result, nil
}

func (p *ProjectInspection) projectTypeParameterCount(
	declarations []string,
) (int, error) {
	count := -1
	for _, handle := range declarations {
		declaration, source, err := p.declarationSource(handle)
		if err != nil {
			return 0, err
		}
		selected, err := source.declarationTypeParameterCount(declaration.Index, uint32(declaration.Kind))
		if err != nil {
			return 0, err
		}
		if count >= 0 && count != selected {
			return 0, fmt.Errorf("declarations disagree on type-parameter count")
		}
		count = selected
	}
	if count < 0 {
		return 0, fmt.Errorf("declaration type-parameter evidence is absent")
	}
	return count, nil
}

func (s projectSourceEvidence) declarationAccess(
	index uint32,
	kind uint32,
) (ProjectMemberAccess, error) {
	if index >= uint32(len(s.nodes)) || s.nodes[index].kind != kind {
		return ProjectMemberAccessInvalid, fmt.Errorf(
			"declaration handle does not identify its official AST node",
		)
	}
	for childIndex, child := range s.nodes {
		if child.parent != index {
			continue
		}
		if child.kind == uint32(SyntaxKindPrivateIdentifier) {
			return ProjectMemberAccessNonPublic, nil
		}
		if child.kind != kindNodeList {
			continue
		}
		for _, modifier := range s.nodes {
			if modifier.parent != uint32(childIndex) {
				continue
			}
			if modifier.kind == uint32(SyntaxKindPrivateKeyword) ||
				modifier.kind == uint32(SyntaxKindProtectedKeyword) {
				return ProjectMemberAccessNonPublic, nil
			}
		}
	}
	return ProjectMemberAccessPublic, nil
}

func (s projectSourceEvidence) declarationTypeParameterCount(
	index uint32,
	kind uint32,
) (int, error) {
	if index >= uint32(len(s.nodes)) || s.nodes[index].kind != kind {
		return 0, fmt.Errorf(
			"declaration handle does not identify its official AST node",
		)
	}
	count := 0
	for listIndex, list := range s.nodes {
		if list.parent != index || list.kind != kindNodeList {
			continue
		}
		for _, child := range s.nodes {
			if child.parent == uint32(listIndex) &&
				child.kind == uint32(SyntaxKindTypeParameter) {
				count++
			}
		}
	}
	return count, nil
}

func (p *ProjectInspection) dynamicCallableTypes(typeID uint32) ([]typeResponse, error) {
	var result []typeResponse
	for _, kind := range []int32{0, 1} {
		var signatures []signatureResponse
		if err := requestProjectJSON(
			p.client,
			"getSignaturesOfType",
			getSignaturesOfTypeParams{
				Snapshot: p.snapshot,
				Project:  p.project,
				Type:     typeID,
				Kind:     kind,
			},
			&signatures,
		); err != nil {
			return nil, err
		}
		for _, signature := range signatures {
			if signature.ID == 0 {
				return nil, &ProjectInspectionError{
					Operation: "callable implementation source",
					Reason:    "checker callable signature is invalid",
				}
			}
			parameters, err := p.signatureParameters(signature)
			if err != nil {
				return nil, err
			}
			for _, parameter := range parameters {
				parameterType, err := p.projectSymbolType(
					parameter.Reference,
					"callable implementation source",
				)
				if err != nil {
					return nil, err
				}
				result = append(result, parameterType)
			}
			returnType, err := p.signatureReturn(
				signature.ID,
				"authored callable type",
			)
			if err != nil {
				return nil, err
			}
			result = append(result, returnType)
		}
	}
	return result, nil
}

func (p *ProjectInspection) dynamicIndexTypes(typeID uint32) ([]typeResponse, error) {
	var indexes []dynamicIndexInfo
	if err := requestProjectJSON(
		p.client,
		"getIndexInfosOfType",
		checkerTypeParams{
			Snapshot: p.snapshot,
			Project:  p.project,
			Type:     typeID,
		},
		&indexes,
	); err != nil {
		return nil, err
	}
	result := make([]typeResponse, 0, len(indexes)*2)
	for _, index := range indexes {
		result = append(result, index.KeyType, index.ValueType)
	}
	return result, nil
}

func (p *ProjectInspection) dynamicTypeProperty(
	method string,
	typeID uint32,
) (*typeResponse, error) {
	var selected *typeResponse
	err := requestProjectJSON(
		p.client,
		method,
		getTypePropertyParams{
			Snapshot: p.snapshot,
			Project:  p.project,
			Type:     typeID,
		},
		&selected,
	)
	return selected, err
}

func (p *ProjectInspection) dynamicTypeArrayProperty(
	method string,
	typeID uint32,
) ([]typeResponse, error) {
	var selected []typeResponse
	err := requestProjectJSON(
		p.client,
		method,
		getTypePropertyParams{
			Snapshot: p.snapshot,
			Project:  p.project,
			Type:     typeID,
		},
		&selected,
	)
	return selected, err
}

type dynamicIndexInfo struct {
	KeyType   typeResponse `json:"keyType"`
	ValueType typeResponse `json:"valueType"`
}

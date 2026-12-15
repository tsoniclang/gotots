package tsgo

import (
	"crypto/sha256"
	"fmt"
	"path/filepath"
)

type ImplementationReference struct {
	Specifier string
	Export    string
	Member    string
}

type ImplementationBindings struct {
	source     projectSourceEvidence
	references map[string][]ImplementationReference
	omit       map[uint32]bool
}

func (bindings *ImplementationBindings) References(name string) []ImplementationReference {
	return bindings.references[name]
}

func (bindings *ImplementationBindings) SelectedSource(client *Client) (string, error) {
	if len(bindings.omit) == 0 {
		return bindings.source.text, nil
	}
	wire, err := bindings.source.selectListElements(bindings.omit)
	if err != nil {
		return "", err
	}
	return client.PrintEncodedSourceFile(wire, PrintOptions{})
}

type implementationDeclaration struct {
	export     string
	local      []uint32
	aliases    []uint32
	references []ImplementationReference
}

func (p *ProjectInspection) CheckImplementationSyntax() error {
	query := struct {
		Snapshot uint64 `json:"snapshot"`
		Project  uint64 `json:"project"`
	}{p.snapshot, p.project}
	for _, operation := range []string{"getSyntacticDiagnostics", "getBindDiagnostics"} {
		var issues []struct {
			Code     int    `json:"code"`
			FileName string `json:"fileName"`
			Pos      int    `json:"pos"`
		}
		if err := requestProjectJSON(p.client, operation, query, &issues); err != nil {
			return err
		}
		if len(issues) != 0 {
			first := issues[0]
			return projectNodeEvidenceError(first.FileName, fmt.Sprintf("%s: TS%d at %d", operation, first.Code, first.Pos))
		}
	}
	return nil
}

func (p *ProjectInspection) BindImplementation(file string, digest string) (*ImplementationBindings, error) {
	path := filepath.ToSlash(file)
	source, err := p.projectSourceEvidence(path)
	if err != nil {
		return nil, err
	}
	if fmt.Sprintf("%x", sha256.Sum256([]byte(source.text))) != digest {
		return nil, projectNodeEvidenceError(path, "source digest changed before binding")
	}
	violations := make(map[ImplementationSourceViolation]struct{})
	if err := source.collectImplementationSyntax(path, ImplementationSourceExecutableModule, violations); err != nil {
		return nil, err
	}
	if len(violations) > 0 {
		return nil, projectNodeEvidenceError(path, fmt.Sprintf("authored contract violates callable source policy %v", orderedViolations(violations)))
	}
	statements, err := source.statementIndexes(path)
	if err != nil {
		return nil, err
	}
	children := make([][]uint32, len(source.nodes))
	owners := make([]uint32, len(source.nodes))
	graph := make(map[uint32]*implementationDeclaration)
	for _, statement := range statements {
		owners[statement] = statement
		graph[statement] = &implementationDeclaration{}
	}
	var identifiers []uint32
	for index, node := range source.nodes {
		if index == 0 {
			continue
		}
		children[node.parent] = append(children[node.parent], uint32(index))
		if owners[index] == 0 {
			owners[index] = owners[node.parent]
		}
		if node.kind == uint32(SyntaxKindIdentifier) && owners[index] != 0 && source.nodes[owners[index]].kind != uint32(SyntaxKindImportDeclaration) {
			identifiers = append(identifiers, uint32(index))
		}
	}
	symbols, err := p.symbolsAtProjectNodes(path, source, identifiers)
	if err != nil {
		return nil, err
	}
	for position, symbol := range symbols {
		use := identifiers[position]
		parent := source.nodes[use].parent
		if source.nodes[parent].kind == uint32(SyntaxKindShorthandPropertyAssignment) && children[parent][0] == use {
			symbol = nil
			if err := requestProjectJSON(p.client, "getShorthandAssignmentValueSymbol", getTypeAtLocationParams{Snapshot: p.snapshot, Project: p.project, Location: source.location(parent)}, &symbol); err != nil {
				return nil, err
			}
		}
		if symbol == nil {
			continue
		}
		consumer := owners[use]
		entry := graph[consumer]
		for _, handle := range symbol.Declarations {
			site, err := ParseNodeHandle(handle)
			if err != nil {
				return nil, err
			}
			if !sameProjectPath(site.Path, path) {
				continue
			}
			if !source.contains(site) {
				return nil, projectNodeEvidenceError(handle, "reference does not belong to the authored module")
			}
			target := owners[site.Index]
			if target == 0 || target == consumer {
				continue
			}
			switch site.Kind {
			case SyntaxKindImportClause, SyntaxKindImportSpecifier, SyntaxKindNamespaceImport:
				entry.local = append(entry.local, target)
				entry.aliases = append(entry.aliases, site.Index)
				link, err := source.implementationImport(children, use, site.Index, target)
				if err != nil {
					return nil, err
				}
				if link.Export != "" {
					entry.references = append(entry.references, link)
				}
			case SyntaxKindFunctionDeclaration, SyntaxKindTypeAliasDeclaration, SyntaxKindInterfaceDeclaration:
				entry.local = append(entry.local, target)
			}
		}
	}
	return source.selectImplementation(graph, statements, children)
}

func (source projectSourceEvidence) selectImplementation(graph map[uint32]*implementationDeclaration, statements []uint32, children [][]uint32) (*ImplementationBindings, error) {
	result := &ImplementationBindings{source: source, references: make(map[string][]ImplementationReference), omit: make(map[uint32]bool)}
	live := make([]bool, len(source.nodes))
	for _, statement := range statements {
		var name string
		exported := false
		for _, child := range children[statement] {
			switch source.nodes[child].kind {
			case kindNodeList:
				for _, modifier := range children[child] {
					if source.nodes[modifier].kind == uint32(SyntaxKindExportKeyword) {
						exported = true
					}
				}
			case uint32(SyntaxKindIdentifier):
				value, err := source.nodeText(child)
				if err != nil {
					return nil, err
				}
				name = value
			}
		}
		if exported {
			graph[statement].export = name
		}
	}
	for _, statement := range statements {
		if name := graph[statement].export; name != "" {
			result.references[name] = reachableReferences(graph, statement, live)
		}
	}
	for _, statement := range statements {
		if !live[statement] {
			result.omit[statement] = true
		}
	}
	for index, node := range source.nodes {
		if node.kind == uint32(SyntaxKindImportSpecifier) && !live[index] {
			result.omit[uint32(index)] = true
		}
	}
	return result, nil
}

func reachableReferences(graph map[uint32]*implementationDeclaration, root uint32, live []bool) []ImplementationReference {
	visited := make(map[uint32]bool)
	seen := make(map[ImplementationReference]bool)
	pending := []uint32{root}
	var result []ImplementationReference
	for len(pending) > 0 {
		current := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if visited[current] {
			continue
		}
		visited[current] = true
		declaration := graph[current]
		if current != root && declaration.export != "" {
			result = append(result, ImplementationReference{Export: declaration.export})
			continue
		}
		live[current] = true
		for _, alias := range declaration.aliases {
			live[alias] = true
		}
		pending = append(pending, declaration.local...)
		for _, link := range declaration.references {
			if !seen[link] {
				seen[link] = true
				result = append(result, link)
			}
		}
	}
	return result
}

func (source projectSourceEvidence) implementationImport(children [][]uint32, use, alias, statement uint32) (ImplementationReference, error) {
	var link ImplementationReference
	var err error
	for _, child := range children[statement] {
		if source.nodes[child].kind == uint32(SyntaxKindStringLiteral) {
			link.Specifier, err = source.nodeText(child)
			if err != nil {
				return link, err
			}
		}
	}
	if link.Specifier == "" {
		return link, fmt.Errorf("missing implementation import specifier")
	}
	if source.nodes[alias].kind == uint32(SyntaxKindImportClause) {
		link.Export = "default"
	}
	if source.nodes[alias].kind == uint32(SyntaxKindImportSpecifier) {
		for _, child := range children[alias] {
			switch SyntaxKind(source.nodes[child].kind) {
			case SyntaxKindIdentifier, SyntaxKindStringLiteral:
				link.Export, err = source.nodeText(child)
				if err != nil {
					return link, err
				}
			}
			if link.Export != "" {
				break
			}
		}
	}
	for link.Member == "" {
		parent := source.nodes[use].parent
		if parent == 0 || children[parent][0] != use {
			break
		}
		switch SyntaxKind(source.nodes[parent].kind) {
		case SyntaxKindParenthesizedExpression:
			use = parent
			continue
		case SyntaxKindPropertyAccessExpression, SyntaxKindElementAccessExpression, SyntaxKindQualifiedName:
		default:
			return link, nil
		}
		fields := children[parent]
		key := fields[len(fields)-1]
		if source.nodes[parent].kind == uint32(SyntaxKindElementAccessExpression) && source.nodes[key].kind != uint32(SyntaxKindStringLiteral) {
			break
		}
		name, err := source.nodeText(key)
		if err != nil {
			return link, err
		}
		if link.Export == "" {
			link.Export = name
		} else {
			link.Member = name
		}
		use = parent
	}
	return link, nil
}

package artifact

import (
	"fmt"
	"sort"

	"github.com/tsoniclang/gotots/internal/emit/api"
	"github.com/tsoniclang/gotots/internal/emit/typescriptclass"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

type ContractError struct {
	Kind   tsgo.SyntaxKind
	Reason string
}

const (
	contractExportTypeSpace uint8 = 1 << iota
	contractExportValueSpace
)

func (e *ContractError) Error() string {
	return fmt.Sprintf(
		"project observable contract for TS-Go kind %d: %s",
		e.Kind,
		e.Reason,
	)
}

func ProjectContract(
	factory tsgo.Factory,
	statements []tsgo.Statement,
) (Contract, error) {
	if len(statements) == 0 {
		return Contract{}, &ContractError{
			Reason: "materialized artifact has no target declaration",
		}
	}
	nodes := make(map[api.ArtifactFacet][]tsgo.Node)
	exportSpaces := make(map[string]uint8)
	addExport := func(name string, spaces uint8, kind tsgo.SyntaxKind) error {
		if name == "" || spaces == 0 || exportSpaces[name]&spaces != 0 {
			return &ContractError{
				Kind:   kind,
				Reason: "export binding duplicates a target declaration space",
			}
		}
		exportSpaces[name] |= spaces
		return nil
	}
	for _, statement := range statements {
		switch statement := statement.(type) {
		case tsgo.FunctionDeclaration:
			if statement.Type() == nil {
				return Contract{}, &ContractError{
					Kind:   statement.Kind(),
					Reason: "callable surface relies on target inference",
				}
			}
			nodes[api.ArtifactFacetCallableSignature] = append(
				nodes[api.ArtifactFacetCallableSignature],
				factory.FunctionDeclaration(
					statement.Modifiers(),
					statement.AsteriskToken(),
					statement.Name(),
					statement.TypeParameters(),
					statement.Parameters(),
					statement.Type(),
					nil,
				),
			)
			if err := addExport(
				statement.Name().Text(),
				contractExportValueSpace,
				statement.Kind(),
			); err != nil {
				return Contract{}, err
			}
		case tsgo.ClassDeclaration:
			classFacets, err := projectClassContract(factory, statement)
			if err != nil {
				return Contract{}, err
			}
			for facet, node := range classFacets {
				nodes[facet] = append(nodes[facet], node)
			}
			if err := addExport(
				statement.Name().Text(),
				contractExportTypeSpace|contractExportValueSpace,
				statement.Kind(),
			); err != nil {
				return Contract{}, err
			}
		case tsgo.EnumDeclaration:
			nodes[api.ArtifactFacetConstructorSurface] = append(
				nodes[api.ArtifactFacetConstructorSurface],
				statement,
			)
			nodes[api.ArtifactFacetInstanceTypeSurface] = append(
				nodes[api.ArtifactFacetInstanceTypeSurface],
				statement,
			)
			if err := addExport(
				statement.Name().Text(),
				contractExportTypeSpace|contractExportValueSpace,
				statement.Kind(),
			); err != nil {
				return Contract{}, err
			}
		case tsgo.InterfaceDeclaration:
			nodes[api.ArtifactFacetInstanceTypeSurface] = append(
				nodes[api.ArtifactFacetInstanceTypeSurface],
				statement,
			)
			if err := addExport(
				statement.Name().Text(),
				contractExportTypeSpace,
				statement.Kind(),
			); err != nil {
				return Contract{}, err
			}
		case tsgo.TypeAliasDeclaration:
			if _, callable := statement.Type().(tsgo.FunctionTypeNode); callable {
				nodes[api.ArtifactFacetCallableSignature] = append(nodes[api.ArtifactFacetCallableSignature], statement)
			}
			nodes[api.ArtifactFacetInstanceTypeSurface] = append(
				nodes[api.ArtifactFacetInstanceTypeSurface],
				statement,
			)
			if err := addExport(
				statement.Name().Text(),
				contractExportTypeSpace,
				statement.Kind(),
			); err != nil {
				return Contract{}, err
			}
		case tsgo.VariableStatement:
			declarations := statement.DeclarationList().Declarations()
			projected := make([]tsgo.VariableDeclaration, len(declarations))
			for index, declaration := range declarations {
				if declaration.Type() == nil {
					return Contract{}, &ContractError{
						Kind:   declaration.Kind(),
						Reason: "value surface relies on target inference",
					}
				}
				name, ok := declaration.Name().(tsgo.Identifier)
				if !ok {
					return Contract{}, &ContractError{
						Kind:   declaration.Kind(),
						Reason: "observable value binding name is not an identifier",
					}
				}
				if err := addExport(
					name.Text(),
					contractExportValueSpace,
					declaration.Kind(),
				); err != nil {
					return Contract{}, err
				}
				projected[index] = factory.VariableDeclaration(
					declaration.Name(),
					declaration.ExclamationToken(),
					declaration.Type(),
					nil,
				)
				if _, callable := declaration.Type().(tsgo.FunctionTypeNode); callable {
					nodes[api.ArtifactFacetCallableSignature] = append(nodes[api.ArtifactFacetCallableSignature], projected[index])
				}
				constructor, static := projectConstructableValueType(
					factory,
					declaration.Type(),
				)
				if constructor != nil {
					nodes[api.ArtifactFacetConstructorSurface] = append(
						nodes[api.ArtifactFacetConstructorSurface],
						projectVariableSurface(
							factory,
							statement,
							declaration,
							constructor,
						),
					)
				}
				if static != nil {
					nodes[api.ArtifactFacetStaticSurface] = append(
						nodes[api.ArtifactFacetStaticSurface],
						projectVariableSurface(
							factory,
							statement,
							declaration,
							static,
						),
					)
				}
			}
			nodes[api.ArtifactFacetValueSurface] = append(
				nodes[api.ArtifactFacetValueSurface],
				factory.VariableStatement(
					statement.Modifiers(),
					factory.VariableDeclarationList(
						projected,
						statement.DeclarationList().Flags(),
					),
				),
			)
		case tsgo.ExpressionStatement:
			nodes[api.ArtifactFacetImplementation] = append(
				nodes[api.ArtifactFacetImplementation],
				statement,
			)
		default:
			kind := tsgo.SyntaxKind(0)
			if statement != nil {
				kind = statement.Kind()
			}
			return Contract{}, &ContractError{
				Kind:   kind,
				Reason: "declaration form has no closed observable projection",
			}
		}
	}
	exports := make([]string, 0, len(exportSpaces))
	for name := range exportSpaces {
		exports = append(exports, name)
	}
	sort.Strings(exports)
	exportSpecifiers := make([]tsgo.ExportSpecifier, len(exports))
	for index, name := range exports {
		exportSpecifiers[index] = factory.ExportSpecifier(
			false,
			nil,
			factory.Identifier(name),
		)
	}
	nodes[api.ArtifactFacetExportSurface] = []tsgo.Node{
		factory.NamedExports(exportSpecifiers),
	}
	contract := NewContract()
	for facet, facetNodes := range nodes {
		encoded, err := tsgo.EncodeNode(factory.SyntaxList(facetNodes))
		if err != nil {
			return Contract{}, err
		}
		contract, err = contract.withOwnedFacet(facet, encoded)
		if err != nil {
			return Contract{}, err
		}
	}
	contract, err := contract.withOwnedExports(exports)
	if err != nil {
		return Contract{}, err
	}
	if contract.present == 0 {
		return Contract{}, &ContractError{
			Reason: "artifact contains no observable declaration",
		}
	}
	return contract, nil
}

func projectConstructableValueType(
	factory tsgo.Factory,
	typeNode tsgo.TypeNode,
) (tsgo.TypeNode, tsgo.TypeNode) {
	literal, ok := typeNode.(tsgo.TypeLiteralNode)
	if !ok {
		return nil, nil
	}
	var constructors []tsgo.TypeElement
	var static []tsgo.TypeElement
	for _, member := range literal.Members() {
		if _, ok := member.(tsgo.ConstructSignatureDeclaration); ok {
			constructors = append(constructors, member)
		} else {
			static = append(static, member)
		}
	}
	if len(constructors) == 0 {
		return nil, nil
	}
	constructorType := tsgo.TypeNode(factory.TypeLiteralNode(constructors))
	var staticType tsgo.TypeNode
	if len(static) != 0 {
		staticType = factory.TypeLiteralNode(static)
	}
	return constructorType, staticType
}

func projectVariableSurface(
	factory tsgo.Factory,
	statement tsgo.VariableStatement,
	declaration tsgo.VariableDeclaration,
	typeNode tsgo.TypeNode,
) tsgo.VariableStatement {
	return factory.VariableStatement(
		statement.Modifiers(),
		factory.VariableDeclarationList(
			[]tsgo.VariableDeclaration{factory.VariableDeclaration(
				declaration.Name(),
				declaration.ExclamationToken(),
				typeNode,
				nil,
			)},
			statement.DeclarationList().Flags(),
		),
	)
}

func ProjectCoverageContract(
	factory tsgo.Factory,
	statements []tsgo.Statement,
) (Contract, error) {
	if len(statements) != 0 {
		return Contract{}, &ContractError{
			Reason: "coverage-only artifact contains target declarations",
		}
	}
	encoded, err := tsgo.EncodeNode(factory.NamedExports(nil))
	if err != nil {
		return Contract{}, err
	}
	contract, err := NewContract().withOwnedFacet(
		api.ArtifactFacetExportSurface,
		encoded,
	)
	if err != nil {
		return Contract{}, err
	}
	return contract.withOwnedExports(nil)
}

func ProjectFacet(
	facet api.ArtifactFacet,
	node tsgo.Node,
) (Contract, error) {
	if facet == api.ArtifactFacetExportSurface {
		kind := tsgo.SyntaxKind(0)
		if node != nil {
			kind = node.Kind()
		}
		return Contract{}, &ContractError{
			Kind:   kind,
			Reason: "export surface must be projected from complete declarations",
		}
	}
	encoded, err := tsgo.EncodeNode(node)
	if err != nil {
		return Contract{}, err
	}
	return NewContract().withOwnedFacet(facet, encoded)
}

func ProjectClassMemberContract(
	factory tsgo.Factory,
	members []tsgo.ClassElement,
) (Contract, error) {
	return ProjectClassMemberArtifactContract(factory, members, nil)
}

func ProjectClassMemberArtifactContract(
	factory tsgo.Factory,
	members []tsgo.ClassElement,
	support []tsgo.Statement,
) (Contract, error) {
	if len(members) == 0 {
		return Contract{}, &ContractError{
			Reason: "class-member artifact has no target member",
		}
	}
	signatures := make([]tsgo.Node, 0, len(members)+len(support))
	implementations := make([]tsgo.Node, 0, len(members)+len(support))
	for _, member := range members {
		projected, observable, err := projectClassMember(factory, member)
		if err != nil {
			return Contract{}, err
		}
		if !observable {
			kind := tsgo.SyntaxKind(0)
			if member != nil {
				kind = member.Kind()
			}
			return Contract{}, &ContractError{
				Kind:   kind,
				Reason: "class-member contribution has no observable signature",
			}
		}
		signatures = append(signatures, projected)
		implementations = append(implementations, member)
	}
	for _, statement := range support {
		if alias, ok := statement.(tsgo.TypeAliasDeclaration); ok {
			function, callable := alias.Type().(tsgo.FunctionTypeNode)
			if !callable || function.Type() == nil || alias.Name() == nil ||
				len(alias.TypeParameters()) != 0 || len(alias.Modifiers()) != 1 ||
				alias.Modifiers()[0].Kind() != tsgo.SyntaxKindExportKeyword {
				return Contract{}, &ContractError{Kind: alias.Kind(), Reason: "class-member support requires an exported function type"}
			}
			signatures = append(signatures, alias)
			continue
		}
		function, ok := statement.(tsgo.FunctionDeclaration)
		if !ok || function.Name() == nil || function.Type() == nil {
			kind := tsgo.SyntaxKind(0)
			if statement != nil {
				kind = statement.Kind()
			}
			return Contract{}, &ContractError{
				Kind:   kind,
				Reason: "class-member support is not an explicit function declaration",
			}
		}
		signatures = append(signatures, factory.FunctionDeclaration(
			function.Modifiers(),
			function.AsteriskToken(),
			function.Name(),
			function.TypeParameters(),
			function.Parameters(),
			function.Type(),
			nil,
		))
		implementations = append(implementations, statement)
	}
	signature, err := tsgo.EncodeNode(factory.SyntaxList(signatures))
	if err != nil {
		return Contract{}, err
	}
	implementation, err := tsgo.EncodeNode(
		factory.SyntaxList(implementations),
	)
	if err != nil {
		return Contract{}, err
	}
	contract, err := NewContract().withOwnedFacet(
		api.ArtifactFacetCallableSignature,
		signature,
	)
	if err != nil {
		return Contract{}, err
	}
	return contract.withOwnedFacet(
		api.ArtifactFacetImplementation,
		implementation,
	)
}

func projectClassContract(
	factory tsgo.Factory,
	class tsgo.ClassDeclaration,
) (map[api.ArtifactFacet]tsgo.Node, error) {
	constructors := make([]tsgo.ClassElement, 0)
	instance := make([]tsgo.ClassElement, 0)
	static := make([]tsgo.ClassElement, 0)
	for _, member := range class.Members() {
		projected, observable, err := projectClassMember(factory, member)
		if err != nil {
			return nil, err
		}
		if !observable {
			continue
		}
		if _, ok := projected.(tsgo.ConstructorDeclaration); ok {
			constructors = append(constructors, projected)
			continue
		}
		if classMemberIsStatic(projected) {
			static = append(static, projected)
		} else {
			instance = append(instance, projected)
		}
	}
	return map[api.ArtifactFacet]tsgo.Node{
		api.ArtifactFacetConstructorSurface: typescriptclass.Declaration(factory,
			class.Modifiers(),
			class.Name(),
			class.TypeParameters(),
			class.HeritageClauses(),
			constructors,
		),
		api.ArtifactFacetInstanceTypeSurface: typescriptclass.Declaration(factory,
			class.Modifiers(),
			class.Name(),
			class.TypeParameters(),
			class.HeritageClauses(),
			instance,
		),
		api.ArtifactFacetStaticSurface: typescriptclass.Declaration(factory,
			class.Modifiers(),
			class.Name(),
			class.TypeParameters(),
			class.HeritageClauses(),
			static,
		),
	}, nil
}

func projectClassMember(
	factory tsgo.Factory,
	member tsgo.ClassElement,
) (tsgo.ClassElement, bool, error) {
	switch member := member.(type) {
	case tsgo.PropertyDeclaration:
		if member.Type() == nil {
			return nil, false, &ContractError{
				Kind:   member.Kind(),
				Reason: "property surface relies on target inference",
			}
		}
		return factory.PropertyDeclaration(
			member.Modifiers(),
			member.Name(),
			member.PostfixToken(),
			member.Type(),
			nil,
		), true, nil
	case tsgo.MethodDeclaration:
		if member.Type() == nil {
			return nil, false, &ContractError{
				Kind:   member.Kind(),
				Reason: "method surface relies on target inference",
			}
		}
		return factory.MethodDeclaration(
			member.Modifiers(),
			member.AsteriskToken(),
			member.Name(),
			member.PostfixToken(),
			member.TypeParameters(),
			member.Parameters(),
			member.Type(),
			nil,
		), true, nil
	case tsgo.ConstructorDeclaration:
		return factory.ConstructorDeclaration(
			member.Modifiers(),
			member.TypeParameters(),
			member.Parameters(),
			member.Type(),
			nil,
		), true, nil
	case tsgo.GetAccessorDeclaration:
		if member.Type() == nil {
			return nil, false, &ContractError{
				Kind:   member.Kind(),
				Reason: "getter surface relies on target inference",
			}
		}
		return factory.GetAccessorDeclaration(
			member.Modifiers(),
			member.Name(),
			member.TypeParameters(),
			member.Parameters(),
			member.Type(),
			nil,
		), true, nil
	case tsgo.SetAccessorDeclaration:
		return factory.SetAccessorDeclaration(
			member.Modifiers(),
			member.Name(),
			member.TypeParameters(),
			member.Parameters(),
			member.Type(),
			nil,
		), true, nil
	case tsgo.ClassStaticBlockDeclaration:
		return nil, false, nil
	default:
		kind := tsgo.SyntaxKind(0)
		if member != nil {
			kind = member.Kind()
		}
		return nil, false, &ContractError{
			Kind:   kind,
			Reason: "class member has no closed observable projection",
		}
	}
}

func classMemberIsStatic(member tsgo.ClassElement) bool {
	var modifiers []tsgo.ModifierLike
	switch member := member.(type) {
	case tsgo.PropertyDeclaration:
		modifiers = member.Modifiers()
	case tsgo.MethodDeclaration:
		modifiers = member.Modifiers()
	case tsgo.GetAccessorDeclaration:
		modifiers = member.Modifiers()
	case tsgo.SetAccessorDeclaration:
		modifiers = member.Modifiers()
	default:
		return false
	}
	for _, modifier := range modifiers {
		if modifier.Kind() == tsgo.SyntaxKindStaticKeyword {
			return true
		}
	}
	return false
}

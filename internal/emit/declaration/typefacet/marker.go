package typefacet

import (
	"go/types"
	"slices"

	"github.com/tsoniclang/gotots/internal/emit/api"
	"github.com/tsoniclang/gotots/internal/target/tsgo"
)

type Surface uint8

const (
	Concrete Surface = iota + 1
	Ambient
	Identity
)

type Emission struct {
	members  []tsgo.ClassElement
	heritage []tsgo.HeritageClause
	requests []api.RootRequest
}

func (e Emission) Members() []tsgo.ClassElement {
	return slices.Clone(e.members)
}

func (e Emission) Heritage() []tsgo.HeritageClause {
	return slices.Clone(e.heritage)
}

func (e Emission) Requests() []api.RootRequest {
	return slices.Clone(e.requests)
}

func Build(
	context api.Context,
	sourceType types.Type,
	storageType tsgo.TypeNode,
	facets []api.TypeRepresentationFacet,
	surface Surface,
) (Emission, error) {
	if sourceType == nil || surface != Concrete && surface != Ambient && surface != Identity {
		return Emission{}, &api.InvariantError{
			Role:   context.Role(),
			Reason: "type-representation marker input is incomplete",
		}
	}
	selected := slices.Clone(facets)
	slices.Sort(selected)
	for index, facet := range selected {
		if facet != api.TypeRepresentationStorage && facet != api.TypeRepresentationContainerStorage {
			return Emission{}, &api.InvariantError{
				Role:   context.Role(),
				Reason: "type-representation marker facet is invalid",
			}
		}
		if index > 0 && selected[index-1] == facet {
			return Emission{}, &api.InvariantError{
				Role:   context.Role(),
				Reason: "type-representation marker facet is duplicated",
			}
		}
		if storageType == nil {
			return Emission{}, &api.InvariantError{
				Role:   context.Role(),
				Reason: "selected type-representation marker has no target type",
			}
		}
	}
	if len(selected) == 0 || surface == Identity {
		return Emission{}, nil
	}
	var requests []api.RootRequest
	members := make([]tsgo.ClassElement, 0, len(selected))
	implements := make([]tsgo.HeritageClauseElement, 0, len(selected))
	for _, facet := range selected {
		tokenSymbol, contractSymbol := runtimeSymbols(facet)
		token, err := context.Names().Runtime(
			tokenSymbol,
			api.ImportPhaseType,
		)
		if err != nil {
			return Emission{}, err
		}
		contract, err := context.Names().Runtime(
			contractSymbol,
			api.ImportPhaseType,
		)
		if err != nil {
			return Emission{}, err
		}
		modifiers := []tsgo.ModifierLike{context.Factory().ReadonlyKeyword()}
		if surface == Concrete {
			modifiers = append(
				[]tsgo.ModifierLike{context.Factory().DeclareKeyword()},
				modifiers...,
			)
		}
		members = append(members, context.Factory().PropertyDeclaration(
			modifiers,
			context.Factory().ComputedPropertyName(
				token.Expression(context.Factory()),
			),
			nil,
			storageType,
			nil,
		))
		implements = append(
			implements,
			context.Factory().TypeReferenceNode(
				contract.EntityName(context.Factory()),
				[]tsgo.TypeNode{storageType},
			),
		)
		requests = append(
			requests,
			token.Requests()...,
		)
		requests = append(
			requests,
			contract.Requests()...,
		)
	}
	return Emission{
		members: members,
		heritage: []tsgo.HeritageClause{
			context.Factory().HeritageClause(
				tsgo.HeritageClauseTokenKindImplementsKeyword,
				implements,
			),
		},
		requests: api.CombineRequests(requests),
	}, nil
}

func runtimeSymbols(
	facet api.TypeRepresentationFacet,
) (api.RuntimeSymbol, api.RuntimeSymbol) {
	switch facet {
	case api.TypeRepresentationStorage:
		return api.RuntimeStorageTypeToken, api.RuntimeStoredValue
	case api.TypeRepresentationContainerStorage:
		return api.RuntimeContainerStorageToken,
			api.RuntimeContainerStoredValue
	default:
		panic("validated type-representation facet is unhandled")
	}
}

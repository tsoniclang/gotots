package reflectiontype

import "github.com/tsoniclang/gotots/internal/emit/api"

func ValidateRequirements(
	artifact *api.GeneratedArtifact,
	requirements []api.DeclarationRequirement,
) error {
	var definition, values, rawPointer bool
	invalid := func(reason string) error {
		return &api.GeneratedArtifactShapeError{Artifact: artifact.TargetName(), Reason: reason}
	}
	for _, requirement := range requirements {
		selected, ok := requirement.GeneratedArtifact()
		if !ok || selected != artifact {
			return invalid("reflection artifact received a foreign requirement")
		}
		var facet *bool
		switch requirement.Kind() {
		case api.DeclarationRequirementReflectionType:
			facet = &definition
		case api.DeclarationRequirementReflectionValueOperations:
			facet = &values
		case api.DeclarationRequirementReflectionRawPointer:
			facet = &rawPointer
		default:
			return invalid("reflection artifact received a foreign facet")
		}
		if *facet {
			return invalid("reflection artifact received a duplicate facet")
		}
		*facet = true
	}
	if !definition || rawPointer && !values {
		return invalid("reflection artifact is missing a required facet")
	}
	return nil
}

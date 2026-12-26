package trust

import "github.com/djurnel/strictly/governance/inspection/anatomy/artifact"

// Detect executa a auditoria da Lei de Demeter sobre um Artifact.
// O Project resolve o tipo dono de cada método, que pode estar declarado em outro arquivo do pacote.
// Sem Project, apenas o próprio Artifact é consultado.
func Detect(boundary Boundary, project *artifact.Project, target *artifact.Artifact) []Exposure {
	if target == nil {
		return nil
	}
	if project == nil {
		project = artifact.Assemble([]*artifact.Artifact{target})
	}

	fluentMethods := target.FluentMethods()
	var exposures []Exposure

	for behavior := range target.AllBehaviors() {
		ownedFields := project.FieldsOwnedBy(target, behavior.OwnerType)

		behavior.EachChain(func(chain artifact.Chain) {
			if !boundary.Allows(chain, behavior.OwnerAlias, ownedFields, fluentMethods) {
				depth := chain.StrangerDepth(behavior.OwnerAlias, ownedFields)
				exposures = append(exposures, newExposure(chain, depth, boundary.maxDepth))
			}
		})
	}

	return exposures
}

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

	fluentMethods := project.FluentMethods(target)
	var exposures []Exposure

	for behavior := range target.AllBehaviors() {
		ownedFields := project.FieldsOwnedBy(target, behavior.OwnerType)

		behavior.EachChain(func(chain artifact.Chain) {
			exposures = append(exposures, boundary.exposedBy(chain, behavior.OwnerAlias, ownedFields, fluentMethods)...)
		})
	}

	return exposures
}

// exposedBy devolve a exposição de uma cadeia que atravessa a fronteira, ou nada quando ela a respeita.
func (b Boundary) exposedBy(chain artifact.Chain, ownerAlias string, ownedFields, fluentMethods map[string]bool) []Exposure {
	if b.Allows(chain, ownerAlias, ownedFields, fluentMethods) {
		return nil
	}
	depth := chain.StrangerDepth(ownerAlias, ownedFields)
	return []Exposure{newExposure(chain, depth, b.maxDepth)}
}

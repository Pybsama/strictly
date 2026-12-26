package trust

import "github.com/djurnel/strictly/governance/inspection/anatomy/artifact"

// Detect executa a auditoria da Lei de Demeter sobre um Artifact.
// O Project resolve a quem cada salto de uma cadeia é feito, e o tipo dono de cada método, que
// pode estar declarado em outro arquivo do pacote. Sem Project, apenas o próprio Artifact é consultado.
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
			met := encounter{
				chain:         chain,
				hops:          project.Hops(target, chain),
				ownerAlias:    behavior.OwnerAlias,
				ownedFields:   ownedFields,
				fluentMethods: fluentMethods,
			}
			exposures = append(exposures, boundary.exposedBy(met)...)
		})
	}

	return exposures
}

// exposedBy devolve a exposição de uma cadeia que atravessa a fronteira, ou nada quando ela a respeita.
func (b Boundary) exposedBy(met encounter) []Exposure {
	depth := b.depth(met)
	if depth <= b.maxDepth {
		return nil
	}
	return []Exposure{newExposure(met.chain, depth, b.maxDepth)}
}

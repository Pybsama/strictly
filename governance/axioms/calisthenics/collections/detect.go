package collections

import (
	"slices"

	"github.com/diurnel/strictly/governance/inspection/anatomy/artifact"
)

// Detect audita um Artifact contra a Custody: toda manipulação de um campo de coleção deve
// acontecer no seu tipo dedicado e, no nível restritivo, a coleção direta deve estar isolada.
// O Project resolve tipos declarados em outros arquivos e pacotes.
func Detect(custody Custody, project *artifact.Project, target *artifact.Artifact) []Breach {
	if project == nil || target == nil {
		return nil
	}

	var breaches []Breach
	for behavior := range target.AllBehaviors() {
		breaches = append(breaches, custody.misplacedIn(project, target, behavior)...)
	}
	if !custody.isolated {
		return breaches
	}
	for spec := range target.AllTypes() {
		breaches = append(breaches, crowdedIn(project, target, spec)...)
	}
	return breaches
}

func (c Custody) misplacedIn(project *artifact.Project, target *artifact.Artifact, behavior artifact.Behavior) []Breach {
	performer := artifact.Identity{Package: target.Package, Name: behavior.OwnerType()}

	var breaches []Breach
	for handling := range behavior.AllHandlings() {
		possession, found := project.Locate(target, handling.Subject)
		breaches = append(breaches, c.misplacedBy(performer, behavior, handling, possession, found)...)
	}
	for handover := range behavior.AllHandovers() {
		breaches = append(breaches, c.relayedBy(project, target, behavior, handover)...)
	}
	return breaches
}

// relayedBy devolve a quebra de um campo entregue a uma função que o manipula, ela mesma ou
// outra a quem o repasse. Quem executa a manipulação é quem responde por ela: entregar a
// coleção a um método do seu lar é permitido.
func (c Custody) relayedBy(
	project *artifact.Project,
	target *artifact.Artifact,
	behavior artifact.Behavior,
	handover artifact.Handover,
) []Breach {
	possession, found := project.Locate(target, handover.Subject)
	if !found || !possession.HoldsCollection() {
		return nil
	}
	offence, offended := c.strongestOffence(project.Relays(target, handover), possession)
	if !offended {
		return nil
	}
	home, _ := c.homeOf(possession)
	handling := artifact.Handling{Kind: offence.Kind, Subject: handover.Subject, At: handover.At}
	return []Breach{misplaced(behavior, handling, possession, home).handedTo(offence.Routine)}
}

// strongestOffence escolhe, entre as manipulações feitas fora do lar da coleção, a mais forte.
func (c Custody) strongestOffence(relays []artifact.Relay, possession artifact.Possession) (artifact.Relay, bool) {
	var strongest artifact.Relay
	for _, relay := range relays {
		strongest = c.worse(strongest, relay, possession)
	}
	return strongest, strongest.Kind != ""
}

// worse devolve a candidata quando ela é uma quebra mais forte do que a atual.
func (c Custody) worse(current, candidate artifact.Relay, possession artifact.Possession) artifact.Relay {
	if c.permits(candidate.Performer, possession) || !candidate.StrongerThan(current) {
		return current
	}
	return candidate
}

// misplacedBy devolve a quebra de uma manipulação, ou nada quando ela é permitida ou não é de coleção.
func (c Custody) misplacedBy(
	performer artifact.Identity,
	behavior artifact.Behavior,
	handling artifact.Handling,
	possession artifact.Possession,
	found bool,
) []Breach {
	if !found || !possession.HoldsCollection() || c.permits(performer, possession) {
		return nil
	}
	home, _ := c.homeOf(possession)
	return []Breach{misplaced(behavior, handling, possession, home)}
}

// crowdedIn devolve uma quebra para cada coleção direta que divide a estrutura com outros campos.
func crowdedIn(project *artifact.Project, target *artifact.Artifact, spec artifact.TypeSpec) []Breach {
	offenders := slices.DeleteFunc(project.Possessions(target, spec), func(possession artifact.Possession) bool {
		return !possession.HoldsDirectCollection() || possession.Companions() == 0
	})
	breaches := make([]Breach, 0, len(offenders))
	for _, possession := range offenders {
		breaches = append(breaches, crowded(possession))
	}
	return breaches
}

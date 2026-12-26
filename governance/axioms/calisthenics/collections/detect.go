package collections

import (
	"slices"

	"github.com/djurnel/strictly/governance/inspection/anatomy/artifact"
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
	performer := artifact.Identity{Package: target.Package, Name: behavior.OwnerType}

	var breaches []Breach
	for handling := range behavior.AllHandlings() {
		possession, found := project.Locate(target, handling.Subject)
		breaches = append(breaches, c.misplacedBy(performer, behavior, handling, possession, found)...)
	}
	return breaches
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

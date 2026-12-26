package collections

import (
	"fmt"

	"github.com/diurnel/strictly/governance/inspection/anatomy/artifact"
)

// Axiom identifica o axioma julgado por este pacote.
const Axiom = "calisthenics/first-class-collections"

// Níveis de rigor do axioma: o padrão julga quem manipula a coleção;
// o restritivo também exige que a coleção direta esteja sozinha na sua estrutura.
const (
	LevelDefault     = "default"
	LevelRestrictive = "restrictive"
)

// Custody é o Aggregate Root que governa quem pode manipular uma coleção
// e se ela pode dividir uma estrutura com outros campos.
type Custody struct {
	isolated  bool
	entrusted map[artifact.Identity]bool
}

// Establish define a custódia no nível pedido. Os tipos dedicados são estruturas com campos
// auxiliares que o projeto aceita como lar das suas coleções diretas.
func Establish(level string, dedicated []artifact.Identity) (Custody, error) {
	if level != "" && level != LevelDefault && level != LevelRestrictive {
		return Custody{}, fmt.Errorf(
			"unknown level %q for %s (want %q or %q)", level, Axiom, LevelDefault, LevelRestrictive,
		)
	}
	entrusted := make(map[artifact.Identity]bool, len(dedicated))
	for _, id := range dedicated {
		entrusted[id] = true
	}
	return Custody{isolated: level == LevelRestrictive, entrusted: entrusted}, nil
}

// homeOf devolve o único tipo autorizado a manipular a coleção do campo, se houver.
func (c Custody) homeOf(possession artifact.Possession) (artifact.Identity, bool) {
	if !possession.HoldsDirectCollection() {
		return possession.CollectionType(), true
	}
	owner := possession.OwnerType()
	if !possession.IsOwned() {
		// Uma coleção direta em variável de pacote não pertence a tipo algum.
		return artifact.Identity{}, false
	}
	if possession.Companions() == 0 || c.entrusted[owner] {
		return owner, true
	}
	return artifact.Identity{}, false
}

// permits verifica se o comportamento pertence ao lar da coleção.
func (c Custody) permits(performer artifact.Identity, possession artifact.Possession) bool {
	home, exists := c.homeOf(possession)
	return exists && performer.Name != "" && performer == home
}

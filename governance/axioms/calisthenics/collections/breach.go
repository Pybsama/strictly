// Package collections julga o axioma calisthenics/first-class-collections:
// toda coleção tem um tipo próprio, dono de todo o comportamento sobre ela.
package collections

import (
	"fmt"

	"github.com/diurnel/strictly/governance/inspection/anatomy/artifact"
)

var verbs = map[artifact.HandlingKind]string{
	artifact.HandlingMutation:    "mutated",
	artifact.HandlingIteration:   "iterated",
	artifact.HandlingAggregation: "aggregated",
}

// Breach representa uma coleção manipulada fora do seu tipo dedicado,
// ou dividindo uma estrutura com outros campos no nível restritivo.
type Breach struct {
	Axiom      string
	Collection string                // Campo junto do dono (ex: Cart.items)
	Behavior   string                // Vazio quando a quebra é de isolamento
	Kind       artifact.HandlingKind // Vazio quando a quebra é de isolamento
	Through    string                // Função que recebeu o campo e o manipulou; vazio na manipulação direta
	Home       string                // Tipo dedicado da coleção; vazio quando ela não tem um
	Companions int                   // Outros campos que dividem a estrutura (isolamento)
	At         artifact.Location
}

// Guidance retorna a orientação concisa de correção.
func (b Breach) Guidance() string {
	if b.Behavior == "" {
		return fmt.Sprintf(
			"collection '%s' shares its struct with %d other field(s); isolate it as the only field of a dedicated type",
			b.Collection, b.Companions,
		)
	}
	if b.Home == "" {
		return fmt.Sprintf(
			"collection '%s' is %s in %s outside a First-Class Collection; wrap it in a dedicated type that owns this behavior",
			b.Collection, verbs[b.Kind], b.scene(),
		)
	}
	return fmt.Sprintf(
		"collection '%s' is %s in %s outside its dedicated type '%s'; move this behavior into '%s'",
		b.Collection, verbs[b.Kind], b.scene(), b.Home, b.Home,
	)
}

// scene nomeia onde a manipulação acontece: no próprio comportamento,
// ou na função para a qual ele entregou o campo.
func (b Breach) scene() string {
	if b.Through == "" {
		return fmt.Sprintf("'%s'", b.Behavior)
	}
	return fmt.Sprintf("'%s' through '%s'", b.Behavior, b.Through)
}

// handedTo devolve a quebra como causada pela função que recebeu o campo.
func (b Breach) handedTo(routine string) Breach {
	b.Through = routine
	return b
}

func misplaced(behavior artifact.Behavior, handling artifact.Handling, possession artifact.Possession, home artifact.Identity) Breach {
	return Breach{
		Axiom:      Axiom,
		Collection: possession.Label(),
		Behavior:   behavior.Name,
		Kind:       handling.Kind,
		Home:       home.Name,
		At:         handling.At,
	}
}

func crowded(possession artifact.Possession) Breach {
	return Breach{
		Axiom:      Axiom,
		Collection: possession.Label(),
		Companions: possession.Companions(),
		At:         possession.Field.At,
	}
}

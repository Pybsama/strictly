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
	Collection string // Campo junto do dono (ex: Cart.items)
	Scene      Scene  // Onde e como a coleção foi manipulada; vazia quando a quebra é de isolamento
	Home       string // Tipo dedicado da coleção; vazio quando ela não tem um
	Companions int    // Outros campos que dividem a estrutura (isolamento)
	At         artifact.Location
}

// Guidance retorna a orientação concisa de correção.
func (b Breach) Guidance() string {
	if b.Scene.isEmpty() {
		return fmt.Sprintf(
			"collection '%s' shares its struct with %d other field(s); isolate it as the only field of a dedicated type",
			b.Collection, b.Companions,
		)
	}
	if b.Home == "" {
		return fmt.Sprintf(
			"collection '%s' is %s outside a First-Class Collection; wrap it in a dedicated type that owns this behavior",
			b.Collection, b.Scene,
		)
	}
	return fmt.Sprintf(
		"collection '%s' is %s outside its dedicated type '%s'; move this behavior into '%s'",
		b.Collection, b.Scene, b.Home, b.Home,
	)
}

// handedTo devolve a quebra como causada pela função que recebeu o campo.
func (b Breach) handedTo(routine string) Breach {
	b.Scene = b.Scene.handedTo(routine)
	return b
}

// Scene é a manipulação de uma coleção fora do seu lar: o comportamento que a fez, a sua
// natureza e, quando o comportamento entregou o campo a outra função, a função que a executou.
type Scene struct {
	Behavior string
	Kind     artifact.HandlingKind
	Through  string // Função que recebeu o campo e o manipulou; vazio na manipulação direta
}

// isEmpty informa se não houve manipulação: a quebra é de isolamento.
func (s Scene) isEmpty() bool {
	return s.Behavior == ""
}

// String descreve a manipulação e onde ela acontece: no próprio comportamento, ou na função
// para a qual ele entregou o campo (ex: mutated in 'Add' through 'grow').
func (s Scene) String() string {
	if s.Through == "" {
		return fmt.Sprintf("%s in '%s'", verbs[s.Kind], s.Behavior)
	}
	return fmt.Sprintf("%s in '%s' through '%s'", verbs[s.Kind], s.Behavior, s.Through)
}

// handedTo devolve a manipulação como executada pela função que recebeu o campo.
func (s Scene) handedTo(routine string) Scene {
	s.Through = routine
	return s
}

func misplaced(behavior artifact.Behavior, handling artifact.Handling, possession artifact.Possession, home artifact.Identity) Breach {
	return Breach{
		Collection: possession.Label(),
		Scene:      Scene{Behavior: behavior.Name, Kind: handling.Kind},
		Home:       home.Name,
		At:         handling.At,
	}
}

func crowded(possession artifact.Possession) Breach {
	return Breach{
		Collection: possession.Label(),
		Companions: possession.Companions(),
		At:         possession.Field.At,
	}
}

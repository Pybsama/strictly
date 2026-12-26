// Package branching julga o axioma calisthenics/no-else: nenhum ramo else.
package branching

import (
	"fmt"

	"github.com/djurnel/strictly/governance/inspection/anatomy/artifact"
)

// Breach representa o uso de uma ramificação else onde uma cláusula de guarda deveria existir.
type Breach struct {
	Axiom    string
	Behavior string
	At       artifact.Location
}

// Guidance retorna a orientação concisa de correção.
func (b Breach) Guidance() string {
	return fmt.Sprintf(
		"avoid 'else' in '%s': handle edge cases upfront with an early return (guard clause)",
		b.Behavior,
	)
}

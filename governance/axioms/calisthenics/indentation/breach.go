// Package indentation julga o axioma calisthenics/one-level-indentation:
// um nível de bloco de controle por comportamento.
package indentation

import (
	"fmt"

	"github.com/djurnel/strictly/governance/inspection/anatomy/artifact"
)

// Breach representa um comportamento que se transformou em código "flecha" (arrow code).
type Breach struct {
	Axiom       string
	Behavior    string
	ActualDepth int
	MaxAllowed  int
	At          artifact.Location
}

// Guidance retorna a orientação concisa de correção.
func (b Breach) Guidance() string {
	return fmt.Sprintf(
		"arrow code detected in '%s': indentation depth %d exceeds limit of %d; extract nested block into a cohesive helper",
		b.Behavior, b.ActualDepth, b.MaxAllowed,
	)
}

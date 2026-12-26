package trust

import (
	"fmt"
	"strings"

	"github.com/djurnel/strictly/governance/inspection/anatomy/artifact"
)

// Exposure representa o instante em que a carteira é entregue a um estranho.
type Exposure struct {
	Axiom      string
	Expression string
	Depth      int
	MaxAllowed int
	At         artifact.Location
}

// Guidance retorna a orientação concisa de correção no idioma do domínio.
func (e Exposure) Guidance() string {
	return fmt.Sprintf(
		"don't hand your wallet to strangers: '%s' reaches %d hops deep (max %d); ask the immediate friend instead",
		e.Expression, e.Depth, e.MaxAllowed,
	)
}

func newExposure(chain artifact.Chain, depth, maxAllowed int) Exposure {
	return Exposure{
		Axiom:      Axiom,
		Expression: chain.Initiator + "." + strings.Join(chain.Steps, "."),
		Depth:      depth,
		MaxAllowed: maxAllowed,
		At:         chain.At,
	}
}

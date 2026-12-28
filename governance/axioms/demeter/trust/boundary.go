// Package trust julga o axioma demeter/train-wreck: um comportamento não fala com estranhos.
package trust

import "github.com/diurnel/strictly/governance/inspection/anatomy/artifact"

// Axiom identifica o axioma julgado por este pacote.
const Axiom = "demeter/train-wreck"

// Boundary é o Aggregate Root que governa até onde um objeto pode navegar em colaboradores.
type Boundary struct {
	maxDepth    int
	allowFluent bool
}

// Establish define a fronteira de confiança da Lei de Demeter.
func Establish(maxDepth int, allowFluent bool) Boundary {
	if maxDepth <= 0 {
		maxDepth = 1
	}
	return Boundary{
		maxDepth:    maxDepth,
		allowFluent: allowFluent,
	}
}

// encounter é uma cadeia diante da fronteira: os seus saltos já resolvidos no Project e o que o
// comportamento que a escreve possui.
type encounter struct {
	chain         artifact.Chain
	hops          artifact.Hops
	behavior      artifact.Behavior
	ownedFields   map[string]bool
	fluentMethods map[string]bool
}

// depth mede quantos estranhos a cadeia atravessa além de um amigo imediato.
func (b Boundary) depth(met encounter) int {
	if met.chain.IsPackageCall {
		return 0
	}
	if b.allowFluent && met.hops.StayOnReceiver(met.fluentMethods) {
		return 0
	}
	strangers := met.hops.Strangers()
	if met.behavior.ReachesOwnedField(met.chain, met.ownedFields) {
		return max(strangers-1, 0)
	}
	return strangers
}

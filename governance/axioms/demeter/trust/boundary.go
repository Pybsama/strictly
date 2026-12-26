// Package trust julga o axioma demeter/train-wreck: um comportamento não fala com estranhos.
package trust

import (
	"slices"

	"github.com/djurnel/strictly/governance/inspection/anatomy/artifact"
)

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

// Allows verifica se uma cadeia de colaboração respeita a fronteira de confiança.
func (b Boundary) Allows(
	chain artifact.Chain,
	ownerAlias string,
	ownedFields, fluentMethods map[string]bool,
) bool {
	if chain.IsPackageCall {
		return true
	}
	if chain.StrangerDepth(ownerAlias, ownedFields) <= b.maxDepth {
		return true
	}
	if b.allowFluent && b.staysOnSameReceiver(chain.Steps, fluentMethods) {
		return true
	}
	return false
}

// staysOnSameReceiver verifica se cada salto intermediário retorna o próprio receptor.
// O último salto pode ser um método terminal (ex: Build(), Execute(), Save()).
func (b Boundary) staysOnSameReceiver(steps []string, fluentMethods map[string]bool) bool {
	if len(steps) < 2 || len(fluentMethods) == 0 {
		return false
	}
	intermediate := steps[:len(steps)-1]
	return !slices.ContainsFunc(intermediate, func(step string) bool { return !fluentMethods[step] })
}

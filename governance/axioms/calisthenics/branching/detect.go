package branching

import (
	"iter"

	"github.com/diurnel/strictly/governance/inspection/anatomy/artifact"
)

// Detect inspeciona os blocos condicionais de um Artifact em busca de ramos else.
func Detect(policy Policy, target *artifact.Artifact) []Breach {
	if !policy.forbidElse || target == nil {
		return nil
	}

	var found findings
	for behavior := range target.AllBehaviors() {
		found.inspectAll(behavior.Name, behavior.AllBlocks())
	}
	return found
}

// findings acumula as quebras à medida que os blocos de um Artifact são percorridos.
type findings []Breach

func (f *findings) inspectAll(behaviorName string, blocks iter.Seq[artifact.Block]) {
	for block := range blocks {
		f.inspectBlock(behaviorName, block)
	}
}

// inspectBlock reporta o else do próprio bloco e depois desce pelos dois ramos.
// O ramo else é inspecionado como bloco: em um `else if`, ele carrega o seu próprio else.
func (f *findings) inspectBlock(behaviorName string, block artifact.Block) {
	if block.HasElse {
		*f = append(*f, Breach{
			Axiom:    Axiom,
			Behavior: behaviorName,
			At:       block.ElseAt,
		})
	}
	f.inspectAll(behaviorName, block.AllChildren())
	if block.ElseBranch != nil {
		f.inspectBlock(behaviorName, *block.ElseBranch)
	}
}

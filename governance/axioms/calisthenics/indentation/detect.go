package indentation

import (
	"iter"

	"github.com/djurnel/strictly/governance/inspection/anatomy/artifact"
)

// Detect audita todos os comportamentos de um Artifact contra o Ceiling de indentação.
func Detect(ceiling Ceiling, target *artifact.Artifact) []Breach {
	if target == nil {
		return nil
	}

	var found findings
	for behavior := range target.AllBehaviors() {
		found.walkAll(ceiling, behavior.Name, behavior.AllBlocks(), 1)
	}
	return found
}

// findings acumula as quebras à medida que os blocos de um Artifact são percorridos.
type findings []Breach

func (f *findings) walkAll(ceiling Ceiling, behaviorName string, blocks iter.Seq[artifact.Block], depth int) {
	for block := range blocks {
		f.walkBlock(ceiling, behaviorName, block, depth)
	}
}

// walkBlock reporta o bloco que passa do Ceiling ou desce pelos seus dois ramos.
// O ramo else fica no mesmo nível de decisão do if, inclusive ao longo de uma cadeia de `else if`.
func (f *findings) walkBlock(ceiling Ceiling, behaviorName string, block artifact.Block, depth int) {
	if ceiling.ExceededBy(depth) {
		// Não reporta filhos do mesmo bloco já violado para evitar ruído de tokens
		*f = append(*f, Breach{
			Axiom:       Axiom,
			Behavior:    behaviorName,
			ActualDepth: depth,
			MaxAllowed:  ceiling.maxDepth,
			At:          block.At,
		})
		return
	}
	f.walkAll(ceiling, behaviorName, block.AllChildren(), depth+1)
	if block.ElseBranch != nil {
		f.walkBlock(ceiling, behaviorName, *block.ElseBranch, depth)
	}
}

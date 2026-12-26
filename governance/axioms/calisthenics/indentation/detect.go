package indentation

import "github.com/djurnel/strictly/governance/inspection/anatomy/artifact"

// Detect audita todos os comportamentos de um Artifact contra o Ceiling de indentação.
func Detect(ceiling Ceiling, target *artifact.Artifact) []Breach {
	if target == nil {
		return nil
	}

	var found findings
	for behavior := range target.AllBehaviors() {
		found.walkBlocks(ceiling, behavior.Name, behavior.Blocks, 1)
	}
	return found
}

// findings acumula as quebras à medida que os blocos de um Artifact são percorridos.
type findings []Breach

func (f *findings) walkBlocks(ceiling Ceiling, behaviorName string, blocks []artifact.Block, depth int) {
	for _, block := range blocks {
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
	f.walkBlocks(ceiling, behaviorName, block.Children, depth+1)
	if block.ElseBranch != nil {
		f.walkBlock(ceiling, behaviorName, *block.ElseBranch, depth)
	}
}

package indentation

import "github.com/djurnel/strictly/governance/inspection/anatomy/artifact"

// Detect audita todos os comportamentos de um Artifact contra o Ceiling de indentação.
func Detect(ceiling Ceiling, target *artifact.Artifact) []Breach {
	if target == nil {
		return nil
	}

	var breaches []Breach
	for behavior := range target.AllBehaviors() {
		breaches = append(breaches, walkBlocks(ceiling, behavior.Name, behavior.Blocks, 1)...)
	}
	return breaches
}

func walkBlocks(ceiling Ceiling, behaviorName string, blocks []artifact.Block, depth int) []Breach {
	var breaches []Breach
	for _, block := range blocks {
		breaches = append(breaches, walkBlock(ceiling, behaviorName, block, depth)...)
	}
	return breaches
}

// walkBlock reporta o bloco que passa do Ceiling ou desce pelos seus dois ramos.
// O ramo else fica no mesmo nível de decisão do if, inclusive ao longo de uma cadeia de `else if`.
func walkBlock(ceiling Ceiling, behaviorName string, block artifact.Block, depth int) []Breach {
	if ceiling.ExceededBy(depth) {
		// Não reporta filhos do mesmo bloco já violado para evitar ruído de tokens
		return []Breach{{
			Axiom:       Axiom,
			Behavior:    behaviorName,
			ActualDepth: depth,
			MaxAllowed:  ceiling.maxDepth,
			At:          block.At,
		}}
	}
	breaches := walkBlocks(ceiling, behaviorName, block.Children, depth+1)
	if block.ElseBranch != nil {
		breaches = append(breaches, walkBlock(ceiling, behaviorName, *block.ElseBranch, depth)...)
	}
	return breaches
}

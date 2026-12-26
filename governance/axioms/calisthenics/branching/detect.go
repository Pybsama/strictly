package branching

import "github.com/djurnel/strictly/governance/inspection/anatomy/artifact"

// Detect inspeciona os blocos condicionais de um Artifact em busca de ramos else.
func Detect(policy Policy, target *artifact.Artifact) []Breach {
	if !policy.forbidElse || target == nil {
		return nil
	}

	var breaches []Breach
	for behavior := range target.AllBehaviors() {
		breaches = append(breaches, inspectBlocks(behavior.Name, behavior.Blocks)...)
	}
	return breaches
}

func inspectBlocks(behaviorName string, blocks []artifact.Block) []Breach {
	var breaches []Breach
	for _, block := range blocks {
		breaches = append(breaches, inspectBlock(behaviorName, block)...)
	}
	return breaches
}

// inspectBlock reporta o else do próprio bloco e depois desce pelos dois ramos.
// O ramo else é inspecionado como bloco: em um `else if`, ele carrega o seu próprio else.
func inspectBlock(behaviorName string, block artifact.Block) []Breach {
	var breaches []Breach
	if block.HasElse {
		breaches = append(breaches, Breach{
			Axiom:    Axiom,
			Behavior: behaviorName,
			At:       block.ElseAt,
		})
	}
	breaches = append(breaches, inspectBlocks(behaviorName, block.Children)...)
	if block.ElseBranch != nil {
		breaches = append(breaches, inspectBlock(behaviorName, *block.ElseBranch)...)
	}
	return breaches
}

package artifact

import (
	"iter"
	"slices"
)

// BlockKind classifica a natureza de um bloco de controle de fluxo.
type BlockKind string

// Naturezas de bloco de controle reconhecidas em qualquer linguagem.
const (
	BlockIf     BlockKind = "IF"
	BlockLoop   BlockKind = "LOOP"
	BlockSwitch BlockKind = "SWITCH"
	BlockSelect BlockKind = "SELECT"
)

// Block representa uma estrutura de controle de fluxo aninhada dentro de um Behavior.
type Block struct {
	Kind       BlockKind
	HasElse    bool
	ElseAt     Location
	At         Location
	Children   Blocks
	ElseBranch *Block
}

// AllChildren percorre os blocos aninhados diretamente neste.
func (b Block) AllChildren() iter.Seq[Block] {
	return b.Children.All()
}

// Blocks são os blocos de controle de um mesmo nível de aninhamento.
type Blocks []Block

// All percorre os blocos na ordem em que aparecem no código.
func (b Blocks) All() iter.Seq[Block] {
	return slices.Values(b)
}

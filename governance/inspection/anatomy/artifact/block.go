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
	At         Location
	Children   Blocks
	ElseBranch *Block // O ramo else, situado onde começa o que vem depois da palavra else; nil quando não há
}

// Else devolve o ramo else do bloco, quando ele tem um.
func (b Block) Else() (Block, bool) {
	if b.ElseBranch == nil {
		return Block{}, false
	}
	return *b.ElseBranch, true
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

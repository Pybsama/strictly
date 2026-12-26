package artifact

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
	Children   []Block
	ElseBranch *Block
}

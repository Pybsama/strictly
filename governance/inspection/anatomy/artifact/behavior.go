package artifact

import (
	"iter"
	"slices"
)

// Behavior representa um comportamento executável (método ou função).
type Behavior struct {
	Name            string
	OwnerType       string     // Vazio se for função isolada; nome da struct/classe se for método
	OwnerAlias      string     // Alias do receiver (ex: "c", "this", "self")
	OwnerParameters Parameters // Parâmetros de tipo como o receiver os nomeia (func (s *Stack[E]))
	ReturnType      string     // ex: "QueryBuilder" (normalizado sem ponteiro/referência)
	Result          Reference  // Forma do primeiro valor devolvido; zero quando não devolve nada
	Chains          Chains
	Blocks          Blocks
	Handlings       Handlings
	Intakes         Intakes   // Manipulações aplicadas aos próprios parâmetros
	Handovers       Handovers // Campos entregues como argumento a outras funções
	Forwards        Forwards  // Parâmetros repassados como argumento a outras funções
	Yields          Access    // Campo ou variável de pacote devolvido como está; zero quando não há
	Nested          Behaviors
	IsExported      bool     // Visível fora do pacote
	Inputs          Inputs   // Parâmetros declarados, na ordem
	Accessor        Accessor // Preenchido quando o corpo só devolve ou só grava um campo do dono
	LineCount       int      // Linhas da declaração, da assinatura ao fim do corpo
	At              Location
}

// Input é um parâmetro declarado por um Behavior.
type Input struct {
	Name      string
	Type      Reference // Forma do tipo declarado do parâmetro
	Primitive string    // Nome do primitivo declarado, também atrás de ponteiro; vazio quando não é um
	At        Location
}

// Inputs são os parâmetros de um Behavior, na ordem em que foram declarados.
type Inputs []Input

// All percorre os parâmetros na ordem de declaração.
func (i Inputs) All() iter.Seq[Input] {
	return slices.Values(i)
}

// AccessorKind diz o que um método de acesso faz com o campo.
type AccessorKind string

// Formas de método de acesso.
const (
	AccessorGetter AccessorKind = "GETTER" // O corpo é só `return dono.campo`
	AccessorSetter AccessorKind = "SETTER" // O corpo é só `dono.campo = parâmetro`
)

// Accessor descreve um método cujo corpo inteiro é devolver ou gravar um campo do seu dono.
type Accessor struct {
	Kind  AccessorKind
	Field string
}

// AllInputs percorre os parâmetros declarados por este comportamento.
func (b Behavior) AllInputs() iter.Seq[Input] {
	return b.Inputs.All()
}

// EachChain percorre todas as cadeias de colaboração deste comportamento e seus blocos internos.
func (b Behavior) EachChain(visit func(Chain)) {
	b.Chains.Each(visit)
	b.Nested.EachChain(visit)
}

// AllBlocks percorre os blocos de controle do primeiro nível deste comportamento.
func (b Behavior) AllBlocks() iter.Seq[Block] {
	return b.Blocks.All()
}

// AllHandlings percorre as manipulações de coleção feitas por este comportamento.
func (b Behavior) AllHandlings() iter.Seq[Handling] {
	return b.Handlings.All()
}

// AllHandovers percorre os campos que este comportamento entrega a outras funções.
func (b Behavior) AllHandovers() iter.Seq[Handover] {
	return b.Handovers.All()
}

// IsIdle informa se o comportamento não tem bloco de controle, cadeia nem manipulação ou entrega
// de coleção: nada que um axioma possa julgar.
func (b Behavior) IsIdle() bool {
	return len(b.Blocks)+len(b.Chains)+len(b.Handlings)+len(b.Handovers) == 0
}

// ReturnsTraceable informa se o primeiro valor devolvido leva a algum tipo declarado.
func (b Behavior) ReturnsTraceable() bool {
	return b.Result.IsTraceable()
}

// IsFluentMethod retorna true quando o método devolve o próprio tipo do seu dono (Fluent Interface).
func (b Behavior) IsFluentMethod() bool {
	return b.OwnerType != "" && b.ReturnType != "" && b.OwnerType == b.ReturnType
}

// Behaviors são os comportamentos declarados em um Artifact ou aninhados em outro Behavior.
type Behaviors []Behavior

// All percorre os comportamentos na ordem de declaração.
func (b Behaviors) All() iter.Seq[Behavior] {
	return slices.Values(b)
}

// EachChain percorre as cadeias de colaboração de todos os comportamentos.
func (b Behaviors) EachChain(visit func(Chain)) {
	for _, behavior := range b {
		behavior.EachChain(visit)
	}
}

// FluentMethods devolve um índice rápido dos métodos que devolvem o próprio dono.
func (b Behaviors) FluentMethods() map[string]bool {
	fluent := make(map[string]bool)
	for _, behavior := range b.returningOwner() {
		fluent[behavior.Name] = true
	}
	return fluent
}

// returningOwner devolve apenas os métodos de Fluent Interface.
func (b Behaviors) returningOwner() Behaviors {
	return slices.DeleteFunc(slices.Clone(b), func(behavior Behavior) bool {
		return !behavior.IsFluentMethod()
	})
}

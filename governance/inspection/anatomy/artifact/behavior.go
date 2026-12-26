package artifact

import (
	"iter"
	"slices"
)

// Behavior representa um comportamento executável (método ou função).
type Behavior struct {
	Name       string
	OwnerType  string    // Vazio se for função isolada; nome da struct/classe se for método
	OwnerAlias string    // Alias do receiver (ex: "c", "this", "self")
	ReturnType string    // ex: "QueryBuilder" (normalizado sem ponteiro/referência)
	Result     Reference // Forma do primeiro valor devolvido; zero quando não devolve nada
	Chains     Chains
	Blocks     []Block
	Handlings  Handlings
	Nested     Behaviors
}

// EachChain percorre todas as cadeias de colaboração deste comportamento e seus blocos internos.
func (b Behavior) EachChain(visit func(Chain)) {
	b.Chains.Each(visit)
	b.Nested.EachChain(visit)
}

// AllHandlings percorre as manipulações de coleção feitas por este comportamento.
func (b Behavior) AllHandlings() iter.Seq[Handling] {
	return b.Handlings.All()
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

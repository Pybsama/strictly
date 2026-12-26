package artifact

import (
	"iter"
	"slices"
)

// HandlingKind classifica o que um Behavior faz com uma coleção.
type HandlingKind string

const (
	HandlingMutation    HandlingKind = "MUTATION"
	HandlingIteration   HandlingKind = "ITERATION"
	HandlingAggregation HandlingKind = "AGGREGATION"
)

// Access identifica um campo alcançado a partir de uma variável de tipo conhecido
// (ex: c.items => Root Cart, Path [items]).
type Access struct {
	Root Reference
	Path Path
}

// Reaching devolve um novo Access um campo mais fundo, sem alterar o original.
func (a Access) Reaching(field string) Access {
	return Access{Root: a.Root, Path: a.Path.Through(field)}
}

// ReachesField informa se o Access chega a um campo, e não apenas à variável raiz.
func (a Access) ReachesField() bool {
	return len(a.Path) > 0
}

// Matches informa se dois Access apontam para o mesmo campo.
func (a Access) Matches(other Access) bool {
	return a.Root == other.Root && a.Path.Equals(other.Path)
}

// Path é a sequência de nomes de campo percorrida a partir da variável raiz de um Access.
type Path []string

// Through devolve um novo Path um campo mais fundo, sem alterar o original.
func (p Path) Through(field string) Path {
	deeper := make(Path, 0, len(p)+1)
	deeper = append(deeper, p...)
	return append(deeper, field)
}

// Equals informa se os dois caminhos passam pelos mesmos campos, na mesma ordem.
func (p Path) Equals(other Path) bool {
	return slices.Equal(p, other)
}

// Handling é uma operação típica de coleção (mutação, iteração ou agregação)
// aplicada a um campo dentro de um Behavior.
type Handling struct {
	Kind    HandlingKind
	Subject Access
	At      Location
}

// Handlings são as manipulações de coleção encontradas em um Behavior.
type Handlings []Handling

// All percorre as manipulações na ordem em que aparecem no código.
func (h Handlings) All() iter.Seq[Handling] {
	return slices.Values(h)
}

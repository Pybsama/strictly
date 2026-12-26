package artifact

import (
	"iter"
	"slices"
	"strings"
)

// HandlingKind classifica o que um Behavior faz com uma coleção.
type HandlingKind string

// O que um Behavior pode fazer com uma coleção: alterá-la, percorrê-la ou derivar um valor dela.
const (
	HandlingMutation    HandlingKind = "MUTATION"
	HandlingIteration   HandlingKind = "ITERATION"
	HandlingAggregation HandlingKind = "AGGREGATION"
)

// Access identifica um campo alcançado a partir de uma variável de tipo conhecido
// (ex: c.items => Root Cart, Path [items]). O caminho também pode passar pelo elemento de uma
// coleção (orders[0].lines) e pelo resultado de um método (repo.Cart().items).
type Access struct {
	Root Reference
	Path Path
}

// Reaching devolve um novo Access um campo mais fundo, sem alterar o original.
func (a Access) Reaching(field string) Access {
	return Access{Root: a.Root, Path: a.Path.Through(field)}
}

// Element devolve o Access de um elemento da coleção apontada por este.
func (a Access) Element() Access {
	if len(a.Path) == 0 && a.Root.Shape == ShapeCollection {
		return Access{Root: a.Root.Element()}
	}
	return Access{Root: a.Root, Path: a.Path.Through(elementStep)}
}

// Calling devolve o Access do resultado de um método chamado no valor apontado por este.
func (a Access) Calling(method string) Access {
	return Access{Root: a.Root, Path: a.Path.Through(method + callSuffix)}
}

// ReachesField informa se o Access termina em um campo, e não na variável raiz,
// em um elemento ou no resultado de um método.
func (a Access) ReachesField() bool {
	return a.Path.endsAtField()
}

// Matches informa se dois Access apontam para o mesmo campo.
func (a Access) Matches(other Access) bool {
	return a.Root == other.Root && a.Path.Equals(other.Path)
}

// Passos de um Path que não são nomes de campo. Nenhum deles é um identificador válido.
const (
	elementStep = "[]" // O elemento de uma coleção
	callSuffix  = "()" // O resultado de um método (ex: "Cart()")
)

// Path é a sequência de passos percorrida a partir da variável raiz de um Access:
// nomes de campo, elementos de coleção e resultados de método.
type Path []string

// endsAtField informa se o último passo do caminho é um campo.
func (p Path) endsAtField() bool {
	if len(p) == 0 {
		return false
	}
	last := p[len(p)-1]
	return last != elementStep && !strings.HasSuffix(last, callSuffix)
}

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

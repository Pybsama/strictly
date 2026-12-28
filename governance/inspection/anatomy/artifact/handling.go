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
	if len(a.Path) == 0 && a.Root.Holds() {
		return Access{Root: a.Root.Element()}
	}
	return Access{Root: a.Root, Path: a.Path.Through(elementStep)}
}

// Leading devolve o Access do que a primeira variável de um range recebe: o elemento,
// quando se percorre um iterador de um valor por vez; nada rastreável, em qualquer outro caso.
func (a Access) Leading() Access {
	if len(a.Path) == 0 && a.Root.Holds() {
		return Access{Root: a.Root.Leading()}
	}
	return Access{Root: a.Root, Path: a.Path.Through(leadingStep)}
}

// IsSubject informa se o Access pode ser o alvo de uma manipulação de coleção: um campo,
// uma variável de pacote ou o resultado de uma chamada, que pode entregar um dos dois.
func (a Access) IsSubject() bool {
	if len(a.Path) == 0 {
		return a.Root.Shape == ShapeVariable || a.Root.Shape == ShapeResult
	}
	return a.Path.endsAtField() || a.Path.endsAtCall()
}

// function devolve a função de pacote cujo resultado é o próprio Access, sem nenhum passo além.
func (a Access) function() (Reference, bool) {
	return a.Root, len(a.Path) == 0 && a.Root.Shape == ShapeResult
}

// Steps percorre os passos do caminho, do primeiro ao último.
func (a Access) Steps() iter.Seq[string] {
	return a.Path.all()
}

// Calling devolve o Access do resultado de um método chamado no valor apontado por este.
func (a Access) Calling(method string) Access {
	return Access{Root: a.Root, Path: a.Path.Through(method + callSuffix)}
}

// beforeCall separa o Access de uma chamada de método em quem a recebe e o nome do método.
func (a Access) beforeCall() (Path, string, bool) {
	return a.Path.beforeCall()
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
	elementStep = "[]"  // O elemento de uma coleção
	leadingStep = "[<]" // O que a primeira variável de um range recebe
	callSuffix  = "()"  // O resultado de um método (ex: "Cart()")
)

// Path é a sequência de passos percorrida a partir da variável raiz de um Access:
// nomes de campo, elementos de coleção e resultados de método.
type Path []string

// beforeCall separa o caminho do seu último passo quando ele é o resultado de um método:
// [cart, Sort()] => [cart], "Sort".
func (p Path) beforeCall() (Path, string, bool) {
	if len(p) == 0 {
		return nil, "", false
	}
	method, isCall := strings.CutSuffix(p[len(p)-1], callSuffix)
	return p[:len(p)-1], method, isCall
}

// endsAtField informa se o último passo do caminho é um campo.
func (p Path) endsAtField() bool {
	if len(p) == 0 {
		return false
	}
	last := p[len(p)-1]
	return last != elementStep && last != leadingStep && !strings.HasSuffix(last, callSuffix)
}

// endsAtCall informa se o último passo do caminho é o resultado de um método.
func (p Path) endsAtCall() bool {
	_, _, isCall := p.beforeCall()
	return isCall
}

// all percorre os passos na ordem em que são dados.
func (p Path) all() iter.Seq[string] {
	return slices.Values(p)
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

// ranking ordena naturezas de manipulação da mais forte para a mais fraca.
type ranking []HandlingKind

// strength é a ordem de força das manipulações: alterar pesa mais do que percorrer,
// que pesa mais do que derivar um valor.
var strength = ranking{HandlingMutation, HandlingIteration, HandlingAggregation}

// among devolve, em ordem de força e sem repetição, as naturezas que passam no filtro.
func (r ranking) among(applied func(HandlingKind) bool) []HandlingKind {
	return slices.DeleteFunc(slices.Clone(r), func(kind HandlingKind) bool { return !applied(kind) })
}

// outranks informa se a primeira natureza é mais forte do que a segunda.
func (r ranking) outranks(first, second HandlingKind) bool {
	return slices.Index(r, first) < slices.Index(r, second)
}

// Intake é uma manipulação que um Behavior aplica ao próprio parâmetro, e não a um campo
// (ex: func sortItems(items []Item) { sort.Slice(items, ...) } muta o parâmetro 0).
type Intake struct {
	Position int // Posição do parâmetro, sem contar o receiver
	Kind     HandlingKind
}

// Intakes são as manipulações que um Behavior aplica aos seus parâmetros.
type Intakes []Intake

// At devolve as naturezas de manipulação aplicadas ao parâmetro da posição dada, sem repetição
// e da mais forte para a mais fraca.
func (i Intakes) At(position int) []HandlingKind {
	return strength.among(func(kind HandlingKind) bool {
		return slices.Contains(i, Intake{Position: position, Kind: kind})
	})
}

// StrongerThan informa se uma natureza de manipulação é mais forte do que outra;
// qualquer natureza é mais forte do que nenhuma.
func (k HandlingKind) StrongerThan(other HandlingKind) bool {
	return other == "" || strength.outranks(k, other)
}

// Forward é um parâmetro que um Behavior repassa como argumento a outra função
// (ex: func relay(items []Item) { order(items) } repassa o parâmetro 0 à posição 0 de order).
type Forward struct {
	Position int    // Posição do parâmetro repassado, sem contar o receiver
	Through  Access // A chamada que o recebe, como o Access do seu resultado
	To       int    // Posição do argumento na chamada
}

// Forwards são os parâmetros que um Behavior repassa a outras funções.
type Forwards []Forward

// From percorre os repasses do parâmetro da posição dada.
func (f Forwards) From(position int) iter.Seq[Forward] {
	return slices.Values(slices.DeleteFunc(slices.Clone(f), func(forward Forward) bool {
		return forward.Position != position
	}))
}

// Handover é um campo entregue como argumento a outra função ou método
// (ex: sortItems(c.items) => Subject Cart.items, Through sortItems(), Position 0).
type Handover struct {
	Subject  Access // O campo entregue
	Through  Access // A chamada que o recebe, como o Access do seu resultado
	Position int    // Posição do argumento na chamada
	At       Location
}

// Handovers são os campos que um Behavior entrega a outras funções.
type Handovers []Handover

// All percorre as entregas na ordem em que aparecem no código.
func (h Handovers) All() iter.Seq[Handover] {
	return slices.Values(h)
}

// Handlings são as manipulações de coleção encontradas em um Behavior.
type Handlings []Handling

// All percorre as manipulações na ordem em que aparecem no código.
func (h Handlings) All() iter.Seq[Handling] {
	return slices.Values(h)
}

// Traffic é o que um Behavior faz com coleções: as manipulações que aplica a campos, os campos que
// entrega a outras funções, o que faz com os próprios parâmetros e o que devolve como está.
type Traffic struct {
	Handlings Handlings
	Handovers Handovers
	Intakes   Intakes  // Manipulações aplicadas aos próprios parâmetros
	Forwards  Forwards // Parâmetros repassados como argumento a outras funções
	Yields    Access   // Campo ou variável de pacote devolvido como está; zero quando não há
}

// isIdle informa se o comportamento não manipula nem entrega campo algum.
func (t Traffic) isIdle() bool {
	return len(t.Handlings)+len(t.Handovers) == 0
}

// allHandlings percorre as manipulações na ordem em que aparecem no código.
func (t Traffic) allHandlings() iter.Seq[Handling] {
	return t.Handlings.All()
}

// allHandovers percorre as entregas na ordem em que aparecem no código.
func (t Traffic) allHandovers() iter.Seq[Handover] {
	return t.Handovers.All()
}

// handles devolve as manipulações que o comportamento aplica ao parâmetro da posição dada.
func (t Traffic) handles(position int) []HandlingKind {
	return t.Intakes.At(position)
}

// passesOn percorre os repasses que o comportamento faz do parâmetro da posição dada.
func (t Traffic) passesOn(position int) iter.Seq[Forward] {
	return t.Forwards.From(position)
}

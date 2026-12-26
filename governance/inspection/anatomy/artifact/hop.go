package artifact

import (
	"slices"
	"strings"
)

// Hop é um salto de uma Chain já resolvido no Project: uma chamada ou a leitura de um campo,
// junto do que se sabe do tipo a quem o salto é feito.
type Hop struct {
	Name    string
	Called  bool
	Home    string // Pacote do tipo a quem o salto é feito; vazio quando não se sabe
	object  bool   // O tipo é declarado no Project e tem comportamento
	outside bool   // O tipo é de um pacote que o Project não contém
}

// talksToStranger informa se o salto atravessa um objeto: toda chamada atravessa, e a leitura de
// um campo só atravessa quando o tipo lido é do Project e não é uma estrutura de dados.
func (h Hop) talksToStranger() bool {
	return h.Called || h.object
}

// strangerCount vale um quando o salto atravessa um objeto.
func (h Hop) strangerCount() int {
	if h.talksToStranger() {
		return 1
	}
	return 0
}

// leavesProject informa se o salto é feito a um tipo de fora do Project.
func (h Hop) leavesProject() bool {
	return h.outside
}

// Hops são os saltos de uma Chain, do primeiro ao último.
type Hops []Hop

// Strangers conta os saltos que atravessam um objeto do Project. A contagem termina no primeiro
// salto feito a um tipo de fora: dali em diante a cadeia segue o desenho de uma biblioteca que o
// projeto não governa.
func (h Hops) Strangers() int {
	reached := slices.IndexFunc(h, Hop.leavesProject)
	if reached < 0 {
		return h.strangers()
	}
	return h[:reached].strangers()
}

func (h Hops) strangers() int {
	strangers := 0
	for _, hop := range h {
		strangers += hop.strangerCount()
	}
	return strangers
}

// with devolve os saltos com mais um, quando há um salto a acrescentar.
func (h Hops) with(hop Hop, taken bool) Hops {
	if !taken {
		return h
	}
	return append(h, hop)
}

// last devolve os últimos saltos: os da própria cadeia, sem os que levam até quem a inicia
// (ex: depois de w := c.wallet, a cadeia w.pocket.coins começa em w).
func (h Hops) last(count int) Hops {
	if count >= len(h) {
		return h
	}
	return h[len(h)-count:]
}

// bearing é onde uma cadeia está depois de alguns saltos: a natureza do valor alcançado e o
// pacote do seu tipo, que pode ser conhecido mesmo quando o tipo é de fora do Project.
type bearing struct {
	nature Nature
	home   string
}

// element devolve a Reference do que o valor alcançado guarda.
func (b bearing) element() Reference {
	return b.nature.element()
}

// leading devolve a Reference do que o valor alcançado entrega à primeira variável de um range.
func (b bearing) leading() Reference {
	return b.nature.leading()
}

// hop descreve o salto dado a partir deste ponto; um passo de elemento não é um salto.
func (b bearing) hop(step string, object, outside bool) (Hop, bool) {
	if step == elementStep || step == leadingStep {
		return Hop{}, false
	}
	name, called := strings.CutSuffix(step, callSuffix)
	return Hop{Name: name, Called: called, Home: b.home, object: object, outside: outside}, true
}

// Hops resolve os saltos de uma Chain: a quem cada um é feito, seguindo o tipo de quem inicia a
// cadeia e o que cada campo e cada método devolve. Um salto que não se resolve segue sem tipo.
func (p *Project) Hops(within *Artifact, chain Chain) Hops {
	route := chain.route()
	at := p.bearingOf(within, route.Root)
	hops := make(Hops, 0, len(route.Path))
	for step := range route.Steps() {
		hops = hops.with(at.hop(step, p.isObject(at.nature), p.isOutside(at.home)))
		at = p.beyond(at, step)
	}
	return hops.last(len(chain.Steps))
}

// isObject informa se a natureza é um tipo do Project com comportamento, e não uma estrutura de dados.
func (p *Project) isObject(nature Nature) bool {
	if !nature.IsDeclared() {
		return false
	}
	return !nature.IsStruct() || p.behaved[nature.Identity()]
}

// isOutside informa se o pacote é conhecido e não faz parte do Project: uma biblioteca externa.
func (p *Project) isOutside(pkg string) bool {
	return pkg != "" && !p.packages.holds(pkg)
}

// bearingOf situa uma Reference escrita em um Artifact.
func (p *Project) bearingOf(within *Artifact, ref Reference) bearing {
	nature := p.NatureOf(within, ref)
	if nature.IsDeclared() {
		return bearing{nature: nature, home: nature.home()}
	}
	return bearing{nature: nature, home: p.homeOf(within, ref, 0)}
}

// homeOf devolve o pacote do tipo por trás de uma Reference que o Project não declara: o pacote
// que qualifica o tipo, a função ou a variável. Uma função ou variável do Project é seguida até
// o tipo que ela declara.
func (p *Project) homeOf(within *Artifact, ref Reference, depth int) string {
	if within == nil || !ref.IsTraceable() || ref.Holds() || depth >= resolutionDepth {
		return ""
	}
	if written, declared, found := p.declaredBehind(within, ref); found {
		return p.homeOf(written, declared, depth+1)
	}
	if ref.Qualifier == "" {
		return ""
	}
	pkg, _ := p.packageBehind(within, ref.Qualifier)
	return pkg
}

// declaredBehind devolve o tipo declarado por uma função ou variável do Project, com o Artifact
// onde foi escrito.
func (p *Project) declaredBehind(within *Artifact, ref Reference) (*Artifact, Reference, bool) {
	pkg, _ := p.packageBehind(within, ref.Qualifier)
	id := Identity{Package: pkg, Name: ref.Name}
	if returned, found := p.deeds[routine{Owner: Identity{Package: pkg}, Name: ref.Name}]; found && ref.Shape == ShapeResult {
		return returned.written, returned.result, true
	}
	if held, found := p.variables[id]; found && ref.Shape == ShapeVariable {
		return held.written, held.spec.Type, true
	}
	return nil, Reference{}, false
}

// beyond devolve onde a cadeia está depois de um passo; sem tipo, quando o passo não se resolve.
func (p *Project) beyond(at bearing, step string) bearing {
	if step == elementStep {
		return p.held(at.nature, at.element())
	}
	if step == leadingStep {
		return p.held(at.nature, at.leading())
	}
	if method, isCall := strings.CutSuffix(step, callSuffix); isCall {
		return p.returned(at.nature, method)
	}
	reached, found := p.possessionOf(at.nature, step)
	if !found {
		return bearing{}
	}
	return p.bearingOf(reached.written(), reached.Field.Type)
}

// held situa o que uma coleção ou um iterador guarda.
func (p *Project) held(holder Nature, element Reference) bearing {
	if !holder.holdsElements() {
		return bearing{}
	}
	return p.bearingOf(holder.written, element)
}

// returned situa o que um método devolve.
func (p *Project) returned(holder Nature, method string) bearing {
	called, found := p.methodOf(holder, method)
	if !found {
		return bearing{}
	}
	result := p.deeds[called]
	return p.bearingOf(result.written, result.result)
}

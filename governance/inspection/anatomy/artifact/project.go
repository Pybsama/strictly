package artifact

import (
	"iter"
	"maps"
	"path"
	"strings"
)

// resolutionDepth limita quantos saltos de alias, tipo definido ou campo embutido são seguidos,
// protegendo a resolução contra declarações cíclicas.
const resolutionDepth = 8

// Identity identifica um tipo declarado no Project pelo pacote e pelo nome.
type Identity struct {
	Package string
	Name    string
}

// IsZero informa se a Identity não identifica tipo algum.
func (i Identity) IsZero() bool {
	return i == Identity{}
}

// String escreve a Identity como <pacote>.<Nome>.
func (i Identity) String() string {
	return i.Package + "." + i.Name
}

// Declaration é um tipo declarado no Project, junto do Artifact que o declara.
type Declaration struct {
	Identity   Identity
	Definition Definition
	source     *Artifact
}

// IsDeclared informa se há um tipo declarado, e não o valor zero.
func (d Declaration) IsDeclared() bool {
	return !d.Identity.IsZero()
}

// field devolve a posse direta do tipo declarado com o nome dado.
func (d Declaration) field(name string) (FieldSpec, bool) {
	return d.Definition.field(name)
}

// fieldNames devolve um índice rápido das posses diretas do tipo declarado.
func (d Declaration) fieldNames() map[string]bool {
	return d.Definition.fieldNames()
}

// embedsAny informa se algum campo embutido do tipo satisfaz a condição.
func (d Declaration) embedsAny(matches func(FieldSpec) bool) bool {
	return d.Definition.embedsAny(matches)
}

// parameters devolve os parâmetros de tipo do tipo declarado.
func (d Declaration) parameters() Parameters {
	return d.Definition.Parameters
}

// fields devolve as posses diretas do tipo declarado.
func (d Declaration) fields() Fields {
	return d.Definition.Fields
}

// name devolve o nome do tipo declarado.
func (d Declaration) name() string {
	return d.Identity.Name
}

// importPath devolve a identidade (o caminho de importação) do pacote que declara o tipo.
func (d Declaration) importPath() string {
	return d.Identity.Package
}

// underlying devolve a forma do tipo subjacente.
func (d Declaration) underlying() Reference {
	return d.Definition.Underlying
}

// isAlias informa se a declaração é um alias transparente.
func (d Declaration) isAlias() bool {
	return d.Definition.IsAlias
}

// adopting devolve a declaração com os campos de outra (ex: type Special Cart).
func (d Declaration) adopting(inner Declaration) Declaration {
	d.Definition = d.Definition.adopting(inner.Definition)
	d.source = inner.source
	return d
}

// Nature é o que uma Reference realmente é depois de resolvida no Project.
type Nature struct {
	Shape       Shape
	Declaration Declaration // Tipo declarado por trás da natureza; zero para coleção direta ou tipo de fora do Project
	holds       Reference   // A coleção, o iterador ou o tipo função como foi escrito, com o tipo do que guarda ou devolve
	written     *Artifact   // Artifact onde esse tipo foi escrito
	instance    instance    // Tipos passados, quando a natureza é a instância de um tipo genérico
}

// instantiated devolve a natureza como instância de um tipo genérico, com os tipos escritos
// na Reference que levou até ela.
func (n Nature) instantiated(ref Reference, within *Artifact) Nature {
	n.instance = instance{arguments: ref.Arguments, written: within}
	return n
}

// typeOfField devolve o Artifact onde o tipo de um campo desta natureza se resolve e esse tipo,
// com os parâmetros de tipo trocados pelos tipos passados.
func (n Nature) typeOfField(owner Declaration, field FieldSpec) (*Artifact, Reference) {
	held, written := n.instance.resolve(owner.parameters(), field.Type, owner.source)
	return written, held
}

// typeOfPossession devolve onde se resolve e qual é o tipo de uma posse alcançada nesta natureza.
func (n Nature) typeOfPossession(reached Possession) (*Artifact, Reference) {
	return n.typeOfField(reached.Owner, reached.Field)
}

// typeOfResult devolve o Artifact onde o tipo devolvido por um método desta natureza se resolve
// e esse tipo, com os parâmetros de tipo trocados pelos tipos passados.
func (n Nature) typeOfResult(returned deed) (*Artifact, Reference) {
	result, written := returned.resultIn(n.instance)
	return written, result
}

// holdsElements informa se a natureza guarda elementos: uma coleção ou um iterador.
func (n Nature) holdsElements() bool {
	return n.holds.Holds()
}

// element devolve a Reference do que a coleção ou o iterador de pares guarda.
func (n Nature) element() Reference {
	return n.holds.Element()
}

// leading devolve a Reference do que um iterador entrega à primeira variável de um range.
func (n Nature) leading() Reference {
	return n.holds.Leading()
}

// returned devolve onde se resolve e qual é o tipo do que uma função desta natureza devolve
// quando é chamada; opaco quando a natureza não é a de um tipo função escrito no código.
func (n Nature) returned() (*Artifact, Reference) {
	return n.written, n.holds.Returned()
}

// Identity devolve a identidade do tipo declarado por trás da natureza; zero quando não há.
func (n Nature) Identity() Identity {
	return n.Declaration.Identity
}

// home devolve o pacote que declara o tipo por trás da natureza.
func (n Nature) home() string {
	return n.Declaration.importPath()
}

// sameAs informa se as duas naturezas são o mesmo tipo declarado no Project.
func (n Nature) sameAs(other Nature) bool {
	return n.IsDeclared() && other.IsDeclared() && n.Identity() == other.Identity()
}

// IsDeclared informa se há um tipo declarado no Project por trás da natureza.
func (n Nature) IsDeclared() bool {
	return n.Declaration.IsDeclared()
}

// IsStruct informa se a natureza é uma estrutura declarada no Project.
func (n Nature) IsStruct() bool {
	return n.Shape == ShapeStruct
}

// IsCollection informa se a natureza é uma coleção, direta ou de tipo próprio.
func (n Nature) IsCollection() bool {
	return n.Shape == ShapeCollection
}

// IsDirectCollection informa se a coleção não tem tipo próprio (literal, ponteiro ou alias).
func (n Nature) IsDirectCollection() bool {
	return n.IsCollection() && !n.Declaration.IsDeclared()
}

// Possession é um campo localizado no Project: quem o possui e o que ele é.
type Possession struct {
	Owner  Declaration
	Field  FieldSpec
	Nature Nature
}

// HoldsCollection informa se o campo é uma coleção, direta ou de tipo próprio.
func (p Possession) HoldsCollection() bool {
	return p.Nature.IsCollection()
}

// HoldsDirectCollection informa se o campo é uma coleção sem tipo próprio.
func (p Possession) HoldsDirectCollection() bool {
	return p.Nature.IsDirectCollection()
}

// CollectionType devolve o tipo definido da coleção; zero quando ela é direta.
func (p Possession) CollectionType() Identity {
	return p.Nature.Identity()
}

// OwnerType devolve o tipo que possui o campo.
func (p Possession) OwnerType() Identity {
	return p.Owner.Identity
}

// Companions conta os outros campos que dividem o tipo com este.
func (p Possession) Companions() int {
	return len(p.Owner.fields()) - 1
}

// IsOwned informa se a posse é o campo de um tipo, e não uma variável de pacote.
func (p Possession) IsOwned() bool {
	return p.Owner.IsDeclared()
}

// Label nomeia o campo junto do seu dono (ex: Cart.items); uma variável de pacote não tem dono.
func (p Possession) Label() string {
	if !p.Owner.IsDeclared() {
		return p.Field.Name
	}
	return p.Owner.name() + "." + p.Field.Name
}

// localName devolve o nome pelo qual o pacote importado é citado no arquivo.
func (i Import) localName(declared string) string {
	if i.Alias != "" {
		return i.Alias
	}
	if declared != "" {
		return declared
	}
	return path.Base(i.Path)
}

type declarations map[Identity]Declaration

func (d declarations) record(source *Artifact, spec TypeSpec) {
	id := Identity{Package: source.Package, Name: spec.Name}
	if _, taken := d[id]; taken {
		return
	}
	d[id] = Declaration{Identity: id, Definition: spec.Definition, source: source}
}

type packageNames map[string]string

func (n packageNames) holds(importPath string) bool {
	_, known := n[importPath]
	return known
}

func (n packageNames) record(source *Artifact) {
	if _, known := n[source.Package]; known || source.PackageName == "" {
		return
	}
	n[source.Package] = source.PackageName
}

// fluency guarda, por pacote, os nomes dos métodos de Fluent Interface.
type fluency map[string]map[string]bool

func (f fluency) record(source *Artifact) {
	if f[source.Package] == nil {
		f[source.Package] = make(map[string]bool)
	}
	maps.Copy(f[source.Package], source.FluentMethods())
}

// within devolve uma cópia dos métodos fluentes de um pacote.
func (f fluency) within(importPath string) map[string]bool {
	known := make(map[string]bool, len(f[importPath]))
	maps.Copy(known, f[importPath])
	return known
}

// routine identifica uma função ou método pelo dono e pelo nome; funções têm dono sem nome.
type routine struct {
	Owner Identity
	Name  string
}

// performedBy identifica a função ou o método que um Behavior de um Artifact declara.
func performedBy(source *Artifact, behavior Behavior) routine {
	return routine{Owner: Identity{Package: source.Package, Name: behavior.OwnerType()}, Name: behavior.Name}
}

// deed é o que o Project sabe de uma função ou método: a assinatura, o que faz com coleções e o
// Artifact onde foi escrito.
type deed struct {
	written   *Artifact
	signature Signature
	traffic   Traffic
}

// handles devolve as manipulações que a função aplica ao parâmetro da posição dada, sem as feitas
// depois de uma conversão que não é aceita.
func (d deed) handles(position int, accepted func(Reference) bool) []HandlingKind {
	return d.traffic.handles(position, accepted)
}

// passesOn percorre os repasses que a função faz do parâmetro da posição dada.
func (d deed) passesOn(position int) iter.Seq[Forward] {
	return d.traffic.passesOn(position)
}

// returnsTraceable informa se o que a função devolve leva a algum tipo declarado.
func (d deed) returnsTraceable() bool {
	return d.signature.returnsTraceable()
}

// returning devolve o tipo que a função devolve, como foi escrito, e o Artifact onde ele se resolve.
func (d deed) returning() (*Artifact, Reference) {
	return d.written, d.signature.Result
}

// resultFor devolve o tipo que a função devolve a uma chamada escrita no Artifact dado, com os
// parâmetros de tipo trocados pelos tipos passados ou deduzidos, e o Artifact onde ele se resolve.
func (d deed) resultFor(passed Arguments, caller *Artifact) (*Artifact, Reference) {
	result, written := d.signature.resultFor(passed, caller, d.written)
	return written, result
}

// resultIn devolve o tipo que a função devolve a uma instância de um tipo genérico, com os
// parâmetros de tipo trocados pelos tipos passados, e o Artifact onde ele se resolve.
func (d deed) resultIn(passed instance) (Reference, *Artifact) {
	return d.signature.resultIn(passed, d.written)
}

// yielded devolve o campo ou a variável que a função devolve como está e o Artifact onde ela foi escrita.
func (d deed) yielded() (*Artifact, Access) {
	return d.written, d.traffic.Yields
}

type deeds map[routine]deed

func (d deeds) record(source *Artifact) {
	for behavior := range source.AllBehaviors() {
		d[performedBy(source, behavior)] = deed{written: source, signature: behavior.Signature, traffic: behavior.Traffic}
	}
	for spec := range source.AllTypes() {
		d.recordInterface(source, spec)
	}
}

// recordInterface registra os métodos que uma interface declara: deles só se sabe o que devolvem,
// escrito com os parâmetros de tipo da própria interface.
func (d deeds) recordInterface(source *Artifact, spec TypeSpec) {
	owner := Identity{Package: source.Package, Name: spec.Name}
	receiver := spec.asReceiver()
	for method := range spec.AllMethods() {
		d[routine{Owner: owner, Name: method.Name}] = deed{written: source, signature: Signature{Receiver: receiver, Result: method.Result}}
	}
}

// variable é uma variável de pacote, junto do Artifact que a declara.
type variable struct {
	spec    VariableSpec
	written *Artifact
}

type variables map[Identity]variable

func (v variables) record(source *Artifact) {
	for spec := range source.AllVariables() {
		v[Identity{Package: source.Package, Name: spec.Name}] = variable{spec: spec, written: source}
	}
}

// behaved guarda os tipos do Project que declaram algum método. Uma função de pacote entra com
// dono sem nome, que não identifica tipo algum.
type behaved map[Identity]bool

func (b behaved) record(source *Artifact) {
	for behavior := range source.AllBehaviors() {
		b[performedBy(source, behavior).Owner] = true
	}
}

// repertoire é o que o Project sabe do código que executa: o que cada função ou método faz, quais
// tipos declaram métodos e, por pacote, quais métodos são de Fluent Interface.
type repertoire struct {
	deeds   deeds
	behaved behaved
	fluent  fluency
}

func (r repertoire) record(source *Artifact) {
	r.deeds.record(source)
	r.behaved.record(source)
	r.fluent.record(source)
}

// deedOf devolve o que o Project sabe da função ou do método identificado.
func (r repertoire) deedOf(called routine) (deed, bool) {
	known, found := r.deeds[called]
	return known, found
}

// declaresMethods informa se o tipo identificado declara algum método.
func (r repertoire) declaresMethods(id Identity) bool {
	return r.behaved[id]
}

// fluentFor devolve os métodos de Fluent Interface que o Artifact pode encadear: os do seu próprio
// pacote, em qualquer arquivo, e os dos pacotes do Project que ele importa.
func (r repertoire) fluentFor(within *Artifact) map[string]bool {
	fluent := r.fluent.within(within.Package)
	for imported := range within.AllImports() {
		maps.Copy(fluent, r.fluent[imported.Path])
	}
	return fluent
}

// Project é o corpo de código que uma auditoria pode consultar para entender o seu alvo.
// Ele termina onde começam as bibliotecas externas: tipos de fora não são resolvidos.
type Project struct {
	declarations declarations
	packages     packageNames
	repertoire   repertoire
	variables    variables
	census       census
}

// Assemble reúne as declarações de tipo de todos os Artifacts em um Project.
func Assemble(artifacts []*Artifact) *Project {
	project := &Project{
		declarations: declarations{},
		packages:     packageNames{},
		repertoire:   repertoire{deeds: deeds{}, behaved: behaved{}, fluent: fluency{}},
		variables:    variables{},
		census:       census{},
	}
	for _, source := range artifacts {
		project.admit(source)
	}
	return project
}

func (p *Project) admit(source *Artifact) {
	if source == nil {
		return
	}
	p.packages.record(source)
	p.repertoire.record(source)
	p.variables.record(source)
	p.census.record(source)
	for spec := range source.AllTypes() {
		p.declarations.record(source, spec)
	}
}

// Declares informa se o Project declara o tipo identificado.
func (p *Project) Declares(id Identity) bool {
	_, found := p.declarations[id]
	return found
}

// FieldsOwnedBy devolve as posses diretas de um tipo do pacote do Artifact,
// mesmo quando o tipo é declarado em outro arquivo desse pacote.
func (p *Project) FieldsOwnedBy(within *Artifact, typeName string) map[string]bool {
	owner, _ := p.declared(within, Named("", typeName))
	return owner.fieldNames()
}

// FluentMethods devolve os métodos de Fluent Interface que o Artifact pode encadear:
// os do seu próprio pacote, em qualquer arquivo, e os dos pacotes do Project que ele importa.
func (p *Project) FluentMethods(within *Artifact) map[string]bool {
	return p.repertoire.fluentFor(within)
}

// NatureOf resolve uma Reference escrita em um Artifact, atravessando alias e tipos definidos.
func (p *Project) NatureOf(within *Artifact, ref Reference) Nature {
	return p.natureOf(within, ref, 0)
}

// Possessions devolve os campos de um tipo declarado no Artifact, já com a natureza resolvida.
func (p *Project) Possessions(within *Artifact, spec TypeSpec) []Possession {
	owner := Declaration{
		Identity:   Identity{Package: within.Package, Name: spec.Name},
		Definition: spec.Definition,
		source:     within,
	}
	possessions := make([]Possession, 0, spec.FieldCount())
	for field := range spec.AllFields() {
		possessions = append(possessions, Possession{
			Owner:  owner,
			Field:  field,
			Nature: p.NatureOf(within, field.Type),
		})
	}
	return possessions
}

// Locate segue um Access passo a passo até a posse final (ex: order.cart.items), atravessando
// elementos de coleção e resultados de método. A posse final é um campo, uma variável de pacote
// ou o que uma chamada entrega como está (ex: c.Items() quando Items devolve c.items).
func (p *Project) Locate(within *Artifact, subject Access) (Possession, bool) {
	return p.locate(within, subject, 0)
}

func (p *Project) locate(within *Artifact, subject Access, depth int) (Possession, bool) {
	if !subject.IsSubject() || depth >= resolutionDepth {
		return Possession{}, false
	}
	if subject.IsConverted() {
		return p.convertedFrom(within, subject, depth)
	}
	if len(subject.Path) == 0 {
		return p.standalone(within, subject.Root, depth)
	}
	return p.follow(p.NatureOf(within, subject.Root), subject.Path, depth)
}

// convertedFrom localiza o valor convertido de uma conversão para um tipo do Project. Como a
// sintaxe é a mesma, T(x) é a chamada de uma função quando o pacote declara uma função T: aí se
// localiza o que ela devolve. Uma conversão para um tipo de fora do Project não se localiza.
func (p *Project) convertedFrom(within *Artifact, subject Access, depth int) (Possession, bool) {
	if p.callsFunction(within, subject.Via) {
		return p.locate(within, subject.asCall(), depth+1)
	}
	if !p.converts(within, subject.Via) {
		return Possession{}, false
	}
	return p.locate(within, subject.unconverted(), depth+1)
}

// callsFunction informa se o nome escrito em um Artifact é o de uma função de pacote do Project.
func (p *Project) callsFunction(within *Artifact, named Reference) bool {
	pkg, known := p.packageBehind(within, named.Qualifier)
	_, found := p.repertoire.deedOf(routine{Owner: Identity{Package: pkg}, Name: named.Name})
	return known && found
}

// converts informa se T(x), escrito em um Artifact, é uma conversão para um tipo declarado no Project.
func (p *Project) converts(within *Artifact, target Reference) bool {
	_, declared := p.declared(within, target)
	return declared && !p.callsFunction(within, target)
}

// accepting devolve o filtro das manipulações e repasses feitos depois de uma conversão, na
// função escrita no Artifact dado: os feitos sem conversão, e os feitos depois de uma conversão
// para um tipo do Project.
func (p *Project) accepting(within *Artifact) func(Reference) bool {
	return func(via Reference) bool {
		return !via.IsNamed() || p.converts(within, via)
	}
}

// standalone localiza a posse de um Access sem caminho: a própria variável de pacote,
// ou o que uma função de pacote entrega.
func (p *Project) standalone(within *Artifact, root Reference, depth int) (Possession, bool) {
	if root.Shape == ShapeVariable {
		return p.variableBehind(within, root)
	}
	called, found := p.functionBehind(within, Access{Root: root})
	if !found {
		return Possession{}, false
	}
	return p.yieldOf(called, depth)
}

// variableBehind devolve uma variável de pacote como posse sem dono.
func (p *Project) variableBehind(within *Artifact, root Reference) (Possession, bool) {
	held, found := p.variableNamed(within, root)
	if !found {
		return Possession{}, false
	}
	spec := held.spec
	field := FieldSpec{Name: spec.Name, Type: spec.Type, At: spec.At}
	return Possession{Field: field, Nature: p.NatureOf(held.written, spec.Type)}, true
}

func (p *Project) variableNamed(within *Artifact, root Reference) (variable, bool) {
	if within == nil {
		return variable{}, false
	}
	pkg, _ := p.packageBehind(within, root.Qualifier)
	held, found := p.variables[Identity{Package: pkg, Name: root.Name}]
	return held, found
}

// yieldOf localiza o campo ou a variável que uma função ou método devolve como está.
func (p *Project) yieldOf(called routine, depth int) (Possession, bool) {
	known, _ := p.repertoire.deedOf(called)
	written, yielded := known.yielded()
	return p.locate(written, yielded, depth+1)
}

// Relay é uma manipulação aplicada a um campo depois de entregue a outra função: o que foi
// feito com o parâmetro que o recebeu, e quem fez.
type Relay struct {
	Kind      HandlingKind
	Performer Identity // Tipo dono do método que manipula; sem nome quando é uma função de pacote
	Routine   string   // Nome da função ou do método que recebeu o campo na chamada
}

// StrongerThan informa se esta manipulação é mais forte do que a outra;
// qualquer manipulação é mais forte do que nenhuma.
func (r Relay) StrongerThan(other Relay) bool {
	return r.Kind.StrongerThan(other.Kind)
}

// Relays resolve um Handover: encontra no Project a função ou o método chamado e devolve tudo o
// que é feito com o parâmetro que recebe o campo, por ele e por quem ele o repassa adiante.
// Não há Relay quando a chamada não é resolvida ou quando ninguém manipula esse parâmetro.
func (p *Project) Relays(within *Artifact, handover Handover) []Relay {
	called, found := p.routineBehind(within, handover.Through)
	if !found {
		return nil
	}
	relays := p.relaysOf(called, handover.Position, 0)
	for i := range relays {
		relays[i].Routine = called.Name
	}
	return relays
}

// relaysOf reúne o que uma função faz com um parâmetro e o que fazem as funções às quais ela o repassa.
func (p *Project) relaysOf(called routine, position, depth int) []Relay {
	known, _ := p.repertoire.deedOf(called)
	kinds := known.handles(position, p.accepting(known.written))
	relays := make([]Relay, 0, len(kinds))
	for _, kind := range kinds {
		relays = append(relays, Relay{Kind: kind, Performer: called.Owner})
	}
	if depth >= resolutionDepth {
		return relays
	}
	for forward := range known.passesOn(position) {
		relays = append(relays, p.forwarded(known.written, forward, depth)...)
	}
	return relays
}

// forwarded segue um parâmetro repassado até a função que o recebe. Um parâmetro convertido
// antes de repassado só é seguido quando a conversão é para um tipo do Project.
func (p *Project) forwarded(written *Artifact, forward Forward, depth int) []Relay {
	next, found := p.routineBehind(written, forward.Through)
	if !found || !p.accepting(written)(forward.Via) {
		return nil
	}
	return p.relaysOf(next, forward.To, depth+1)
}

// routineBehind identifica a função ou o método que uma chamada invoca.
func (p *Project) routineBehind(within *Artifact, call Access) (routine, bool) {
	receiver, method, isMethod := call.beforeCall()
	if !isMethod {
		return p.functionBehind(within, call)
	}
	holder, found := p.walk(p.NatureOf(within, call.Root), receiver)
	if !found {
		return routine{}, false
	}
	return p.methodOf(holder, method)
}

// functionBehind identifica a função de pacote invocada por uma chamada sem receiver.
func (p *Project) functionBehind(within *Artifact, call Access) (routine, bool) {
	function, isFunction := call.function()
	if within == nil || !isFunction {
		return routine{}, false
	}
	pkg, known := p.packageBehind(within, function.Qualifier)
	return routine{Owner: Identity{Package: pkg}, Name: function.Name}, known
}

// methodOf identifica o método que um valor da natureza dada atende pelo nome: o do próprio
// tipo ou, se ele não o declara, o promovido por um tipo embutido.
func (p *Project) methodOf(holder Nature, name string) (routine, bool) {
	if !holder.IsDeclared() {
		return routine{}, false
	}
	return p.methodAmong(holder.Declaration, name, 0)
}

func (p *Project) methodAmong(owner Declaration, name string, depth int) (routine, bool) {
	own := routine{Owner: owner.Identity, Name: name}
	if _, declared := p.repertoire.deedOf(own); declared {
		return own, true
	}
	if depth >= resolutionDepth {
		return routine{}, false
	}
	return p.promotedMethod(owner, owner.fields(), name, depth)
}

// promotedMethod tenta cada campo embutido em ordem até um deles promover o método procurado.
func (p *Project) promotedMethod(owner Declaration, candidates Fields, name string, depth int) (routine, bool) {
	if len(candidates) == 0 {
		return routine{}, false
	}
	if promoted, found := p.methodEmbeddedIn(owner, candidates[0], name, depth); found {
		return promoted, true
	}
	return p.promotedMethod(owner, candidates[1:], name, depth)
}

func (p *Project) methodEmbeddedIn(owner Declaration, embedded FieldSpec, name string, depth int) (routine, bool) {
	inner := p.NatureOf(owner.source, embedded.Type)
	if !embedded.Kind.IsEmbedded() || !inner.IsDeclared() {
		return routine{}, false
	}
	return p.methodAmong(inner.Declaration, name, depth+1)
}

// walk atravessa todos os passos de um caminho e devolve a natureza alcançada no fim.
func (p *Project) walk(holder Nature, steps Path) (Nature, bool) {
	if len(steps) == 0 {
		return holder, true
	}
	next, found := p.past(holder, steps[0])
	if !found {
		return Nature{}, false
	}
	return p.walk(next, steps[1:])
}

// follow desce um passo por vez; o último passo do caminho é a posse procurada.
func (p *Project) follow(holder Nature, steps Path, depth int) (Possession, bool) {
	if len(steps) == 1 {
		return p.arrival(holder, steps[0], depth)
	}
	next, found := p.past(holder, steps[0])
	if !found {
		return Possession{}, false
	}
	return p.follow(next, steps[1:], depth)
}

// arrival localiza a posse no último passo do caminho: o campo com esse nome,
// ou o que o método chamado ali entrega como está.
func (p *Project) arrival(holder Nature, step string, depth int) (Possession, bool) {
	method, isCall := strings.CutSuffix(step, callSuffix)
	if !isCall {
		return p.possessionOf(holder, step)
	}
	called, found := p.methodOf(holder, method)
	if !found {
		return Possession{}, false
	}
	return p.yieldOf(called, depth)
}

// past devolve a natureza alcançada depois de um passo intermediário do caminho.
func (p *Project) past(holder Nature, step string) (Nature, bool) {
	if step == elementStep {
		return p.heldBy(holder, holder.element())
	}
	if step == leadingStep {
		return p.heldBy(holder, holder.leading())
	}
	if method, isCall := strings.CutSuffix(step, callSuffix); isCall {
		return p.resultOf(holder, method)
	}
	reached, found := p.possessionOf(holder, step)
	return reached.Nature, found
}

// heldBy devolve a natureza do que uma coleção ou um iterador guarda.
func (p *Project) heldBy(holder Nature, held Reference) (Nature, bool) {
	if !holder.holdsElements() {
		return Nature{}, false
	}
	return p.NatureOf(holder.written, held), true
}

// resultOf devolve a natureza do que um método devolve: o do próprio tipo, o promovido por um
// tipo embutido ou o declarado por uma interface. Sem método com esse nome, é a chamada de um
// valor de tipo função: o próprio valor (sem nome) ou um campo dele (s.load()).
func (p *Project) resultOf(holder Nature, method string) (Nature, bool) {
	called, found := p.methodOf(holder, method)
	if !found {
		return p.invoked(holder, method)
	}
	returned, _ := p.repertoire.deedOf(called)
	if !returned.returnsTraceable() {
		return Nature{}, false
	}
	return p.NatureOf(holder.typeOfResult(returned)), true
}

// invoked devolve a natureza do que devolve a chamada de um valor de tipo função: o próprio
// valor, quando não há nome, ou o campo com esse nome. O tipo função escrito no código diz o que
// a chamada devolve, seja qual for a função guardada ali.
func (p *Project) invoked(holder Nature, field string) (Nature, bool) {
	function, found := p.functionIn(holder, field)
	written, result := function.returned()
	return p.NatureOf(written, result), found && result.IsTraceable()
}

// functionIn devolve a natureza do valor chamado: o próprio valor, quando não há nome, ou o
// campo com esse nome.
func (p *Project) functionIn(holder Nature, field string) (Nature, bool) {
	if field == "" {
		return holder, true
	}
	reached, found := p.possessionOf(holder, field)
	return reached.Nature, found
}

func (p *Project) possessionOf(holder Nature, fieldName string) (Possession, bool) {
	if !holder.IsStruct() {
		return Possession{}, false
	}
	owner, field, found := p.fieldOf(holder.Declaration, fieldName, 0)
	if !found {
		return Possession{}, false
	}
	return Possession{Owner: owner, Field: field, Nature: p.NatureOf(holder.typeOfField(owner, field))}, true
}

// fieldOf procura o campo no próprio tipo e, se não achar, nos tipos embutidos (campos promovidos).
func (p *Project) fieldOf(owner Declaration, name string, depth int) (Declaration, FieldSpec, bool) {
	if own, found := owner.field(name); found {
		return owner, own, true
	}
	if depth >= resolutionDepth {
		return Declaration{}, FieldSpec{}, false
	}
	return p.promotedAmong(owner, owner.fields(), name, depth)
}

// promotedAmong tenta cada campo candidato em ordem até um deles promover o campo procurado.
func (p *Project) promotedAmong(owner Declaration, candidates Fields, name string, depth int) (Declaration, FieldSpec, bool) {
	if len(candidates) == 0 {
		return Declaration{}, FieldSpec{}, false
	}
	if promotedOwner, promoted, found := p.promotedField(owner, candidates[0], name, depth); found {
		return promotedOwner, promoted, true
	}
	return p.promotedAmong(owner, candidates[1:], name, depth)
}

func (p *Project) promotedField(owner Declaration, embedded FieldSpec, name string, depth int) (Declaration, FieldSpec, bool) {
	if !embedded.Kind.IsEmbedded() {
		return Declaration{}, FieldSpec{}, false
	}
	inner := p.NatureOf(owner.source, embedded.Type)
	if !inner.IsStruct() {
		return Declaration{}, FieldSpec{}, false
	}
	return p.fieldOf(inner.Declaration, name, depth+1)
}

func (p *Project) natureOf(within *Artifact, ref Reference, depth int) Nature {
	if ref.Holds() || ref.Shape == ShapeFunction {
		return Nature{Shape: ref.Shape, holds: ref, written: within}
	}
	if ref.Shape == ShapeResult {
		return p.natureOfResult(within, ref, depth)
	}
	if ref.Shape == ShapeVariable {
		return p.natureOfVariable(within, ref, depth)
	}
	declaration, found := p.declared(within, ref)
	if !found || depth >= resolutionDepth {
		return Nature{Shape: ShapeOpaque}
	}
	nature := p.natureOfDeclaration(declaration, depth)
	return nature.instantiated(ref, within)
}

// natureOfResult resolve o que uma função de pacote devolve, com os parâmetros de tipo de uma
// função genérica trocados pelos tipos passados ou deduzidos. Quando não há função com esse nome,
// a chamada é lida como conversão para o tipo de mesmo nome (ex: Cart(x)).
func (p *Project) natureOfResult(within *Artifact, ref Reference, depth int) Nature {
	if within == nil || depth >= resolutionDepth {
		return Nature{Shape: ShapeOpaque}
	}
	pkg, _ := p.packageBehind(within, ref.Qualifier)
	returned, found := p.repertoire.deedOf(routine{Owner: Identity{Package: pkg}, Name: ref.Name})
	if !found {
		return p.natureOf(within, Named(ref.Qualifier, ref.Name), depth+1)
	}
	written, result := returned.resultFor(ref.Arguments, within)
	return p.natureOf(written, result, depth+1)
}

// natureOfVariable resolve o tipo de uma variável de pacote.
func (p *Project) natureOfVariable(within *Artifact, ref Reference, depth int) Nature {
	held, found := p.variableNamed(within, ref)
	if !found || depth >= resolutionDepth {
		return Nature{Shape: ShapeOpaque}
	}
	return p.natureOf(held.written, held.spec.Type, depth+1)
}

func (p *Project) natureOfDeclaration(declaration Declaration, depth int) Nature {
	underlying := declaration.underlying()
	if underlying.Shape == ShapeStruct {
		return Nature{Shape: ShapeStruct, Declaration: declaration}
	}
	inner := p.natureOf(declaration.source, underlying, depth+1)
	if declaration.isAlias() {
		return inner
	}
	if inner.IsStruct() {
		return Nature{Shape: ShapeStruct, Declaration: declaration.adopting(inner.Declaration)}
	}
	// Tipo definido sobre uma coleção é o tipo dedicado dela; sobre qualquer outra coisa
	// (interface, função, primitivo) é opaco, mas continua sendo o dono dos seus métodos.
	inner.Declaration = declaration
	return inner
}

func (p *Project) declared(within *Artifact, ref Reference) (Declaration, bool) {
	if within == nil || !ref.IsNamed() {
		return Declaration{}, false
	}
	pkg, known := p.packageBehind(within, ref.Qualifier)
	if !known {
		return Declaration{}, false
	}
	declaration, found := p.declarations[Identity{Package: pkg, Name: ref.Name}]
	return declaration, found
}

func (p *Project) packageBehind(within *Artifact, qualifier string) (string, bool) {
	if qualifier == "" {
		return within.Package, true
	}
	return within.importedAs(qualifier, p.packages)
}

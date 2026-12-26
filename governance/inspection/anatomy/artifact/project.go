package artifact

import "path"

// resolutionDepth limita quantos saltos de alias, tipo definido ou campo embutido são seguidos,
// protegendo a resolução contra declarações cíclicas.
const resolutionDepth = 8

// Identity identifica um tipo declarado no Project pelo pacote e pelo nome.
type Identity struct {
	Package string
	Name    string
}

func (i Identity) IsZero() bool {
	return i == Identity{}
}

func (i Identity) String() string {
	return i.Package + "." + i.Name
}

// Declaration é um tipo declarado no Project, junto do Artifact que o declara.
type Declaration struct {
	Identity Identity
	Spec     TypeSpec
	source   *Artifact
}

// IsDeclared informa se há um tipo declarado, e não o valor zero.
func (d Declaration) IsDeclared() bool {
	return !d.Identity.IsZero()
}

// field devolve a posse direta do tipo declarado com o nome dado.
func (d Declaration) field(name string) (FieldSpec, bool) {
	return d.Spec.Field(name)
}

// fieldNames devolve um índice rápido das posses diretas do tipo declarado.
func (d Declaration) fieldNames() map[string]bool {
	return d.Spec.FieldNames()
}

// adopting devolve a declaração com os campos de outra (ex: type Special Cart).
func (d Declaration) adopting(inner Declaration) Declaration {
	d.Spec.Fields = inner.Spec.Fields
	d.source = inner.source
	return d
}

// Nature é o que uma Reference realmente é depois de resolvida no Project.
type Nature struct {
	Shape       Shape
	Declaration Declaration // Tipo declarado por trás da natureza; zero para coleção direta ou tipo opaco
}

func (n Nature) IsStruct() bool {
	return n.Shape == ShapeStruct
}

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
	return p.Nature.Declaration.Identity
}

// OwnerType devolve o tipo que possui o campo.
func (p Possession) OwnerType() Identity {
	return p.Owner.Identity
}

// Companions conta os outros campos que dividem o tipo com este.
func (p Possession) Companions() int {
	return len(p.Owner.Spec.Fields) - 1
}

// Label nomeia o campo junto do seu dono (ex: Cart.items).
func (p Possession) Label() string {
	return p.Owner.Identity.Name + "." + p.Field.Name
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
	d[id] = Declaration{Identity: id, Spec: spec, source: source}
}

type packageNames map[string]string

func (n packageNames) record(source *Artifact) {
	if _, known := n[source.Package]; known || source.PackageName == "" {
		return
	}
	n[source.Package] = source.PackageName
}

// Project é o corpo de código que uma auditoria pode consultar para entender o seu alvo.
// Ele termina onde começam as bibliotecas externas: tipos de fora não são resolvidos.
type Project struct {
	declarations declarations
	packages     packageNames
}

// Assemble reúne as declarações de tipo de todos os Artifacts em um Project.
func Assemble(artifacts []*Artifact) *Project {
	project := &Project{declarations: declarations{}, packages: packageNames{}}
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

// NatureOf resolve uma Reference escrita em um Artifact, atravessando alias e tipos definidos.
func (p *Project) NatureOf(within *Artifact, ref Reference) Nature {
	return p.natureOf(within, ref, 0)
}

// Possessions devolve os campos de um tipo declarado no Artifact, já com a natureza resolvida.
func (p *Project) Possessions(within *Artifact, spec TypeSpec) []Possession {
	owner := Declaration{
		Identity: Identity{Package: within.Package, Name: spec.Name},
		Spec:     spec,
		source:   within,
	}
	possessions := make([]Possession, 0, len(spec.Fields))
	for field := range spec.AllFields() {
		possessions = append(possessions, Possession{
			Owner:  owner,
			Field:  field,
			Nature: p.NatureOf(within, field.Type),
		})
	}
	return possessions
}

// Locate segue um Access campo a campo até a posse final (ex: order.cart.items).
func (p *Project) Locate(within *Artifact, subject Access) (Possession, bool) {
	if !subject.ReachesField() {
		return Possession{}, false
	}
	return p.follow(p.NatureOf(within, subject.Root), subject.Path)
}

// follow desce um campo por vez; o último passo do caminho é a posse procurada.
func (p *Project) follow(holder Nature, steps Path) (Possession, bool) {
	reached, found := p.possessionOf(holder, steps[0])
	if !found || len(steps) == 1 {
		return reached, found
	}
	return p.follow(reached.Nature, steps[1:])
}

func (p *Project) possessionOf(holder Nature, fieldName string) (Possession, bool) {
	if !holder.IsStruct() {
		return Possession{}, false
	}
	owner, field, found := p.fieldOf(holder.Declaration, fieldName, 0)
	if !found {
		return Possession{}, false
	}
	return Possession{Owner: owner, Field: field, Nature: p.NatureOf(owner.source, field.Type)}, true
}

// fieldOf procura o campo no próprio tipo e, se não achar, nos tipos embutidos (campos promovidos).
func (p *Project) fieldOf(owner Declaration, name string, depth int) (Declaration, FieldSpec, bool) {
	if own, found := owner.field(name); found {
		return owner, own, true
	}
	if depth >= resolutionDepth {
		return Declaration{}, FieldSpec{}, false
	}
	return p.promotedAmong(owner, owner.Spec.Fields, name, depth)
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
	if !embedded.IsEmbedded {
		return Declaration{}, FieldSpec{}, false
	}
	inner := p.NatureOf(owner.source, embedded.Type)
	if !inner.IsStruct() {
		return Declaration{}, FieldSpec{}, false
	}
	return p.fieldOf(inner.Declaration, name, depth+1)
}

func (p *Project) natureOf(within *Artifact, ref Reference, depth int) Nature {
	if ref.Shape == ShapeCollection {
		return Nature{Shape: ShapeCollection}
	}
	declaration, found := p.declared(within, ref)
	if !found || depth >= resolutionDepth {
		return Nature{Shape: ShapeOpaque}
	}
	return p.natureOfDeclaration(declaration, depth)
}

func (p *Project) natureOfDeclaration(declaration Declaration, depth int) Nature {
	underlying := declaration.Spec.Underlying
	if underlying.Shape == ShapeStruct {
		return Nature{Shape: ShapeStruct, Declaration: declaration}
	}
	inner := p.natureOf(declaration.source, underlying, depth+1)
	if declaration.Spec.IsAlias || inner.Shape == ShapeOpaque {
		return inner
	}
	if inner.IsStruct() {
		return Nature{Shape: ShapeStruct, Declaration: declaration.adopting(inner.Declaration)}
	}
	// Tipo definido sobre uma coleção: é ele o tipo dedicado.
	return Nature{Shape: ShapeCollection, Declaration: declaration}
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

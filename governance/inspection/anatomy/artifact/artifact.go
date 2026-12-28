// Package artifact é o modelo de inspeção: a forma normalizada de um arquivo de código,
// livre da sintaxe da sua linguagem, que os axiomas julgam.
package artifact

import (
	"iter"
	"slices"
)

// FieldSpec descreve um campo declarado em um tipo.
type FieldSpec struct {
	Name         string
	TypeName     string
	Type         Reference // Forma estrutural do tipo declarado do campo
	IsPrimitive  bool      // int, string, float64, bool, etc.
	Primitive    string    // Nome do primitivo declarado, também atrás de ponteiro (*int => int); vazio quando não é um
	IsExported   bool      // Visível fora do pacote
	IsCollection bool      // slice, array, map (ou ponteiro para um deles); bytes e runes crus não contam
	IsEmbedded   bool      // Campo embutido (sem nome próprio)
	At           Location
}

// Fields são as posses diretas de um tipo, na ordem em que foram declaradas.
type Fields []FieldSpec

// All percorre os campos na ordem de declaração.
func (f Fields) All() iter.Seq[FieldSpec] {
	return slices.Values(f)
}

// Named devolve o campo declarado com o nome dado.
func (f Fields) Named(name string) (FieldSpec, bool) {
	at := slices.IndexFunc(f, func(field FieldSpec) bool { return field.Name == name })
	if at < 0 {
		return FieldSpec{}, false
	}
	return f[at], true
}

// anyEmbedded informa se algum campo embutido satisfaz a condição.
func (f Fields) anyEmbedded(matches func(FieldSpec) bool) bool {
	return slices.ContainsFunc(f, func(field FieldSpec) bool { return field.IsEmbedded && matches(field) })
}

// Names devolve um índice rápido com o nome de cada campo.
func (f Fields) Names() map[string]bool {
	names := make(map[string]bool, len(f))
	for _, field := range f {
		names[field.Name] = true
	}
	return names
}

// TypeSpec descreve um tipo declarado: uma estrutura/classe com suas posses diretas (campos),
// ou um tipo definido/alias sobre outro tipo.
type TypeSpec struct {
	Name       string
	Underlying Reference  // Forma do tipo subjacente (STRUCT, COLLECTION, NAMED ou OPAQUE)
	IsAlias    bool       // true para alias transparente (ex: type Items = []Item)
	IsExported bool       // Visível fora do pacote
	Parameters Parameters // Parâmetros de tipo de um tipo genérico (type Stack[T any])
	Fields     Fields
	Methods    Methods // Métodos declarados por uma interface
	LineCount  int
	At         Location
}

// FieldCount devolve quantos campos o tipo declara, embutidos incluídos.
func (t TypeSpec) FieldCount() int {
	return len(t.Fields)
}

// EmbedsAny informa se algum campo embutido do tipo satisfaz a condição.
func (t TypeSpec) EmbedsAny(matches func(FieldSpec) bool) bool {
	return t.Fields.anyEmbedded(matches)
}

// AllFields percorre as posses diretas do tipo.
func (t TypeSpec) AllFields() iter.Seq[FieldSpec] {
	return t.Fields.All()
}

// Field devolve a posse direta com o nome dado.
func (t TypeSpec) Field(name string) (FieldSpec, bool) {
	return t.Fields.Named(name)
}

// FieldNames devolve um índice rápido das posses diretas do tipo.
func (t TypeSpec) FieldNames() map[string]bool {
	return t.Fields.Names()
}

// MethodSpec descreve um método declarado por uma interface: não tem corpo, só o que devolve.
type MethodSpec struct {
	Name   string
	Result Reference // Forma do primeiro valor devolvido
}

// Methods são os métodos declarados por uma interface.
type Methods []MethodSpec

// All percorre os métodos na ordem de declaração.
func (m Methods) All() iter.Seq[MethodSpec] {
	return slices.Values(m)
}

// AllMethods percorre os métodos que o tipo declara como interface.
func (t TypeSpec) AllMethods() iter.Seq[MethodSpec] {
	return t.Methods.All()
}

// VariableSpec descreve uma variável de pacote.
type VariableSpec struct {
	Name string
	Type Reference // Forma do tipo, escrito ou inferido do valor inicial
	At   Location
}

// Variables são as variáveis de pacote declaradas em um Artifact.
type Variables []VariableSpec

// All percorre as variáveis na ordem de declaração.
func (v Variables) All() iter.Seq[VariableSpec] {
	return slices.Values(v)
}

// Types são os tipos declarados em um Artifact.
type Types []TypeSpec

// All percorre os tipos na ordem de declaração.
func (t Types) All() iter.Seq[TypeSpec] {
	return slices.Values(t)
}

// Named devolve o tipo declarado com o nome dado.
func (t Types) Named(name string) (TypeSpec, bool) {
	at := slices.IndexFunc(t, func(spec TypeSpec) bool { return spec.Name == name })
	if at < 0 {
		return TypeSpec{}, false
	}
	return t[at], true
}

// Import registra um pacote importado e o nome local opcional dado a ele.
type Import struct {
	Alias string
	Path  string
}

// Imports são os pacotes importados por um Artifact.
type Imports []Import

// All percorre os pacotes importados na ordem de declaração.
func (i Imports) All() iter.Seq[Import] {
	return slices.Values(i)
}

// pathBehind devolve o caminho do pacote citado no arquivo pelo nome local dado.
func (i Imports) pathBehind(qualifier string, declared packageNames) (string, bool) {
	at := slices.IndexFunc(i, func(imported Import) bool {
		return imported.localName(declared[imported.Path]) == qualifier
	})
	if at < 0 {
		return "", false
	}
	return i[at].Path, true
}

// Artifact é o Aggregate Root que representa uma unidade de código normalizada.
type Artifact struct {
	Path        string
	Dialect     string
	Package     string // Identidade do pacote dentro do Project (ex: caminho de importação)
	PackageName string // Nome declarado do pacote
	Generated   bool   // Escrito por um programa, não por alguém do projeto
	Test        bool   // Arquivo de teste
	Imports     Imports
	Types       Types
	Variables   Variables
	Behaviors   Behaviors
}

// AllVariables percorre as variáveis de pacote declaradas no Artifact.
func (a *Artifact) AllVariables() iter.Seq[VariableSpec] {
	return a.Variables.All()
}

// AllImports percorre os pacotes importados pelo Artifact.
func (a *Artifact) AllImports() iter.Seq[Import] {
	return a.Imports.All()
}

// AllTypes percorre os tipos declarados no Artifact.
func (a *Artifact) AllTypes() iter.Seq[TypeSpec] {
	return a.Types.All()
}

// AllBehaviors percorre os comportamentos declarados no Artifact.
func (a *Artifact) AllBehaviors() iter.Seq[Behavior] {
	return a.Behaviors.All()
}

// FieldsOwnedBy retorna um índice rápido das posses diretas de um tipo.
func (a *Artifact) FieldsOwnedBy(typeName string) map[string]bool {
	owner, _ := a.Types.Named(typeName)
	return owner.FieldNames()
}

// FluentMethods devolve um índice rápido dos métodos de Fluent Interface declarados no Artifact.
func (a *Artifact) FluentMethods() map[string]bool {
	return a.Behaviors.FluentMethods()
}

// Origin devolve a identidade de um tipo de outro pacote citado pela Reference: o caminho de
// importação do pacote e o nome do tipo. Falso quando a Reference não nomeia um tipo qualificado
// ou o pacote não é importado pelo Artifact.
func (a *Artifact) Origin(ref Reference) (Identity, bool) {
	if !ref.IsNamed() || ref.Qualifier == "" {
		return Identity{}, false
	}
	importPath, found := a.importedAs(ref.Qualifier, nil)
	return Identity{Package: importPath, Name: ref.Name}, found
}

// importedAs devolve o caminho do pacote que o Artifact cita pelo nome local dado.
func (a *Artifact) importedAs(qualifier string, declared packageNames) (string, bool) {
	return a.Imports.pathBehind(qualifier, declared)
}

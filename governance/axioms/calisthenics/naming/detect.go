package naming

import (
	"fmt"

	"github.com/djurnel/strictly/governance/inspection/anatomy/artifact"
)

// Breach é um nome declarado que o Glossary recusa.
type Breach struct {
	Axiom  string
	Kind   string // type, field, function ou parameter
	Name   string
	Word   string
	Reason string
	At     artifact.Location
}

// Guidance retorna a orientação concisa de correção.
func (b Breach) Guidance() string {
	if b.Word == b.Name {
		return fmt.Sprintf("%s '%s' %s; write the word in full", b.Kind, b.Name, b.Reason)
	}
	return fmt.Sprintf("%s '%s': '%s' %s; write the word in full", b.Kind, b.Name, b.Word, b.Reason)
}

// findings acumula as quebras de um Artifact.
type findings []Breach

// name julga um nome declarado. Um nome vazio ou em branco (`_`) não nomeia nada.
func (f *findings) name(glossary Glossary, kind, name string, at artifact.Location) {
	if name == "" || name == "_" {
		return
	}
	objection, refused := glossary.judge(name)
	if !refused {
		return
	}
	*f = append(*f, Breach{Axiom: Axiom, Kind: kind, Name: name, Word: objection.word, Reason: objection.reason, At: at})
}

// Detect audita os nomes que um Artifact declara: tipos, campos, funções, métodos e parâmetros.
// O receiver de um método e as variáveis locais ficam de fora.
func Detect(glossary Glossary, target *artifact.Artifact) []Breach {
	if target == nil {
		return nil
	}
	var found findings
	for spec := range target.AllTypes() {
		found.typeNames(glossary, spec)
	}
	for behavior := range target.AllBehaviors() {
		found.behaviorNames(glossary, behavior)
	}
	return found
}

func (f *findings) typeNames(glossary Glossary, spec artifact.TypeSpec) {
	f.name(glossary, "type", spec.Name, spec.At)
	for field := range spec.AllFields() {
		f.fieldName(glossary, field)
	}
}

// fieldName julga o nome de um campo; um campo embutido leva o nome do seu tipo, julgado onde
// o tipo é declarado.
func (f *findings) fieldName(glossary Glossary, field artifact.FieldSpec) {
	if field.IsEmbedded {
		return
	}
	f.name(glossary, "field", field.Name, field.At)
}

func (f *findings) behaviorNames(glossary Glossary, behavior artifact.Behavior) {
	f.name(glossary, "function", behavior.Name, behavior.At)
	for input := range behavior.AllInputs() {
		f.name(glossary, "parameter", input.Name, input.At)
	}
}

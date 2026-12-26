// Package primitives julga o axioma calisthenics/wrap-primitives: a interface pública de um
// pacote não fala em primitivos crus.
package primitives

import (
	"fmt"

	"github.com/djurnel/strictly/governance/inspection/anatomy/artifact"
)

// Axiom identifica o axioma julgado por este pacote.
const Axiom = "calisthenics/wrap-primitives"

// Breach é um primitivo exposto na interface pública: em um campo ou em um parâmetro.
type Breach struct {
	Axiom     string
	Subject   string // Onde o primitivo aparece (ex: field 'Order.Total')
	Primitive string
	At        artifact.Location
}

// Guidance retorna a orientação concisa de correção.
func (b Breach) Guidance() string {
	return fmt.Sprintf("primitive '%s' exposed by %s; wrap it in a type that names the concept", b.Primitive, b.Subject)
}

// Detect audita os campos exportados dos structs exportados e os parâmetros das funções e dos
// métodos exportados de um Artifact.
func Detect(target *artifact.Artifact) []Breach {
	if target == nil {
		return nil
	}
	var found []Breach
	for spec := range target.AllTypes() {
		found = append(found, exposedFields(spec)...)
	}
	for behavior := range target.AllBehaviors() {
		found = append(found, exposedInputs(behavior)...)
	}
	return found
}

// exposedFields devolve os campos exportados de um tipo exportado declarados com um primitivo.
func exposedFields(spec artifact.TypeSpec) []Breach {
	if !spec.IsExported {
		return nil
	}
	var found []Breach
	for field := range spec.AllFields() {
		found = append(found, exposedField(spec.Name, field)...)
	}
	return found
}

func exposedField(owner string, field artifact.FieldSpec) []Breach {
	if !field.IsExported || field.Primitive == "" {
		return nil
	}
	subject := fmt.Sprintf("field '%s.%s'", owner, field.Name)
	return []Breach{{Axiom: Axiom, Subject: subject, Primitive: field.Primitive, At: field.At}}
}

// exposedInputs devolve os parâmetros de um comportamento exportado declarados com um primitivo.
func exposedInputs(behavior artifact.Behavior) []Breach {
	if !behavior.IsExported {
		return nil
	}
	var found []Breach
	for input := range behavior.AllInputs() {
		found = append(found, exposedInput(behavior.Name, input)...)
	}
	return found
}

func exposedInput(behavior string, input artifact.Input) []Breach {
	if input.Primitive == "" {
		return nil
	}
	subject := fmt.Sprintf("parameter '%s' of '%s'", input.Name, behavior)
	return []Breach{{Axiom: Axiom, Subject: subject, Primitive: input.Primitive, At: input.At}}
}

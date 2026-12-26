// Package encapsulation julga o axioma calisthenics/no-getters-setters: um tipo não entrega nem
// recebe os seus campos por métodos de acesso.
package encapsulation

import (
	"fmt"

	"github.com/djurnel/strictly/governance/inspection/anatomy/artifact"
)

// Axiom identifica o axioma julgado por este pacote.
const Axiom = "calisthenics/no-getters-setters"

// Breach é um método cujo corpo inteiro devolve ou grava um campo do seu dono.
type Breach struct {
	Axiom  string
	Kind   artifact.AccessorKind
	Owner  string
	Method string
	Field  string
	At     artifact.Location
}

// Guidance retorna a orientação concisa de correção.
func (b Breach) Guidance() string {
	if b.Kind == artifact.AccessorSetter {
		return fmt.Sprintf(
			"setter '%s.%s' only stores field '%s'; replace it with a method that names the change and guards it",
			b.Owner, b.Method, b.Field,
		)
	}
	return fmt.Sprintf(
		"getter '%s.%s' only returns field '%s'; move the behavior that needs it into '%s' (tell, don't ask)",
		b.Owner, b.Method, b.Field, b.Owner,
	)
}

// Detect audita os métodos de um Artifact. O Project diz quais nomes são campos do dono de cada
// método, que pode estar declarado em outro arquivo do pacote.
func Detect(project *artifact.Project, target *artifact.Artifact) []Breach {
	if target == nil {
		return nil
	}
	if project == nil {
		project = artifact.Assemble([]*artifact.Artifact{target})
	}
	var found []Breach
	for behavior := range target.AllBehaviors() {
		found = append(found, judge(project.FieldsOwnedBy(target, behavior.OwnerType), behavior)...)
	}
	return found
}

// judge devolve a quebra de um método de acesso a um campo do próprio dono.
func judge(owned map[string]bool, behavior artifact.Behavior) []Breach {
	accessor := behavior.Accessor
	if accessor.Kind == "" || !owned[accessor.Field] {
		return nil
	}
	return []Breach{{
		Axiom:  Axiom,
		Kind:   accessor.Kind,
		Owner:  behavior.OwnerType,
		Method: behavior.Name,
		Field:  accessor.Field,
		At:     behavior.At,
	}}
}

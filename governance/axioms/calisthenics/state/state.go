// Package state julga o axioma calisthenics/max-instance-variables: um tipo guarda poucas
// variáveis de instância.
package state

import (
	"fmt"

	"github.com/diurnel/strictly/governance/inspection/anatomy/artifact"
)

// Axiom identifica o axioma julgado por este pacote.
const Axiom = "calisthenics/max-instance-variables"

// DefaultFields é o limite de Jeff Bay: duas variáveis de instância por tipo.
const DefaultFields = 2

// Limit governa quantos campos um struct pode declarar.
type Limit struct {
	maxFields int
}

// Allow define o limite de campos por struct.
func Allow(maxFields int) Limit {
	if maxFields <= 0 {
		maxFields = DefaultFields
	}
	return Limit{maxFields: maxFields}
}

// exceededBy informa se a quantidade de campos passa do limite.
func (l Limit) exceededBy(fields int) bool {
	return fields > l.maxFields
}

// Breach é um struct com mais campos do que o limite.
type Breach struct {
	Axiom  string
	Type   string
	Fields int
	Max    int
	At     artifact.Location
}

// Guidance retorna a orientação concisa de correção.
func (b Breach) Guidance() string {
	return fmt.Sprintf(
		"type '%s' holds %d instance variables (max %d); group the ones that change together into a type of their own",
		b.Type, b.Fields, b.Max,
	)
}

// Detect audita os structs declarados em um Artifact contra o Limit.
func Detect(limit Limit, target *artifact.Artifact) []Breach {
	if target == nil {
		return nil
	}
	var found []Breach
	for spec := range target.AllTypes() {
		found = append(found, limit.judge(spec)...)
	}
	return found
}

// judge devolve a quebra de um tipo, ou nada quando ele respeita o limite.
func (l Limit) judge(spec artifact.TypeSpec) []Breach {
	fields := spec.FieldCount()
	if !l.exceededBy(fields) {
		return nil
	}
	return []Breach{{Axiom: Axiom, Type: spec.Name, Fields: fields, Max: l.maxFields, At: spec.At}}
}

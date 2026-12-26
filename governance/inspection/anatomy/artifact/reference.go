package artifact

// Shape classifica a forma estrutural de um tipo.
type Shape string

const (
	ShapeStruct     Shape = "STRUCT"
	ShapeCollection Shape = "COLLECTION"
	ShapeNamed      Shape = "NAMED"
	ShapeOpaque     Shape = "OPAQUE"
)

// Reference descreve como um campo, variável ou declaração aponta para um tipo.
// Ponteiros são transparentes: *Cart e Cart produzem a mesma Reference.
type Reference struct {
	Shape     Shape
	Qualifier string // Nome local do pacote importado; vazio quando o tipo é do próprio pacote
	Name      string // Nome do tipo quando Shape é NAMED
}

// Named constrói a Reference de um tipo declarado, qualificado ou não.
func Named(qualifier, name string) Reference {
	return Reference{Shape: ShapeNamed, Qualifier: qualifier, Name: name}
}

// IsNamed informa se a Reference aponta para um tipo declarado pelo nome.
func (r Reference) IsNamed() bool {
	return r.Shape == ShapeNamed && r.Name != ""
}

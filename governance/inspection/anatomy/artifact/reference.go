package artifact

// Shape classifica a forma estrutural de um tipo.
type Shape string

// Formas estruturais que uma Reference pode ter.
const (
	ShapeStruct     Shape = "STRUCT"
	ShapeCollection Shape = "COLLECTION"
	ShapeNamed      Shape = "NAMED"
	ShapeOpaque     Shape = "OPAQUE"
	ShapeResult     Shape = "RESULT"
)

// Reference descreve como um campo, variável ou declaração aponta para um tipo.
// Ponteiros são transparentes: *Cart e Cart produzem a mesma Reference.
//
// O nome qualificado diz coisas diferentes conforme a forma: o tipo declarado (NAMED),
// o tipo dos elementos (COLLECTION) ou a função cujo resultado é o tipo (RESULT).
type Reference struct {
	Shape     Shape
	Qualifier string // Nome local do pacote importado; vazio quando é do próprio pacote
	Name      string
}

// Named constrói a Reference de um tipo declarado, qualificado ou não.
func Named(qualifier, name string) Reference {
	return Reference{Shape: ShapeNamed, Qualifier: qualifier, Name: name}
}

// IsNamed informa se a Reference aponta para um tipo declarado pelo nome.
func (r Reference) IsNamed() bool {
	return r.Shape == ShapeNamed && r.Name != ""
}

// CollectionOf constrói a Reference de uma coleção. O tipo dos elementos só é guardado
// quando é um tipo declarado pelo nome ([]Order, map[string]*Order).
func CollectionOf(element Reference) Reference {
	if !element.IsNamed() {
		return Reference{Shape: ShapeCollection}
	}
	return Reference{Shape: ShapeCollection, Qualifier: element.Qualifier, Name: element.Name}
}

// Result constrói a Reference do tipo devolvido por uma função do pacote (ex: load(), repo.Load()).
// Como a sintaxe de uma conversão é a mesma (Cart(x)), o nome também pode ser o de um tipo.
func Result(qualifier, name string) Reference {
	return Reference{Shape: ShapeResult, Qualifier: qualifier, Name: name}
}

// Element devolve a Reference dos elementos de uma coleção; opaca quando eles não têm tipo declarado.
func (r Reference) Element() Reference {
	if r.Shape != ShapeCollection || r.Name == "" {
		return Reference{Shape: ShapeOpaque}
	}
	return Named(r.Qualifier, r.Name)
}

// IsTraceable informa se a Reference leva a algum tipo declarado: o próprio, o dos elementos
// ou o do resultado de uma função.
func (r Reference) IsTraceable() bool {
	return r.Name != ""
}

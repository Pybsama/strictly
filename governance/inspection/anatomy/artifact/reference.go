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
	ShapeSequence   Shape = "SEQUENCE" // Iterador de um valor por vez (iter.Seq[T])
	ShapePairs      Shape = "PAIRS"    // Iterador de pares (iter.Seq2[K, V])
	ShapeVariable   Shape = "VARIABLE" // Variável de pacote
)

// Reference descreve como um campo, variável ou declaração aponta para um tipo.
// Ponteiros são transparentes: *Cart e Cart produzem a mesma Reference.
//
// O nome qualificado diz coisas diferentes conforme a forma: o tipo declarado (NAMED),
// o tipo dos elementos (COLLECTION, SEQUENCE, PAIRS), a função cujo resultado é o tipo (RESULT)
// ou a variável de pacote cujo tipo é o apontado (VARIABLE).
type Reference struct {
	Shape     Shape
	Qualifier string // Nome local do pacote importado; vazio quando é do próprio pacote
	Name      string
	Nesting   int       // Coleções entre esta e o tipo nomeado dos elementos: 1 em [][]Order
	Arguments Arguments // Tipos passados de um tipo genérico (Stack[Order]); zero quando não há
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
	return holding(ShapeCollection, element)
}

// SequenceOf constrói a Reference de um iterador que entrega um valor por vez (iter.Seq[T]).
func SequenceOf(element Reference) Reference {
	return holding(ShapeSequence, element)
}

// PairsOf constrói a Reference de um iterador de pares (iter.Seq2[K, V]), pelo tipo dos valores.
func PairsOf(value Reference) Reference {
	return holding(ShapePairs, value)
}

// holding constrói a Reference de algo que guarda elementos. O tipo dos elementos só é lembrado
// quando é um tipo nomeado ou uma coleção de tipo nomeado.
func holding(shape Shape, element Reference) Reference {
	if element.IsNamed() {
		return Reference{Shape: shape, Qualifier: element.Qualifier, Name: element.Name}
	}
	if element.Shape == ShapeCollection && element.Name != "" {
		return Reference{Shape: shape, Qualifier: element.Qualifier, Name: element.Name, Nesting: element.Nesting + 1}
	}
	return Reference{Shape: shape}
}

// Variable constrói a Reference do tipo de uma variável de pacote (ex: registry, shop.Registry).
func Variable(qualifier, name string) Reference {
	return Reference{Shape: ShapeVariable, Qualifier: qualifier, Name: name}
}

// Result constrói a Reference do tipo devolvido por uma função do pacote (ex: load(), repo.Load()).
// Como a sintaxe de uma conversão é a mesma (Cart(x)), o nome também pode ser o de um tipo.
func Result(qualifier, name string) Reference {
	return Reference{Shape: ShapeResult, Qualifier: qualifier, Name: name}
}

// Element devolve a Reference dos elementos de uma coleção; opaca quando eles não têm tipo declarado.
func (r Reference) Element() Reference {
	if r.Shape != ShapeCollection && r.Shape != ShapePairs {
		return Reference{Shape: ShapeOpaque}
	}
	return r.held()
}

// Leading devolve a Reference do que um iterador entrega à primeira variável de um range.
// Só iter.Seq entrega o elemento ali; coleções e iter.Seq2 entregam o índice ou a chave.
func (r Reference) Leading() Reference {
	if r.Shape != ShapeSequence {
		return Reference{Shape: ShapeOpaque}
	}
	return r.held()
}

// held devolve a Reference do que está guardado: o tipo nomeado, ou a coleção um nível abaixo.
func (r Reference) held() Reference {
	if r.Name == "" {
		return Reference{Shape: ShapeOpaque}
	}
	if r.Nesting > 0 {
		return Reference{Shape: ShapeCollection, Qualifier: r.Qualifier, Name: r.Name, Nesting: r.Nesting - 1}
	}
	return Named(r.Qualifier, r.Name)
}

// Holds informa se a Reference guarda elementos: uma coleção ou um iterador.
func (r Reference) Holds() bool {
	return r.Shape == ShapeCollection || r.Shape == ShapeSequence || r.Shape == ShapePairs
}

// IsTraceable informa se a Reference leva a algum tipo declarado: o próprio, o dos elementos
// ou o do resultado de uma função.
func (r Reference) IsTraceable() bool {
	return r.Name != ""
}

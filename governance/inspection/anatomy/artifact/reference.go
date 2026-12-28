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
	ShapeFunction   Shape = "FUNCTION" // Tipo função escrito no código (func() *Cart), pelo que devolve
)

// Reference descreve como um campo, variável ou declaração aponta para um tipo.
// Ponteiros são transparentes: *Cart e Cart produzem a mesma Reference.
//
// O nome qualificado diz coisas diferentes conforme a forma: o tipo declarado (NAMED),
// o tipo dos elementos (COLLECTION, SEQUENCE, PAIRS), o tipo que uma função desse tipo devolve
// (FUNCTION), a função cujo resultado é o tipo (RESULT) ou a variável de pacote cujo tipo é o
// apontado (VARIABLE).
type Reference struct {
	Shape     Shape
	Qualifier string // Nome local do pacote importado; vazio quando é do próprio pacote
	Name      string
	Depth     Depth     // O que fica entre esta e o tipo nomeado que ela guarda ou devolve
	Arguments Arguments // Tipos passados de um tipo genérico (Stack[Order]); zero quando não há
}

// Depth é o que fica entre uma Reference e o tipo nomeado que ela guarda ou devolve: as coleções
// abaixo da primeira e, no nível mais interno, uma função que devolve o tipo nomeado.
type Depth struct {
	Collections int  // 1 em [][]Order
	Calls       bool // []func() *Order
}

// wrapped devolve a profundidade com mais uma coleção por fora.
func (d Depth) wrapped() Depth {
	d.Collections++
	return d
}

// unwrapped devolve a profundidade com uma coleção a menos.
func (d Depth) unwrapped() Depth {
	d.Collections--
	return d
}

// called devolve a profundidade de algo que guarda ou devolve uma função com esta profundidade:
// só se lembra de uma função que devolve o próprio tipo nomeado.
func (d Depth) called() (Depth, bool) {
	return Depth{Calls: true}, d == Depth{}
}

// Named constrói a Reference de um tipo declarado, qualificado ou não.
func Named(qualifier, name string) Reference {
	return Reference{Shape: ShapeNamed, Qualifier: qualifier, Name: name}
}

// isInstance informa se a Reference leva tipos passados ou tipos dos valores dados a uma chamada.
func (r Reference) isInstance() bool {
	return !r.Arguments.isZero()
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

// FunctionOf constrói a Reference de um tipo função escrito no código (func() *Cart), pelo
// primeiro valor que ele devolve.
func FunctionOf(result Reference) Reference {
	return holding(ShapeFunction, result)
}

// holding constrói a Reference de algo que guarda elementos ou de uma função que devolve um valor.
// O que é guardado ou devolvido só é lembrado quando é um tipo nomeado, uma coleção de tipo
// nomeado ou uma função que devolve um tipo nomeado.
func holding(shape Shape, element Reference) Reference {
	depth, kept := element.depthBelow()
	if !kept {
		return Reference{Shape: shape}
	}
	return Reference{Shape: shape, Qualifier: element.Qualifier, Name: element.Name, Depth: depth}
}

// depthBelow devolve a profundidade de algo que guarda ou devolve esta Reference; falso quando
// não há o que lembrar: nenhum tipo nomeado, ou uma função que não devolve o próprio tipo nomeado.
func (r Reference) depthBelow() (Depth, bool) {
	switch {
	case r.IsNamed():
		return Depth{}, true
	case r.Name == "":
		return Depth{}, false
	case r.Shape == ShapeCollection:
		return r.Depth.wrapped(), true
	case r.Shape == ShapeFunction:
		return r.Depth.called()
	}
	return Depth{}, false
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

// Returned devolve a Reference do que uma função de um tipo função escrito no código devolve;
// opaca quando a Reference não é a de um tipo função ou o resultado não tem tipo declarado.
func (r Reference) Returned() Reference {
	if r.Shape != ShapeFunction {
		return Reference{Shape: ShapeOpaque}
	}
	return r.held()
}

// held devolve a Reference do que está guardado ou devolvido: o tipo nomeado, a coleção um nível
// abaixo ou a função que devolve o tipo nomeado.
func (r Reference) held() Reference {
	switch {
	case r.Name == "":
		return Reference{Shape: ShapeOpaque}
	case r.Depth.Collections > 0:
		return Reference{Shape: ShapeCollection, Qualifier: r.Qualifier, Name: r.Name, Depth: r.Depth.unwrapped()}
	case r.Depth.Calls:
		return Reference{Shape: ShapeFunction, Qualifier: r.Qualifier, Name: r.Name}
	}
	return Named(r.Qualifier, r.Name)
}

// holdsFunctions informa se, no nível mais interno, a Reference guarda funções ([]func() *Order).
func (r Reference) holdsFunctions() bool {
	return r.Depth.Calls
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

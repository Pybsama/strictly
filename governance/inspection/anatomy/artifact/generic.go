package artifact

import "slices"

// Argument é um tipo passado a um tipo ou a uma função genérica (o Order de Stack[Order]) ou o
// tipo de um argumento de uma chamada, do qual o tipo passado é deduzido ([]Order em First(orders)).
type Argument struct {
	Shape     Shape
	Qualifier string
	Name      string
	Depth     Depth // O que fica entre o tipo do argumento e o tipo nomeado que ele guarda
}

// fits informa se o tipo do argumento tem a forma do tipo declarado do parâmetro que o recebe:
// T recebe um tipo nomeado, []T e map[K]V uma coleção de tipo nomeado, na mesma profundidade.
func (a Argument) fits(declared Reference) bool {
	return a.Name != "" && a.Shape == declared.Shape && a.Depth == declared.Depth && !declared.isInstance()
}

// argumentTypes guarda, pela posição, os dois primeiros tipos passados ou os tipos dos dois
// primeiros valores dados a uma chamada.
type argumentTypes [2]Argument

// placing devolve os tipos com o da posição dada trocado, quando a posição cabe.
func (t argumentTypes) placing(position int, argument Argument) argumentTypes {
	if position < 0 || position >= len(t) {
		return t
	}
	t[position] = argument
	return t
}

// isEmpty informa se nenhum tipo foi guardado.
func (t argumentTypes) isEmpty() bool {
	return t == argumentTypes{}
}

// inferredFor deduz, dos tipos dos valores dados a uma chamada, os tipos passados aos parâmetros de
// tipo da função que declara esses parâmetros e recebe esses valores.
func (t argumentTypes) inferredFor(parameters Parameters, inputs Inputs) Arguments {
	var bound Arguments
	for position, given := range t {
		declared := inputs.typeAt(position)
		bound = bound.inferring(parameters.position(declared), declared, given)
	}
	return bound
}

// Arguments são os tipos passados de uma Reference, pela posição do parâmetro. Só os dois
// primeiros são guardados, e só quando são tipos nomeados. Quando a chamada de uma função genérica
// não escreve os tipos passados, guardam os tipos dos dois primeiros valores dados na chamada, de
// onde os tipos passados são deduzidos.
type Arguments struct {
	types    argumentTypes
	inferred bool // Os tipos são os dos valores dados na chamada, pela posição do argumento
}

// ArgumentsOf guarda os tipos passados escritos em uma instanciação.
func ArgumentsOf(written ...Reference) Arguments {
	var arguments Arguments
	for position, argument := range written {
		arguments = arguments.with(position, argument)
	}
	return arguments
}

// InferredFrom guarda os tipos dos valores dados a uma chamada que não escreve os tipos passados.
// Só um tipo nomeado ou uma coleção de tipo nomeado ajuda a deduzir; sem nenhum, não há o que guardar.
func InferredFrom(given ...Reference) Arguments {
	arguments := Arguments{inferred: true}
	for position, argument := range given {
		arguments = arguments.giving(position, argument)
	}
	if arguments.isEmpty() {
		return Arguments{}
	}
	return arguments
}

// isEmpty informa se nenhum tipo foi guardado, deduzido ou não.
func (a Arguments) isEmpty() bool {
	return a.types.isEmpty()
}

// isZero informa se não há tipo passado nem tipo de argumento guardado.
func (a Arguments) isZero() bool {
	return a == Arguments{}
}

// with guarda o tipo passado na posição dada, quando ele cabe e é um tipo nomeado.
func (a Arguments) with(position int, argument Reference) Arguments {
	if !argument.IsNamed() {
		return a
	}
	a.types = a.types.placing(position, Argument{Shape: ShapeNamed, Qualifier: argument.Qualifier, Name: argument.Name})
	return a
}

// giving guarda o tipo do argumento da posição dada, quando ele cabe e pode deduzir um parâmetro.
func (a Arguments) giving(position int, argument Reference) Arguments {
	if !argument.IsTraceable() || argument.isInstance() {
		return a
	}
	if !argument.IsNamed() && (argument.Shape != ShapeCollection || argument.holdsFunctions()) {
		return a
	}
	given := Argument{Shape: argument.Shape, Qualifier: argument.Qualifier, Name: argument.Name, Depth: argument.Depth}
	a.types = a.types.placing(position, given)
	return a
}

// at devolve o tipo passado na posição dada, quando ele foi guardado.
func (a Arguments) at(position int) (Argument, bool) {
	if position < 0 || position >= len(a.types) || a.types[position].Name == "" {
		return Argument{}, false
	}
	return a.types[position], true
}

// boundTo devolve os tipos passados aos parâmetros de tipo de uma função: os escritos na chamada
// ou, quando ela não os escreve, os deduzidos dos valores dados na chamada. Um parâmetro é
// deduzido do primeiro valor cujo parâmetro é declarado como T, *T, []T ou map[K]V (só V) e cujo
// tipo tem essa forma.
func (a Arguments) boundTo(parameters Parameters, inputs Inputs) Arguments {
	if !a.inferred {
		return a
	}
	return a.types.inferredFor(parameters, inputs)
}

// inferring guarda o tipo deduzido para o parâmetro de tipo da posição dada, quando o argumento
// tem a forma do tipo declarado e o parâmetro ainda não foi deduzido.
func (a Arguments) inferring(position int, declared Reference, given Argument) Arguments {
	if _, taken := a.at(position); taken || position < 0 || !given.fits(declared) {
		return a
	}
	return a.with(position, Named(given.Qualifier, given.Name))
}

// Parameters são os nomes dos parâmetros de tipo de uma declaração, na ordem em que foram escritos.
type Parameters []string

// position devolve a posição do parâmetro que a Reference nomeia: um nome sem pacote, igual ao
// de um parâmetro.
func (p Parameters) position(ref Reference) int {
	if ref.Qualifier != "" || ref.Name == "" {
		return -1
	}
	return slices.Index(p, ref.Name)
}

// instance é a instância de um tipo genérico: os tipos passados e o Artifact onde foram
// escritos, que é onde os nomes deles se resolvem.
type instance struct {
	arguments Arguments
	written   *Artifact
}

// resolve troca um parâmetro de tipo pelo tipo passado a esta instância: em Stack[Order], o T de
// `items []T` e de `Pop() T` é Order. Devolve a Reference e o Artifact onde ela se resolve;
// o que não nomeia um parâmetro volta como veio.
func (i instance) resolve(parameters Parameters, ref Reference, written *Artifact) (Reference, *Artifact) {
	argument, bound := i.arguments.at(parameters.position(ref))
	if !bound {
		return ref, written
	}
	ref.Qualifier, ref.Name = argument.Qualifier, argument.Name
	return ref, i.written
}

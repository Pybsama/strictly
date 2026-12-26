package artifact

import "slices"

// Argument é um tipo nomeado passado a um tipo genérico (o Order de Stack[Order]).
type Argument struct {
	Qualifier string
	Name      string
}

// Arguments são os tipos passados de uma Reference, pela posição do parâmetro. Só os dois
// primeiros são guardados, e só quando são tipos nomeados.
type Arguments [2]Argument

// ArgumentsOf guarda os tipos passados escritos em uma instanciação.
func ArgumentsOf(written ...Reference) Arguments {
	var arguments Arguments
	for position, argument := range written {
		arguments = arguments.with(position, argument)
	}
	return arguments
}

// with guarda o tipo passado na posição dada, quando ele cabe e é um tipo nomeado.
func (a Arguments) with(position int, argument Reference) Arguments {
	if position >= len(a) || !argument.IsNamed() {
		return a
	}
	a[position] = Argument{Qualifier: argument.Qualifier, Name: argument.Name}
	return a
}

// at devolve o tipo passado na posição dada, quando ele foi guardado.
func (a Arguments) at(position int) (Argument, bool) {
	if position < 0 || position >= len(a) || a[position].Name == "" {
		return Argument{}, false
	}
	return a[position], true
}

// Parameters são os nomes dos parâmetros de tipo de uma declaração, na ordem em que foram escritos.
type Parameters []string

// position devolve a posição do parâmetro que a Reference nomeia: um nome sem pacote, igual ao
// de um parâmetro.
func (p Parameters) position(ref Reference) int {
	if ref.Qualifier != "" {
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

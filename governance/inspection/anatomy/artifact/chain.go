package artifact

import (
	"slices"
	"strings"
)

// Location identifica o ponto exato no código onde um fato ocorre.
type Location struct {
	Path   string
	Line   int
	Column int
}

// Chain representa uma sequência de colaboração entre objetos (ex: customer.GetWallet().Deduct()).
type Chain struct {
	Initiator     string
	IsPackageCall bool
	Steps         Steps
	Route         Access // A cadeia com o tipo de quem a inicia e a forma de cada salto; vazia quando não se sabe
	At            Location
}

// Steps são os saltos de uma Chain, do primeiro ao último.
type Steps []string

// intermediateAmong informa se todos os saltos antes do último estão entre os métodos dados.
// Uma cadeia de um salto só não tem salto intermediário.
func (s Steps) intermediateAmong(methods map[string]bool) bool {
	if len(s) < 2 || len(methods) == 0 {
		return false
	}
	return !slices.ContainsFunc(s[:len(s)-1], func(step string) bool { return !methods[step] })
}

// called devolve o Access de uma cadeia em que todo salto é uma chamada.
func (s Steps) called() Access {
	route := Access{}
	for _, step := range s {
		route = route.Calling(step)
	}
	return route
}

// after escreve os saltos em sequência a partir de quem inicia a cadeia.
func (s Steps) after(initiator string) string {
	return initiator + "." + strings.Join(s, ".")
}

// Chains são as cadeias de colaboração encontradas em um Behavior.
type Chains []Chain

// Each visita cada cadeia na ordem em que aparece no código.
func (c Chains) Each(visit func(Chain)) {
	for _, chain := range c {
		visit(chain)
	}
}

// Expression escreve a cadeia como aparece no código: quem inicia e cada salto.
func (c Chain) Expression() string {
	return c.Steps.after(c.Initiator)
}

// ReachesOwnedField verifica se o próprio dono (receiver/this) fala diretamente
// com uma posse sua (ex: c.wallet.Deduct()).
func (c Chain) ReachesOwnedField(ownerAlias string, ownedFields map[string]bool) bool {
	if ownerAlias == "" || c.Initiator != ownerAlias || len(c.Steps) < 2 {
		return false
	}
	return ownedFields[c.Steps[0]]
}

// StaysOnReceiver verifica se cada salto intermediário é um método fluente, que devolve o
// próprio receptor. O último salto pode ser um método terminal (ex: Build(), Execute(), Save()).
func (c Chain) StaysOnReceiver(fluentMethods map[string]bool) bool {
	return c.Steps.intermediateAmong(fluentMethods)
}

// route devolve o caminho tipado da cadeia. Quando ele não foi registrado, cada salto é lido
// como uma chamada feita a um tipo desconhecido.
func (c Chain) route() Access {
	if len(c.Route.Path) > 0 {
		return c.Route
	}
	return c.Steps.called()
}

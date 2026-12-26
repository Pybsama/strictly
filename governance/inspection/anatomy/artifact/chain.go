package artifact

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
	Steps         []string
	At            Location
}

// Chains são as cadeias de colaboração encontradas em um Behavior.
type Chains []Chain

// Each visita cada cadeia na ordem em que aparece no código.
func (c Chains) Each(visit func(Chain)) {
	for _, chain := range c {
		visit(chain)
	}
}

// ReachesOwnedField verifica se o próprio dono (receiver/this) fala diretamente
// com uma posse sua (ex: c.wallet.Deduct()).
func (c Chain) ReachesOwnedField(ownerAlias string, ownedFields map[string]bool) bool {
	if ownerAlias == "" || c.Initiator != ownerAlias || len(c.Steps) < 2 {
		return false
	}
	return ownedFields[c.Steps[0]]
}

// StrangerDepth mede quantos estranhos são atravessados além de um amigo imediato.
func (c Chain) StrangerDepth(ownerAlias string, ownedFields map[string]bool) int {
	if c.IsPackageCall {
		return 0
	}
	if c.ReachesOwnedField(ownerAlias, ownedFields) {
		return len(c.Steps) - 1
	}
	return len(c.Steps)
}

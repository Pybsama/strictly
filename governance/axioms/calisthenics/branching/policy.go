package branching

// Axiom identifica o axioma julgado por este pacote.
const Axiom = "calisthenics/no-else"

// Policy governa o uso de cláusulas de guarda em vez de ramificações else.
type Policy struct {
	forbidElse bool
}

// GuardClausesOnly ativa a proibição de ramos else.
func GuardClausesOnly() Policy {
	return Policy{forbidElse: true}
}

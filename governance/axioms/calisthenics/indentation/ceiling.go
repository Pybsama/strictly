package indentation

const Axiom = "calisthenics/one-level-indentation"

// Ceiling governa a profundidade máxima de blocos de controle dentro de um Behavior.
type Ceiling struct {
	maxDepth int
}

// Enforce define o teto de indentação permitido (padrão Jeff Bay: 1).
func Enforce(maxDepth int) Ceiling {
	if maxDepth <= 0 {
		maxDepth = 1
	}
	return Ceiling{maxDepth: maxDepth}
}

func (c Ceiling) ExceededBy(depth int) bool {
	return depth > c.maxDepth
}

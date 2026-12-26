package verdict

type Location struct {
	Path   string
	Line   int
	Column int
}

type Violation struct {
	Axiom    string
	Guidance string
	At       Location
}

type Verdict struct {
	inspected  int
	violations []Violation
}

func Issue(inspected int, violations []Violation) Verdict {
	return Verdict{inspected: inspected, violations: violations}
}

func (v Verdict) IsApproved() bool        { return len(v.violations) == 0 }
func (v Verdict) InspectedCount() int     { return v.inspected }
func (v Verdict) Violations() []Violation { return v.violations }

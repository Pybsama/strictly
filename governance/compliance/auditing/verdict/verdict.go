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

// Omission is a file the audit was asked to judge, or needed to resolve types, and could not
// inspect. Code that was not inspected was not judged, so an audit with omissions approves nothing.
type Omission struct {
	Path   string
	Reason string
}

type Verdict struct {
	inspected  int
	violations []Violation
	omissions  []Omission
}

func Issue(inspected int, violations []Violation, omissions []Omission) Verdict {
	return Verdict{inspected: inspected, violations: violations, omissions: omissions}
}

// IsApproved reports whether everything was inspected and nothing was found.
func (v Verdict) IsApproved() bool { return !v.IsRejected() && v.IsComplete() }

// IsRejected reports whether at least one violation was found.
func (v Verdict) IsRejected() bool { return len(v.violations) > 0 }

// IsComplete reports whether every file the audit needed could be inspected.
func (v Verdict) IsComplete() bool { return len(v.omissions) == 0 }

// InspectedCount is the number of target files that were actually inspected.
func (v Verdict) InspectedCount() int     { return v.inspected }
func (v Verdict) Violations() []Violation { return v.violations }
func (v Verdict) Omissions() []Omission   { return v.omissions }

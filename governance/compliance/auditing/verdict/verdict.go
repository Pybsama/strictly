// Package verdict holds the final judgment of an Audit.
package verdict

import (
	"iter"
	"slices"
)

// Location is the place in the source where a Violation occurs.
type Location struct {
	Path   string
	Line   int
	Column int
}

// Violation is a breach of an axiom as recorded in a Verdict: where it is, which axiom it
// contradicts and how to resolve it.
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

// Verdict is the final judgment of an Audit: approved, rejected with Violations,
// or incomplete with Omissions.
type Verdict struct {
	inspected  int
	violations violations
	omissions  omissions
}

// Issue builds the Verdict of an Audit from what it inspected, found and left out.
func Issue(inspected int, found []Violation, omitted []Omission) Verdict {
	return Verdict{inspected: inspected, violations: found, omissions: omitted}
}

// IsApproved reports whether everything was inspected and nothing was found.
func (v Verdict) IsApproved() bool { return !v.IsRejected() && v.IsComplete() }

// IsRejected reports whether at least one violation was found.
func (v Verdict) IsRejected() bool { return len(v.violations) > 0 }

// IsComplete reports whether every file the audit needed could be inspected.
func (v Verdict) IsComplete() bool { return len(v.omissions) == 0 }

// Retaining returns this Verdict with only the Violations given, from what it inspected and
// with what it left out: the judgment of a narrower question asked of the same audit.
func (v Verdict) Retaining(found []Violation) Verdict {
	return Issue(v.inspected, found, v.omissions)
}

// Violations returns a copy of what the Audit found, sorted by location.
func (v Verdict) Violations() []Violation { return v.violations.copy() }

// AllViolations walks what the Audit found, sorted by location.
func (v Verdict) AllViolations() iter.Seq[Violation] { return v.violations.all() }

// ViolationCount is the number of violations the Audit found.
func (v Verdict) ViolationCount() int { return len(v.violations) }

// Omissions returns a copy of the list of files the Audit could not inspect.
func (v Verdict) Omissions() []Omission { return v.omissions.copy() }

// AllOmissions walks the files the Audit could not inspect.
func (v Verdict) AllOmissions() iter.Seq[Omission] { return v.omissions.all() }

// OmissionCount is the number of files the Audit could not inspect.
func (v Verdict) OmissionCount() int { return len(v.omissions) }

// violations are the violations of a Verdict, in the order they are reported.
type violations []Violation

func (v violations) all() iter.Seq[Violation] { return slices.Values(v) }

func (v violations) copy() []Violation { return slices.Clone(v) }

// omissions are the omissions of a Verdict, in the order they are reported.
type omissions []Omission

func (o omissions) all() iter.Seq[Omission] { return slices.Values(o) }

func (o omissions) copy() []Omission { return slices.Clone(o) }

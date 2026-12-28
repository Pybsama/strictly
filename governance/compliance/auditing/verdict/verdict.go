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
// contradicts, how much it weighs and how to resolve it.
type Violation struct {
	Axiom    string
	Guidance string
	Severity Severity
	At       Location
}

// rejectsAt reports whether this Violation rejects an audit that fails at a threshold.
func (v Violation) rejectsAt(threshold Severity) bool {
	return v.Severity.reaches(threshold)
}

// Omission is a file the audit was asked to judge, or needed to resolve types, and could not
// inspect. Code that was not inspected was not judged, so an audit with omissions approves nothing.
type Omission struct {
	Path   string
	Reason string
}

// Verdict is the final judgment of an Audit: approved, rejected with Violations at or above
// its threshold, or incomplete with Omissions.
type Verdict struct {
	inspected  int
	violations violations
	omissions  omissions
	threshold  Severity
}

// Issue builds the Verdict of an Audit from what it inspected, found and left out. It fails on
// errors until it is told otherwise.
func Issue(inspected int, found []Violation, omitted []Omission) Verdict {
	return Verdict{inspected: inspected, violations: found, omissions: omitted}
}

// FailingAt returns this Verdict judged at a threshold: it rejects when a Violation is at least
// as grave as the threshold.
func (v Verdict) FailingAt(threshold Severity) Verdict {
	judged := v
	judged.threshold = threshold
	return judged
}

// IsApproved reports whether everything was inspected and nothing found reaches the threshold.
func (v Verdict) IsApproved() bool { return !v.IsRejected() && v.IsComplete() }

// IsRejected reports whether at least one violation reaches the threshold.
func (v Verdict) IsRejected() bool { return v.violations.reach(v.threshold) }

// IsComplete reports whether every file the audit needed could be inspected.
func (v Verdict) IsComplete() bool { return len(v.omissions) == 0 }

// Retaining returns this Verdict with only the Violations given, from what it inspected, with
// what it left out and at its threshold: the judgment of a narrower question asked of the same audit.
func (v Verdict) Retaining(found []Violation) Verdict {
	return Issue(v.inspected, found, v.omissions).FailingAt(v.threshold)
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

// reach reports whether any of the violations reaches a threshold.
func (v violations) reach(threshold Severity) bool {
	return slices.ContainsFunc(v, func(found Violation) bool { return found.rejectsAt(threshold) })
}

// tally counts the violations of each Severity, from the gravest.
func (v violations) tally() [Notice + 1]int {
	var counts [Notice + 1]int
	for _, found := range v {
		counts[min(max(found.Severity, Error), Notice)]++
	}
	return counts
}

// omissions are the omissions of a Verdict, in the order they are reported.
type omissions []Omission

func (o omissions) all() iter.Seq[Omission] { return slices.Values(o) }

func (o omissions) copy() []Omission { return slices.Clone(o) }

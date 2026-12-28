package verdict

import (
	"fmt"
	"slices"
)

// Severity is how much a Violation weighs in a Verdict. An error rejects the audit, a warning
// rejects it only when the audit fails on warnings, and a notice never does. The severities go
// from the gravest to the mildest, and the zero Severity is the gravest: a Violation or a threshold
// left unset is an error.
type Severity int

// The severities, from the gravest.
const (
	Error Severity = iota
	Warning
	Notice
)

// names are the severities as a project writes them, from the gravest.
type names [Notice + 1]string

// severityNames names every Severity.
var severityNames = names{Error: "error", Warning: "warning", Notice: "notice"}

// find returns the Severity a name stands for, and whether it stands for any.
func (n names) find(written string) (Severity, bool) {
	found := slices.Index(n[:], written)
	return Severity(max(found, 0)), found >= 0
}

// name returns the name of a Severity.
func (n names) name(severity Severity) string {
	if severity < Error || severity > Notice {
		return fmt.Sprintf("severity(%d)", int(severity))
	}
	return n[severity]
}

// ParseSeverity reads a Severity as a project writes it; any other word is an error that names
// the valid ones.
func ParseSeverity(written string) (Severity, error) {
	severity, known := severityNames.find(written)
	if !known {
		return Error, fmt.Errorf("unknown severity %q (want error, warning or notice)", written)
	}
	return severity, nil
}

// String is the Severity as a project writes it.
func (s Severity) String() string {
	return severityNames.name(s)
}

// reaches reports whether a Violation of this Severity is at least as grave as a threshold.
func (s Severity) reaches(threshold Severity) bool {
	return s <= threshold
}

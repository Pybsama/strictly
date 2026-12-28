package verdict

import (
	"fmt"
	"time"
)

// Summary pronounces the Verdict in one line: approved, rejected or incomplete, how many files
// were inspected, how many violations of each severity were found, and how long the audit took.
func (v Verdict) Summary(elapsed time.Duration) string {
	if v.IsApproved() {
		return fmt.Sprintf("APPROVED: %d artifacts inspected in %s with %s.", v.inspected, elapsed, v.found())
	}
	if v.IsRejected() {
		return fmt.Sprintf("\nREJECTED: %s across %d artifact(s) in %s.%s", v.found(), v.inspected, elapsed, v.omittedNote())
	}
	return fmt.Sprintf("INCOMPLETE: %s across %d artifact(s) in %s.%s", v.found(), v.inspected, elapsed, v.omittedNote())
}

// found says what the audit found: no violation at all, or how many of each severity.
func (v Verdict) found() string {
	if len(v.violations) == 0 {
		return "0 violations"
	}
	counts := v.violations.tally()
	return fmt.Sprintf("%d error(s), %d warning(s), %d notice(s)", counts[Error], counts[Warning], counts[Notice])
}

// omittedNote says how many files could not be inspected, when there is any.
func (v Verdict) omittedNote() string {
	if v.IsComplete() {
		return ""
	}
	return fmt.Sprintf(" %d file(s) could not be inspected.", v.OmissionCount())
}

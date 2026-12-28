package verdict

import (
	"fmt"
	"time"
)

// Summary pronounces the Verdict in one line: approved, rejected or incomplete, how many files
// were inspected, and how long the audit took.
func (v Verdict) Summary(elapsed time.Duration) string {
	if v.IsApproved() {
		return fmt.Sprintf("APPROVED: %d artifacts inspected in %s with 0 violations.", v.inspected, elapsed)
	}
	if v.IsRejected() {
		return fmt.Sprintf("\nREJECTED: %d violation(s) across %d artifact(s) in %s.%s",
			v.ViolationCount(), v.inspected, elapsed, v.omittedNote())
	}
	return fmt.Sprintf("INCOMPLETE: 0 violations across %d artifact(s) in %s.%s", v.inspected, elapsed, v.omittedNote())
}

// omittedNote says how many files could not be inspected, when there is any.
func (v Verdict) omittedNote() string {
	if v.IsComplete() {
		return ""
	}
	return fmt.Sprintf(" %d file(s) could not be inspected.", v.OmissionCount())
}

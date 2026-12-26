package audit_test

import (
	"path/filepath"
	"testing"

	"github.com/djurnel/strictly/governance/compliance/auditing/audit"
)

// Strictly must pass its own axioms: a guardrail that breaks the rules it enforces has no standing.
func TestConduct_StrictlyApprovesItself(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}

	judgment, err := audit.Conduct(audit.Scope{TargetPath: root})
	if err != nil {
		t.Fatalf("auditing Strictly itself: %v", err)
	}
	if judgment.InspectedCount() == 0 {
		t.Fatalf("no artifacts inspected under %s", root)
	}
	for _, omission := range judgment.Omissions() {
		t.Errorf("%s was not inspected: %s", omission.Path, omission.Reason)
	}
	for _, violation := range judgment.Violations() {
		t.Errorf("%s:%d %s: %s", violation.At.Path, violation.At.Line, violation.Axiom, violation.Guidance)
	}
}

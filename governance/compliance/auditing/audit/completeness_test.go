package audit_test

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/djurnel/strictly/governance/axioms/calisthenics/collections"
	"github.com/djurnel/strictly/governance/compliance/auditing/audit"
	"github.com/djurnel/strictly/governance/compliance/auditing/verdict"
)

// judge audits target and fails the test when the audit itself cannot run.
func judge(t *testing.T, root, target string, axioms ...string) verdict.Verdict {
	t.Helper()
	judgment, err := audit.Conduct(audit.Scope{TargetPath: filepath.Join(root, filepath.FromSlash(target)), EnabledAxioms: axioms})
	if err != nil {
		t.Fatalf("unexpected audit error: %v", err)
	}
	return judgment
}

// found renders each violation of an audit as "file:line axiom".
func found(t *testing.T, root, target string, axioms ...string) []string {
	t.Helper()
	violations := judge(t, root, target, axioms...).Violations()
	rendered := make([]string, 0, len(violations))
	for _, v := range violations {
		rel, _ := filepath.Rel(root, v.At.Path)
		rendered = append(rendered, fmt.Sprintf("%s:%d %s", filepath.ToSlash(rel), v.At.Line, v.Axiom))
	}
	return rendered
}

func TestConduct_ReportsFilesThatCouldNotBeInspected(t *testing.T) {
	root := project(t, map[string]string{
		"go.mod":         goMod,
		"cart/cart.go":   cartSource,
		"cart/broken.go": "package cart\n\nfunc Broken( {\n",
		"clean/clean.go": "package clean\n\nfunc Clean() {}\n",
	})
	omitted := func(judgment verdict.Verdict) []string {
		rendered := make([]string, 0, len(judgment.Omissions()))
		for _, omission := range judgment.Omissions() {
			rel, _ := filepath.Rel(root, omission.Path)
			rendered = append(rendered, filepath.ToSlash(rel))
		}
		return rendered
	}

	t.Run("a file that does not parse is an omission, reported once, and is not counted as inspected", func(t *testing.T) {
		judgment := judge(t, root, ".")
		if got := omitted(judgment); fmt.Sprint(got) != "[cart/broken.go]" {
			t.Fatalf("got omissions %v, want [cart/broken.go]", got)
		}
		if judgment.Omissions()[0].Reason == "" {
			t.Error("an omission must say why the file was not inspected")
		}
		if judgment.InspectedCount() != 2 {
			t.Errorf("got %d inspected, want 2", judgment.InspectedCount())
		}
		if judgment.IsComplete() || judgment.IsApproved() || !judgment.IsRejected() {
			t.Errorf("got complete=%v approved=%v rejected=%v, want an incomplete rejection",
				judgment.IsComplete(), judgment.IsApproved(), judgment.IsRejected())
		}
	})

	t.Run("an audit that found nothing but left a file out is not an approval", func(t *testing.T) {
		judgment := judge(t, root, "cart/broken.go")
		if judgment.IsApproved() || judgment.IsRejected() || judgment.InspectedCount() != 0 {
			t.Errorf("got approved=%v rejected=%v inspected=%d, want neither with nothing inspected",
				judgment.IsApproved(), judgment.IsRejected(), judgment.InspectedCount())
		}
	})

	t.Run("a file of the package that is needed to resolve types is an omission too", func(t *testing.T) {
		judgment := judge(t, root, "cart/cart.go")
		if got := omitted(judgment); fmt.Sprint(got) != "[cart/broken.go]" {
			t.Fatalf("got omissions %v, want [cart/broken.go]", got)
		}
	})

	t.Run("a target without the broken file is complete", func(t *testing.T) {
		if judgment := judge(t, root, "clean"); !judgment.IsApproved() {
			t.Errorf("got violations %v and omissions %v, want an approval", judgment.Violations(), judgment.Omissions())
		}
	})
}

func TestConduct_LeavesOutDirectoriesThatHoldNoProjectCode(t *testing.T) {
	broken := "package x\n\nfunc Broken( {\n"
	root := project(t, map[string]string{
		"go.mod":                 goMod,
		"clean/clean.go":         "package clean\n\nfunc Clean() {}\n",
		"clean/testdata/bad.go":  broken,
		"vendor/lib/bad.go":      broken,
		"node_modules/pkg/a.go":  broken,
		".cache/bad.go":          broken,
		"_drafts/bad.go":         broken,
		"clean/fixtures/cart.go": cartSource,
	})

	t.Run("fixtures, vendored trees and hidden directories are not walked", func(t *testing.T) {
		judgment := judge(t, root, ".")
		if !judgment.IsComplete() || judgment.InspectedCount() != 2 {
			t.Errorf("got %d inspected and omissions %v, want 2 inspected and none omitted",
				judgment.InspectedCount(), judgment.Omissions())
		}
	})

	t.Run("a directory given as the target is always walked", func(t *testing.T) {
		if judgment := judge(t, root, "_drafts"); judgment.IsComplete() {
			t.Error("the explicit target must be inspected, and its broken file reported")
		}
	})
}

func TestConduct_RejectsASelectionThatNamesNoAxiom(t *testing.T) {
	root := project(t, map[string]string{"go.mod": goMod, "cart/cart.go": cartSource})

	for _, selected := range []string{"calisthenics/first-class-colections", "demeter/", "nonsense"} {
		_, err := audit.Conduct(audit.Scope{TargetPath: root, EnabledAxioms: []string{collections.Axiom, selected}})
		if err == nil || !strings.Contains(err.Error(), "unknown axiom") {
			t.Errorf("selection %q: got error %v, want an unknown axiom error", selected, err)
		}
	}

	t.Run("a category selects every axiom under it", func(t *testing.T) {
		assertViolations(t, found(t, root, ".", "calisthenics"), "cart/cart.go:11 calisthenics/first-class-collections")
		assertViolations(t, found(t, root, ".", "demeter"))
	})
}

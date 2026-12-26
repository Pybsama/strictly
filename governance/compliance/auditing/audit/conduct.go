// Package audit conducts an Audit: it inspects a target, judges it against the enabled
// axioms and issues the Verdict.
package audit

import (
	"cmp"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/djurnel/strictly/dialects/golang"
	"github.com/djurnel/strictly/governance/compliance/auditing/catalog"
	"github.com/djurnel/strictly/governance/compliance/auditing/charter"
	"github.com/djurnel/strictly/governance/compliance/auditing/verdict"
)

// Scope is what an Audit is asked to judge: a path, and optionally an explicit selection of axioms.
type Scope struct {
	TargetPath    string
	EnabledAxioms Selection
}

// Conduct walks the target scope (file, directory, or repository) and issues a Verdict.
// The Charter found for the target decides which axioms apply and how strictly;
// an explicit axiom selection in the Scope takes precedence over it.
//
// A file that cannot be read or parsed does not stop the audit: it is reported as an Omission,
// and the Verdict is not an approval.
func Conduct(scope Scope) (verdict.Verdict, error) {
	if err := scope.recognize(); err != nil {
		return verdict.Verdict{}, err
	}
	files, err := discoverFiles(scope.TargetPath)
	if err != nil {
		return verdict.Verdict{}, err
	}
	terms, err := charter.Discover(scope.TargetPath)
	if err != nil {
		return verdict.Verdict{}, err
	}
	custody, err := terms.Custody()
	if err != nil {
		return verdict.Verdict{}, err
	}

	axioms := newDocket(scope.enforcing(&terms), custody)
	heard := axioms.inspect(files)
	inspected := heard.sources()

	acrossProject, unread, err := axioms.judgeAcross(inspected, terms.DedicatedTypes())
	if err != nil {
		return verdict.Verdict{}, err
	}
	violations := append(heard.violations(), acrossProject...)
	omissions := append(heard.omissions(), unread...)

	slices.SortFunc(violations, byLocation)
	return verdict.Issue(len(inspected), violations, distinct(omissions)), nil
}

// distinct sorts the omissions by path and keeps one per file: a target file that could not be
// inspected is met again when its package is read to assemble the Project.
func distinct(omissions []verdict.Omission) []verdict.Omission {
	slices.SortStableFunc(omissions, func(a, b verdict.Omission) int {
		return cmp.Compare(absolute(a.Path), absolute(b.Path))
	})
	return slices.CompactFunc(omissions, func(a, b verdict.Omission) bool {
		return absolute(a.Path) == absolute(b.Path)
	})
}

// absolute lets a path written relative to the working directory match the same file found
// through its package directory.
func absolute(path string) string {
	resolved, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	return resolved
}

// discoverFiles lists the Go files under root. Like the Go tool, it leaves out directories that
// hold no code of the project: vendored and generated trees, test fixtures, and any directory
// whose name starts with a dot or an underscore. The root itself is always walked.
func discoverFiles(root string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return enterDirectory(root, path, d.Name())
		}
		if golang.IsSource(d.Name()) {
			files = append(files, path)
		}
		return nil
	})
	return files, err
}

func enterDirectory(root, path, name string) error {
	if path != root && isOutOfScope(name) {
		return filepath.SkipDir
	}
	return nil
}

func isOutOfScope(directory string) bool {
	switch directory {
	case "vendor", "node_modules", "bin", "testdata":
		return true
	}
	return strings.HasPrefix(directory, ".") || strings.HasPrefix(directory, "_")
}

// Selection is an explicit choice of axioms, each named by its id or by a whole category
// (e.g. calisthenics). An empty Selection is no choice: the Charter decides.
type Selection []string

// recognize rejects a selection that names no axiom. A mistyped id would otherwise select
// nothing, and an audit that enforces nothing approves everything.
func (s Selection) recognize() error {
	known := catalog.AvailableAxioms()
	unknown := slices.IndexFunc(s, func(selected string) bool {
		return !slices.Contains(known, selected) && !isCategory(selected)
	})
	if unknown < 0 {
		return nil
	}
	return fmt.Errorf("unknown axiom %q (run `strictly axioms` to list them)", s[unknown])
}

// isCategory reports whether a selection names a whole category of axioms (e.g. calisthenics).
func isCategory(selected string) bool {
	return slices.ContainsFunc(catalog.AvailableAxioms(), func(id string) bool {
		return strings.HasPrefix(id, selected+"/")
	})
}

// selects reports whether the Selection names an axiom, by its id or by its category.
func (s Selection) selects(axiom string) bool {
	category, _, _ := strings.Cut(axiom, "/")
	return slices.Contains(s, axiom) || slices.Contains(s, category)
}

// recognize rejects a Scope whose explicit selection names no axiom.
func (s Scope) recognize() error {
	return s.EnabledAxioms.recognize()
}

// enforcing decides which axioms an audit enforces: the explicit choice when there is one,
// otherwise whatever the Charter keeps enabled.
func (s Scope) enforcing(terms *charter.Charter) func(string) bool {
	if len(s.EnabledAxioms) > 0 {
		return s.EnabledAxioms.selects
	}
	return terms.Enables
}

func byLocation(a, b verdict.Violation) int {
	return cmp.Or(
		cmp.Compare(a.At.Path, b.At.Path),
		cmp.Compare(a.At.Line, b.At.Line),
		cmp.Compare(a.At.Column, b.At.Column),
		cmp.Compare(a.Axiom, b.Axiom),
	)
}

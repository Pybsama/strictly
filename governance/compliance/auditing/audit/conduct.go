// Package audit conducts an Audit: it inspects a target, judges it against the enabled
// axioms and issues the Verdict.
package audit

import (
	"cmp"
	"errors"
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

// Scope is what an Audit is asked to judge: a path, optionally an explicit selection of axioms,
// and optionally only the files that changed since the last commit.
type Scope struct {
	TargetPath    string
	EnabledAxioms Selection
	OnlyAxioms    Selection // When not empty, the audit enforces these axioms and no other
	ChangedOnly   bool
	ChangedLines  bool // With ChangedOnly, keep only the Violations on lines that changed
}

// narrowed keeps the Violations the Scope asks about: all of them, or only the ones on lines
// that changed since the last commit.
func (s Scope) narrowed(found []verdict.Violation) ([]verdict.Violation, error) {
	if !s.ChangedOnly || !s.ChangedLines {
		return found, nil
	}
	differing := changesUnder(s.TargetPath)
	changed, err := differing.touched()
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(found, func(violation verdict.Violation) bool { return !changed.holds(violation) }), nil
}

// files lists what the Scope asks to judge, among the files the audit covers.
func (s Scope) files(covered coverage) ([]string, error) {
	if s.ChangedOnly {
		return covered.changed(s.TargetPath)
	}
	return covered.discover(s.TargetPath)
}

// Conduct walks the target scope (file, directory, or repository) and issues a Verdict.
// The Charter found for the target decides which axioms apply and how strictly;
// an explicit axiom selection in the Scope adds to it.
//
// A file that cannot be read or parsed does not stop the audit: it is reported as an Omission,
// and the Verdict is not an approval.
func Conduct(scope Scope) (verdict.Verdict, error) {
	if err := scope.recognize(); err != nil {
		return verdict.Verdict{}, err
	}
	terms, err := charter.Discover(scope.TargetPath)
	if err != nil {
		return verdict.Verdict{}, err
	}
	covered := coverage{tests: terms.JudgesTests()}
	files, err := scope.files(covered)
	if err != nil {
		return verdict.Verdict{}, err
	}
	custody, err := terms.Custody()
	if err != nil {
		return verdict.Verdict{}, err
	}

	axioms := newDocket(scope.enforcing(&terms), &terms, custody)
	heard := axioms.inspect(files)
	if len(files) > 0 && heard.judgedNothing() {
		return verdict.Verdict{}, fmt.Errorf("nothing to inspect in %s: every Go file found is generated", scope.TargetPath)
	}
	inspected := heard.sources()

	acrossProject, unread, err := axioms.judgeAcross(inspected, terms.DedicatedTypes(), covered)
	if err != nil {
		return verdict.Verdict{}, err
	}
	violations, err := scope.narrowed(append(heard.violations(), acrossProject...))
	if err != nil {
		return verdict.Verdict{}, err
	}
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

// coverage is which files of the project an audit reads: its Go source, and its tests when the
// Charter asks for them.
type coverage struct {
	tests bool
}

// admits reports whether a file name is one the audit reads.
func (c coverage) admits(name string) bool {
	return golang.IsSource(name) || c.tests && golang.IsTest(name)
}

// discover lists the files to judge under root. A target that holds none is an error: an audit
// that judged nothing must not read as an approval of a mistyped path.
func (c coverage) discover(root string) ([]string, error) {
	files, err := c.walk(root)
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("nothing to inspect in %s: %s", root, c.wanted())
	}
	return files, nil
}

// wanted says what the audit looked for, so the reader can tell a wrong path from a path that
// holds only what was left out.
func (c coverage) wanted() string {
	if c.tests {
		return "no Go file found"
	}
	return "no Go file found (test files are left out unless `tests: true` is set in " + charter.FileName + ")"
}

// walk lists the admitted files under root. Like the Go tool, it leaves out directories that
// hold no code of the project: vendored and generated trees, test fixtures, and any directory
// whose name starts with a dot or an underscore. The root itself is always walked.
func (c coverage) walk(root string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return enterDirectory(root, path, d.Name())
		}
		if c.admits(d.Name()) {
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

// Selection is an explicit choice of axioms to add to the ones the Charter enables, each named
// by its id, by a whole category (e.g. calisthenics) or all at once (all).
type Selection []string

// everything is the selection that names every axiom, the opt-in ones included.
const everything = "all"

// recognize rejects a selection that names no axiom. A mistyped id would otherwise add nothing,
// and the audit would run without the axiom its reader asked for.
func (s Selection) recognize() error {
	known := catalog.AvailableAxioms()
	unknown := slices.IndexFunc(s, func(selected string) bool {
		return selected != everything && !slices.Contains(known, selected) && !isCategory(selected)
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

// selects reports whether the Selection names an axiom: by its id, by its category, or by
// naming every axiom.
func (s Selection) selects(axiom string) bool {
	category, _, _ := strings.Cut(axiom, "/")
	return slices.Contains(s, axiom) || slices.Contains(s, category) || slices.Contains(s, everything)
}

// recognize rejects a Scope whose explicit selection names no axiom.
func (s Scope) recognize() error {
	if len(s.EnabledAxioms) > 0 && len(s.OnlyAxioms) > 0 {
		return errors.New("--axioms adds to the configured axioms and --only replaces them: use one of them")
	}
	return errors.Join(s.EnabledAxioms.recognize(), s.OnlyAxioms.recognize())
}

// enforcing decides which axioms an audit enforces: the ones the Charter enables, plus the ones
// the explicit selection adds. A selection never takes an axiom away. An exclusive selection
// (OnlyAxioms) replaces all of that: the audit enforces what it names and nothing else.
func (s Scope) enforcing(terms *charter.Charter) func(string) bool {
	if len(s.OnlyAxioms) > 0 {
		return s.OnlyAxioms.selects
	}
	return func(axiom string) bool {
		return s.EnabledAxioms.selects(axiom) || terms.Enables(axiom)
	}
}

func byLocation(a, b verdict.Violation) int {
	return cmp.Or(
		cmp.Compare(a.At.Path, b.At.Path),
		cmp.Compare(a.At.Line, b.At.Line),
		cmp.Compare(a.At.Column, b.At.Column),
		cmp.Compare(a.Axiom, b.Axiom),
	)
}

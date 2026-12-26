package audit

import (
	"cmp"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/djurnel/strictly/dialects/golang"
	"github.com/djurnel/strictly/governance/axioms/calisthenics/collections"
	"github.com/djurnel/strictly/governance/compliance/auditing/charter"
	"github.com/djurnel/strictly/governance/compliance/auditing/verdict"
)

type Scope struct {
	TargetPath    string
	EnabledAxioms []string
}

// Conduct walks the target scope (file, directory, or repository) and issues a Verdict.
// The Charter found for the target decides which axioms apply and how strictly;
// an explicit axiom selection in the Scope takes precedence over it.
func Conduct(scope Scope) (verdict.Verdict, error) {
	files, err := discoverFiles(scope.TargetPath)
	if err != nil {
		return verdict.Verdict{}, err
	}
	terms, err := charter.Discover(scope.TargetPath)
	if err != nil {
		return verdict.Verdict{}, err
	}
	custody, err := collections.Establish(terms.CollectionLevel(), terms.DedicatedTypes())
	if err != nil {
		return verdict.Verdict{}, err
	}

	axioms := newDocket(selection(scope.EnabledAxioms, terms), custody)
	inspected, violations := axioms.inspect(files)

	acrossProject, err := axioms.judgeAcross(inspected, terms.DedicatedTypes())
	if err != nil {
		return verdict.Verdict{}, err
	}
	violations = append(violations, acrossProject...)

	slices.SortFunc(violations, byLocation)
	return verdict.Issue(len(files), violations), nil
}

func discoverFiles(root string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == "vendor" || name == "node_modules" || name == "bin" {
				return filepath.SkipDir
			}
			return nil
		}
		if golang.IsSource(d.Name()) {
			files = append(files, path)
		}
		return nil
	})
	return files, err
}

// selection decides which axioms an audit enforces: the explicit choice when there is one,
// otherwise whatever the Charter keeps enabled.
func selection(explicit []string, terms charter.Charter) func(string) bool {
	if len(explicit) > 0 {
		return buildFilter(explicit)
	}
	return terms.Enables
}

func buildFilter(selected []string) func(string) bool {
	if len(selected) == 0 {
		return func(string) bool { return true }
	}
	set := make(map[string]bool, len(selected))
	for _, s := range selected {
		set[s] = true
	}
	return func(id string) bool {
		if set[id] {
			return true
		}
		if idx := strings.Index(id, "/"); idx > 0 && set[id[:idx]] {
			return true
		}
		return false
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

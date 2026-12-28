// Package catalog lists the available axioms and serves their specifications,
// read from the embedded knowledge base.
package catalog

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/diurnel/strictly/governance/compliance/auditing/verdict"
	"github.com/diurnel/strictly/knowledge"
)

const specSuffix = ".md"

// AvailableAxioms lists the id of every axiom that has a written specification, in a stable order.
func AvailableAxioms() []string {
	specs, err := fs.Glob(knowledge.Specs, "*/*"+specSuffix)
	if err != nil {
		return nil
	}
	ids := make([]string, 0, len(specs))
	for _, spec := range specs {
		ids = append(ids, strings.TrimSuffix(spec, specSuffix))
	}
	return ids
}

// Knows reports whether an axiom id has a written specification.
func Knows(axiomID string) bool {
	_, err := fs.Stat(knowledge.Specs, axiomID+specSuffix)
	return err == nil
}

// optInMarker is the frontmatter line of a specification whose axiom a project must switch on.
const optInMarker = "\ndefault_enabled: false\n"

// IsOptIn reports whether an axiom stays off until a project enables it.
func IsOptIn(axiomID string) bool {
	doc, err := fs.ReadFile(knowledge.Specs, axiomID+specSuffix)
	if err != nil {
		return false
	}
	return strings.Contains(frontmatterOf(string(doc))+"\n", optInMarker)
}

// frontmatterOf returns the frontmatter of a specification: what lies between its two `---` lines.
func frontmatterOf(doc string) string {
	frontmatter, _, _ := strings.Cut(strings.TrimPrefix(doc, "---"), "\n---")
	return frontmatter
}

// severityKey opens the frontmatter line that holds the default severity of an axiom.
const severityKey = "\ndefault_severity:"

// DefaultSeverity returns the severity an axiom has until a project sets another: the
// default_severity of its specification.
func DefaultSeverity(axiomID string) (verdict.Severity, error) {
	doc, err := fs.ReadFile(knowledge.Specs, axiomID+specSuffix)
	if err != nil {
		return verdict.Error, fmt.Errorf("unknown axiom %q", axiomID)
	}
	severity, err := severityDeclaredIn(string(doc))
	if err != nil {
		return severity, fmt.Errorf("specification of %s: %w", axiomID, err)
	}
	return severity, nil
}

// severityDeclaredIn reads the default_severity a specification declares in its frontmatter,
// leaving out a trailing comment. Without a valid one, it returns the gravest severity and the error.
func severityDeclaredIn(doc string) (verdict.Severity, error) {
	_, line, declared := strings.Cut(frontmatterOf(doc), severityKey)
	if !declared {
		return verdict.Error, errors.New("no default_severity in the frontmatter")
	}
	line, _, _ = strings.Cut(line, "\n")
	written, _, _ := strings.Cut(line, "#")
	return verdict.ParseSeverity(strings.TrimSpace(written))
}

// Explain returns the written specification of an axiom.
func Explain(axiomID string) (string, error) {
	doc, err := fs.ReadFile(knowledge.Specs, axiomID+specSuffix)
	if err != nil {
		return "", fmt.Errorf("unknown axiom %q", axiomID)
	}
	return string(doc), nil
}

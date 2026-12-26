// Package catalog lists the available axioms and serves their specifications,
// read from the embedded knowledge base.
package catalog

import (
	"fmt"
	"io/fs"
	"strings"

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
	frontmatter, _, _ := strings.Cut(strings.TrimPrefix(string(doc), "---"), "\n---")
	return strings.Contains(frontmatter+"\n", optInMarker)
}

// Explain returns the written specification of an axiom.
func Explain(axiomID string) (string, error) {
	doc, err := fs.ReadFile(knowledge.Specs, axiomID+specSuffix)
	if err != nil {
		return "", fmt.Errorf("unknown axiom %q", axiomID)
	}
	return string(doc), nil
}

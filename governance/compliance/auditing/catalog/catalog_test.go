package catalog_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/diurnel/strictly/governance/axioms/calisthenics/branching"
	"github.com/diurnel/strictly/governance/axioms/calisthenics/collections"
	"github.com/diurnel/strictly/governance/axioms/calisthenics/encapsulation"
	"github.com/diurnel/strictly/governance/axioms/calisthenics/indentation"
	"github.com/diurnel/strictly/governance/axioms/calisthenics/naming"
	"github.com/diurnel/strictly/governance/axioms/calisthenics/primitives"
	"github.com/diurnel/strictly/governance/axioms/calisthenics/size"
	"github.com/diurnel/strictly/governance/axioms/calisthenics/state"
	"github.com/diurnel/strictly/governance/axioms/demeter/trust"
	"github.com/diurnel/strictly/governance/compliance/auditing/catalog"
)

func TestCatalog_MatchesImplementedAxioms(t *testing.T) {
	implemented := []string{
		branching.Axiom, collections.Axiom, encapsulation.Axiom, indentation.Axiom, naming.Axiom,
		primitives.Axiom, size.Axiom, state.Axiom, trust.Axiom,
	}
	slices.Sort(implemented)

	available := catalog.AvailableAxioms()
	if !slices.Equal(available, implemented) {
		t.Fatalf("specifications and implemented axioms differ:\n specs: %v\n axioms: %v", available, implemented)
	}
}

func TestCatalog_ExplainReturnsTheSpecOfTheAxiom(t *testing.T) {
	for _, id := range catalog.AvailableAxioms() {
		doc, err := catalog.Explain(id)
		if err != nil {
			t.Fatalf("explain %s: %v", id, err)
		}
		if !strings.Contains(doc, "\nid: "+id+"\n") {
			t.Errorf("the specification stored for %s declares another id", id)
		}
		if !catalog.Knows(id) {
			t.Errorf("expected the catalog to know %s", id)
		}
	}
}

func TestCatalog_RejectsUnknownAxiom(t *testing.T) {
	if _, err := catalog.Explain("calisthenics/does-not-exist"); err == nil {
		t.Fatal("expected an error for an unknown axiom")
	}
	if catalog.Knows("../go") || catalog.Knows("") {
		t.Error("only axiom ids may be known")
	}
}

func TestCatalog_KnowsWhichAxiomsAreOptIn(t *testing.T) {
	for _, id := range []string{encapsulation.Axiom, naming.Axiom, primitives.Axiom, size.Axiom, state.Axiom} {
		if !catalog.IsOptIn(id) {
			t.Errorf("expected %s to be opt-in", id)
		}
	}
	for _, id := range []string{branching.Axiom, collections.Axiom, indentation.Axiom, trust.Axiom, "calisthenics/does-not-exist"} {
		if catalog.IsOptIn(id) {
			t.Errorf("expected %s to be enabled by default", id)
		}
	}
}

func TestCatalog_EverySpecDeclaresAValidDefaultSeverity(t *testing.T) {
	for _, id := range catalog.AvailableAxioms() {
		if _, err := catalog.DefaultSeverity(id); err != nil {
			t.Errorf("%s: %v", id, err)
		}
	}
	if _, err := catalog.DefaultSeverity("calisthenics/does-not-exist"); err == nil {
		t.Error("expected an error for an unknown axiom")
	}
}

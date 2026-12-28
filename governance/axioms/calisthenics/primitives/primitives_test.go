package primitives_test

import (
	"testing"

	"github.com/diurnel/strictly/governance/axioms/calisthenics/primitives"
	"github.com/diurnel/strictly/governance/inspection/anatomy/artifact"
)

func TestDetect(t *testing.T) {
	target := &artifact.Artifact{
		Contents: artifact.Contents{
			Types: artifact.Types{
				{
					Name:       "Order",
					IsExported: true,
					Definition: artifact.Definition{Fields: artifact.Fields{
						{Name: "Total", Kind: artifact.FieldExported, Primitive: "int"},
						{Name: "Buyer", Kind: artifact.FieldExported},
						{Name: "note", Primitive: "string"},
					}},
				},
				{Name: "ledger", Definition: artifact.Definition{Fields: artifact.Fields{{Name: "Total", Kind: artifact.FieldExported, Primitive: "int"}}}},
			},
			Behaviors: artifact.Behaviors{
				{Name: "Pay", Signature: artifact.Signature{IsExported: true, Inputs: artifact.Inputs{{Name: "amount", Primitive: "int"}, {Name: "to"}}}},
				{Name: "pay", Signature: artifact.Signature{Inputs: artifact.Inputs{{Name: "amount", Primitive: "int"}}}},
			},
		},
	}
	found := primitives.Detect(target)
	want := []string{
		"primitive 'int' exposed by field 'Order.Total'; wrap it in a type that names the concept",
		"primitive 'int' exposed by parameter 'amount' of 'Pay'; wrap it in a type that names the concept",
	}
	if len(found) != len(want) {
		t.Fatalf("got %+v, want %d breaches", found, len(want))
	}
	for i, breach := range found {
		if breach.Guidance() != want[i] {
			t.Errorf("breach %d: got %q, want %q", i, breach.Guidance(), want[i])
		}
	}
	if primitives.Detect(nil) != nil {
		t.Error("a nil artifact has no breach")
	}
}

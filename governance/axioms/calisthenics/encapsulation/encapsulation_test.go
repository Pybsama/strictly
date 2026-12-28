package encapsulation_test

import (
	"strings"
	"testing"

	"github.com/diurnel/strictly/governance/axioms/calisthenics/encapsulation"
	"github.com/diurnel/strictly/governance/inspection/anatomy/artifact"
)

func TestDetect(t *testing.T) {
	target := &artifact.Artifact{
		Package: "example.com/shop",
		Contents: artifact.Contents{
			Types: artifact.Types{{Name: "Cart", Definition: artifact.Definition{Fields: artifact.Fields{{Name: "owner"}}}}},
			Behaviors: artifact.Behaviors{
				{Name: "Owner", Signature: artifact.Signature{Receiver: artifact.Receiver{Type: "Cart"}}, Body: artifact.Body{Accessor: artifact.Accessor{Kind: artifact.AccessorGetter, Field: "owner"}}},
				{Name: "SetOwner", Signature: artifact.Signature{Receiver: artifact.Receiver{Type: "Cart"}}, Body: artifact.Body{Accessor: artifact.Accessor{Kind: artifact.AccessorSetter, Field: "owner"}}},
				{Name: "Method", Signature: artifact.Signature{Receiver: artifact.Receiver{Type: "Cart"}}, Body: artifact.Body{Accessor: artifact.Accessor{Kind: artifact.AccessorGetter, Field: "Total"}}},
				{Name: "Total", Signature: artifact.Signature{Receiver: artifact.Receiver{Type: "Cart"}}},
			},
		},
	}
	found := encapsulation.Detect(nil, target)
	if len(found) != 2 {
		t.Fatalf("got %+v, want the getter and the setter of a declared field", found)
	}
	if !strings.HasPrefix(found[0].Guidance(), "getter 'Cart.Owner' only returns field 'owner'") {
		t.Errorf("got %q", found[0].Guidance())
	}
	if !strings.HasPrefix(found[1].Guidance(), "setter 'Cart.SetOwner' only stores field 'owner'") {
		t.Errorf("got %q", found[1].Guidance())
	}
	if encapsulation.Detect(nil, nil) != nil {
		t.Error("a nil artifact has no breach")
	}
}

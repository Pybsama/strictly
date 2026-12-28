package size_test

import (
	"testing"

	"github.com/diurnel/strictly/governance/axioms/calisthenics/size"
	"github.com/diurnel/strictly/governance/inspection/anatomy/artifact"
)

func fileOf(path string, behaviors ...artifact.Behavior) *artifact.Artifact {
	return &artifact.Artifact{Path: path, Package: "example.com/shop", PackageName: "shop", Contents: artifact.Contents{Behaviors: behaviors}}
}

func TestDetect(t *testing.T) {
	cart := fileOf("shop/cart.go", artifact.Behavior{Name: "Add", Signature: artifact.Signature{Receiver: artifact.Receiver{Type: "Cart"}}, Body: artifact.Body{Lines: 30}})
	cart.Contents.Types = artifact.Types{{Name: "Cart", LineCount: 5}, {Name: "Item", LineCount: 4}}
	more := fileOf("shop/more.go",
		artifact.Behavior{Name: "Total", Signature: artifact.Signature{Receiver: artifact.Receiver{Type: "Cart"}}, Body: artifact.Body{Lines: 20}},
		artifact.Behavior{Name: "Helper", Body: artifact.Body{Lines: 400}},
	)
	test := fileOf("shop/cart_test.go", artifact.Behavior{Name: "Fake", Signature: artifact.Signature{Receiver: artifact.Receiver{Type: "Cart"}}, Body: artifact.Body{Lines: 90}})
	test.Role.Test = true
	project := artifact.Assemble([]*artifact.Artifact{cart, more, test})

	found := size.Detect(size.Allow(0, 0), project, cart)
	if len(found) != 1 || found[0].Guidance() != "type 'Cart' with its methods has 55 lines (max 50); split it along its responsibilities" {
		t.Errorf("default limits: got %+v, want only the type Cart", found)
	}

	found = size.Detect(size.Allow(100, 1), project, cart)
	if len(found) != 1 || found[0].Guidance() != "package 'shop' has 2 files (max 1); split it along its responsibilities" {
		t.Errorf("one file per package: got %+v, want the package, reported in its first file", found)
	}
	if found := size.Detect(size.Allow(100, 1), project, more); len(found) != 0 {
		t.Errorf("the package is reported once, got %+v in its second file", found)
	}
	if size.Detect(size.Allow(0, 0), nil, nil) != nil {
		t.Error("a nil artifact has no breach")
	}
}

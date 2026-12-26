package indentation_test

import (
	"testing"

	"github.com/djurnel/strictly/governance/axioms/calisthenics/indentation"
	"github.com/djurnel/strictly/governance/inspection/anatomy/artifact"
)

func TestDetect(t *testing.T) {
	ceiling := indentation.Enforce(1)

	t.Run("compliant: single level of indentation", func(t *testing.T) {
		target := &artifact.Artifact{
			Behaviors: []artifact.Behavior{
				{
					Name: "ShipIfPaid",
					Blocks: []artifact.Block{
						{Kind: artifact.BlockIf, At: artifact.Location{Path: "order.go", Line: 10}},
					},
				},
			},
		}

		if got := indentation.Detect(ceiling, target); len(got) != 0 {
			t.Fatalf("expected 0 breaches, got %d", len(got))
		}
	})

	t.Run("violation: nested if inside loop (depth 2 > 1)", func(t *testing.T) {
		target := &artifact.Artifact{
			Behaviors: []artifact.Behavior{
				{
					Name: "ProcessOrders",
					Blocks: []artifact.Block{
						{
							Kind: artifact.BlockLoop,
							At:   artifact.Location{Path: "order.go", Line: 15},
							Children: []artifact.Block{
								{Kind: artifact.BlockIf, At: artifact.Location{Path: "order.go", Line: 16}},
							},
						},
					},
				},
			},
		}

		got := indentation.Detect(ceiling, target)
		if len(got) != 1 {
			t.Fatalf("expected 1 breach, got %d", len(got))
		}
		if got[0].At.Line != 16 {
			t.Errorf("expected breach at line 16, got %d", got[0].At.Line)
		}
	})
}

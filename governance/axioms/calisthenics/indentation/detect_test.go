package indentation_test

import (
	"testing"

	"github.com/diurnel/strictly/governance/axioms/calisthenics/indentation"
	"github.com/diurnel/strictly/governance/inspection/anatomy/artifact"
)

func TestDetect(t *testing.T) {
	ceiling := indentation.Enforce(1)

	t.Run("compliant: single level of indentation", func(t *testing.T) {
		target := &artifact.Artifact{
			Contents: artifact.Contents{Behaviors: []artifact.Behavior{
				{
					Name: "ShipIfPaid",
					Body: artifact.Body{Blocks: []artifact.Block{
						{Kind: artifact.BlockIf, At: artifact.Location{Path: "order.go", Line: 10}},
					}},
				},
			}},
		}

		if got := indentation.Detect(ceiling, target); len(got) != 0 {
			t.Fatalf("expected 0 breaches, got %d", len(got))
		}
	})

	t.Run("violation: nested if inside loop (depth 2 > 1)", func(t *testing.T) {
		target := &artifact.Artifact{
			Contents: artifact.Contents{Behaviors: []artifact.Behavior{
				{
					Name: "ProcessOrders",
					Body: artifact.Body{Blocks: []artifact.Block{
						{
							Kind: artifact.BlockLoop,
							At:   artifact.Location{Path: "order.go", Line: 15},
							Children: []artifact.Block{
								{Kind: artifact.BlockIf, At: artifact.Location{Path: "order.go", Line: 16}},
							},
						},
					}},
				},
			}},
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

func TestDetect_ElseBranchesStayAtTheLevelOfTheirIf(t *testing.T) {
	// if a {} else if b {} else { for {} }
	lastElse := artifact.Block{
		Kind:     artifact.BlockIf,
		Children: []artifact.Block{{Kind: artifact.BlockLoop, At: artifact.Location{Line: 6}}},
	}
	chained := artifact.Block{Kind: artifact.BlockIf, At: artifact.Location{Line: 4}, ElseBranch: &lastElse}
	chain := artifact.Block{Kind: artifact.BlockIf, At: artifact.Location{Line: 2}, ElseBranch: &chained}

	t.Run("a chain at the top of a behavior may nest one block in any branch", func(t *testing.T) {
		target := &artifact.Artifact{Contents: artifact.Contents{Behaviors: []artifact.Behavior{{Name: "Pick", Body: artifact.Body{Blocks: []artifact.Block{chain}}}}}}
		got := indentation.Detect(indentation.Enforce(2), target)
		if len(got) != 0 {
			t.Fatalf("got %+v, want no breach", got)
		}
	})

	t.Run("a block nested in the last else of a chain is one level deeper", func(t *testing.T) {
		target := &artifact.Artifact{Contents: artifact.Contents{Behaviors: []artifact.Behavior{{Name: "Pick", Body: artifact.Body{Blocks: []artifact.Block{chain}}}}}}
		got := indentation.Detect(indentation.Enforce(1), target)
		if len(got) != 1 || got[0].At.Line != 6 {
			t.Fatalf("got %+v, want 1 breach at line 6", got)
		}
	})

	t.Run("a chain that is itself too deep is reported once", func(t *testing.T) {
		loop := artifact.Block{Kind: artifact.BlockLoop, At: artifact.Location{Line: 1}, Children: []artifact.Block{chain}}
		target := &artifact.Artifact{Contents: artifact.Contents{Behaviors: []artifact.Behavior{{Name: "Pick", Body: artifact.Body{Blocks: []artifact.Block{loop}}}}}}
		got := indentation.Detect(indentation.Enforce(1), target)
		if len(got) != 1 || got[0].At.Line != 2 {
			t.Fatalf("got %+v, want 1 breach at line 2", got)
		}
	})
}

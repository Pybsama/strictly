package audit_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/diurnel/strictly/governance/axioms/calisthenics/state"
	"github.com/diurnel/strictly/governance/compliance/auditing/audit"
)

// The worked example of calisthenics/max-instance-variables, cited by its specification: a
// Brazilian address as a flat record, grouped for a limit of five fields and for a limit of two,
// each with and without coordinates.
const addressExample = "testdata/address"

// crowdedTypes audits one version of the address example under max_fields and lists the types
// that hold more fields than that.
func crowdedTypes(t *testing.T, version string, maxFields int) []string {
	t.Helper()
	source, err := os.ReadFile(filepath.Join(addressExample, version, "address.go"))
	if err != nil {
		t.Fatal(err)
	}
	root := project(t, map[string]string{
		"go.mod":             goMod,
		"address/address.go": string(source),
		".strictly.yaml": fmt.Sprintf("axioms:\n  %s:\n    enabled: true\n    max_fields: %d\n",
			state.Axiom, maxFields),
	})
	judgment, err := audit.Conduct(audit.Scope{TargetPath: root})
	if err != nil {
		t.Fatalf("unexpected audit error: %v", err)
	}
	var crowded []string
	for found := range judgment.AllViolations() {
		if found.Axiom != state.Axiom {
			continue
		}
		_, rest, _ := strings.Cut(found.Guidance, "'")
		name, _, _ := strings.Cut(rest, "'")
		crowded = append(crowded, name)
	}
	return crowded
}

func TestConduct_TheAddressExampleOfMaxInstanceVariables(t *testing.T) {
	cases := []struct {
		version   string
		maxFields int
		crowded   []string
	}{
		{"flat", 5, []string{"Address"}},
		{"flat", 2, []string{"Address"}},
		{"flatmap", 5, []string{"Address"}},
		{"flatmap", 2, []string{"Address"}},
		{"five", 5, nil},
		{"five", 2, []string{"Address", "Premises", "Locality"}},
		{"fivemap", 5, nil},
		{"fivemap", 2, []string{"Address", "Premises", "Locality", "Point"}},
		{"two", 2, nil},
		{"twomap", 2, nil},
	}
	for _, c := range cases {
		t.Run(fmt.Sprintf("%s under max_fields %d", c.version, c.maxFields), func(t *testing.T) {
			if got := crowdedTypes(t, c.version, c.maxFields); !slices.Equal(got, c.crowded) {
				t.Errorf("got crowded types %v, want %v", got, c.crowded)
			}
		})
	}
}

// TestTheAddressExample_EveryGroupTakesADecision holds the grouped versions of the example to the
// criterion of the specification: a type that takes no decision is a folder, not a concept, so
// every struct declares at least one method.
func TestTheAddressExample_EveryGroupTakesADecision(t *testing.T) {
	for _, version := range []string{"five", "fivemap", "two", "twomap"} {
		t.Run(version, func(t *testing.T) {
			structs, receivers := declarations(t, filepath.Join(addressExample, version, "address.go"))
			for _, name := range structs {
				if !slices.Contains(receivers, name) {
					t.Errorf("struct %s declares no method: it is a folder, not a concept", name)
				}
			}
		})
	}
}

// declarations lists the structs a Go file declares and the receiver types of its methods.
func declarations(t *testing.T, path string) (structs, receivers []string) {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	ast.Inspect(file, func(node ast.Node) bool {
		switch declared := node.(type) {
		case *ast.TypeSpec:
			if _, isStruct := declared.Type.(*ast.StructType); isStruct {
				structs = append(structs, declared.Name.Name)
			}
		case *ast.FuncDecl:
			if declared.Recv != nil {
				receivers = append(receivers, receiverName(declared.Recv.List[0].Type))
			}
		}
		return true
	})
	if len(structs) == 0 {
		t.Fatalf("%s declares no struct", path)
	}
	return structs, receivers
}

// receiverName names the type of a receiver, through a pointer if there is one.
func receiverName(receiver ast.Expr) string {
	if pointer, isPointer := receiver.(*ast.StarExpr); isPointer {
		receiver = pointer.X
	}
	if ident, isIdent := receiver.(*ast.Ident); isIdent {
		return ident.Name
	}
	return ""
}

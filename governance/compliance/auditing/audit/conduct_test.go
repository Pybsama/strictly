package audit_test

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/diurnel/strictly/governance/axioms/calisthenics/collections"
	"github.com/diurnel/strictly/governance/axioms/demeter/trust"
	"github.com/diurnel/strictly/governance/compliance/auditing/audit"
)

const goMod = "module example.com/shop\n\ngo 1.27\n"

// The cart package keeps a direct collection next to another field and handles it itself.
const cartSource = `package cart

type Item struct{ Price int }

type Cart struct {
	Owner string
	Items []Item
}

func (c *Cart) Add(item Item) {
	c.Items = append(c.Items, item)
}
`

// The checkout package walks the cart's collection from another package.
const checkoutSource = `package checkout

import "example.com/shop/cart"

func Total(c *cart.Cart) int {
	total := 0
	for _, item := range c.Items {
		total += item.Price
	}
	return total
}
`

// The ledger package follows the axiom: the collection has a type of its own.
const ledgerSource = `package ledger

type Entries []int

func (e Entries) With(amount int) Entries { return append(e, amount) }

type Ledger struct {
	name    string
	entries Entries
}

func (l *Ledger) Record(amount int) { l.entries = l.entries.With(amount) }
`

func project(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// conduct audits target for the collections axiom only and renders each violation as "file:line guidance".
func conduct(t *testing.T, root, target string, axioms ...string) []string {
	t.Helper()
	judgment, err := audit.Conduct(audit.Scope{TargetPath: filepath.Join(root, filepath.FromSlash(target)), Axioms: audit.Axioms{Enabled: axioms}})
	if err != nil {
		t.Fatalf("unexpected audit error: %v", err)
	}
	var rendered []string
	for _, v := range judgment.Violations() {
		if v.Axiom != collections.Axiom {
			continue
		}
		rel, _ := filepath.Rel(root, v.At.Path)
		rendered = append(rendered, fmt.Sprintf("%s:%d %s", filepath.ToSlash(rel), v.At.Line, v.Guidance))
	}
	return rendered
}

func assertViolations(t *testing.T, got []string, want ...string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d violation(s), want %d:\n%s", len(got), len(want), strings.Join(got, "\n"))
	}
	for i, prefix := range want {
		if !strings.HasPrefix(got[i], prefix) {
			t.Errorf("violation %d:\n got  %s\n want prefix %s", i, got[i], prefix)
		}
	}
}

func TestConduct_FirstClassCollections(t *testing.T) {
	shop := map[string]string{
		"go.mod":               goMod,
		"cart/cart.go":         cartSource,
		"checkout/checkout.go": checkoutSource,
		"ledger/ledger.go":     ledgerSource,
	}
	with := func(config string) map[string]string {
		files := map[string]string{".strictly.yaml": config}
		maps.Copy(files, shop)
		return files
	}

	t.Run("default level flags handling outside a first-class collection", func(t *testing.T) {
		got := conduct(t, project(t, shop), ".")
		assertViolations(t, got,
			"cart/cart.go:11 collection 'Cart.Items' is mutated in 'Add' outside a First-Class Collection",
			"checkout/checkout.go:7 collection 'Cart.Items' is iterated in 'Total' outside a First-Class Collection",
		)
	})

	t.Run("types declared outside the audit target are resolved through the project", func(t *testing.T) {
		got := conduct(t, project(t, shop), "checkout")
		assertViolations(t, got, "checkout/checkout.go:7 collection 'Cart.Items' is iterated in 'Total'")
	})

	t.Run("types declared in another file of the package are resolved for a single-file target", func(t *testing.T) {
		files := map[string]string{
			"go.mod":        goMod,
			"cart/types.go": "package cart\n\ntype Cart struct {\n\tOwner string\n\tItems []int\n}\n",
			"cart/add.go":   "package cart\n\nfunc (c *Cart) Add(n int) {\n\tc.Items = append(c.Items, n)\n}\n",
		}
		got := conduct(t, project(t, files), "cart/add.go")
		assertViolations(t, got, "cart/add.go:4 collection 'Cart.Items' is mutated in 'Add'")
	})

	t.Run("restrictive level also requires direct collections to be isolated", func(t *testing.T) {
		config := "axioms:\n  calisthenics/first-class-collections:\n    level: restrictive\n"
		got := conduct(t, project(t, with(config)), ".")
		assertViolations(t, got,
			"cart/cart.go:7 collection 'Cart.Items' shares its struct with 1 other field(s)",
			"cart/cart.go:11 collection 'Cart.Items' is mutated in 'Add'",
			"checkout/checkout.go:7 collection 'Cart.Items' is iterated in 'Total'",
		)
	})

	t.Run("a configured dedicated struct may handle its own collection", func(t *testing.T) {
		config := "axioms:\n  calisthenics/first-class-collections:\n    dedicated:\n      - example.com/shop/cart.Cart\n"
		got := conduct(t, project(t, with(config)), ".")
		assertViolations(t, got, "checkout/checkout.go:7 collection 'Cart.Items' is iterated in 'Total' outside its dedicated type 'Cart'")
	})

	t.Run("a configured dedicated struct outside the audit target is still found", func(t *testing.T) {
		config := "axioms:\n  calisthenics/first-class-collections:\n    dedicated:\n      - example.com/shop/cart.Cart\n"
		got := conduct(t, project(t, with(config)), "ledger")
		assertViolations(t, got)
	})

	t.Run("an axiom disabled in the configuration is skipped unless selected explicitly", func(t *testing.T) {
		config := "axioms:\n  calisthenics/first-class-collections:\n    enabled: false\n"
		root := project(t, with(config))
		assertViolations(t, conduct(t, root, "."))
		if got := conduct(t, root, ".", collections.Axiom); len(got) != 2 {
			t.Errorf("explicit selection must re-enable the axiom, got %d violation(s)", len(got))
		}
	})

	t.Run("violations come out in a stable order", func(t *testing.T) {
		root := project(t, shop)
		first := strings.Join(conduct(t, root, "."), "\n")
		for range 5 {
			if again := strings.Join(conduct(t, root, "."), "\n"); again != first {
				t.Fatalf("order changed between runs:\n%s\n---\n%s", first, again)
			}
		}
	})
}

func TestConduct_RejectsInvalidConfiguration(t *testing.T) {
	tests := []struct {
		name   string
		config string
		want   string
	}{
		{
			name:   "unknown level",
			config: "axioms:\n  calisthenics/first-class-collections:\n    level: strict\n",
			want:   `unknown level "strict"`,
		},
		{
			name:   "dedicated type that does not exist in the project",
			config: "axioms:\n  calisthenics/first-class-collections:\n    dedicated:\n      - example.com/shop/cart.Basket\n",
			want:   `dedicated type "example.com/shop/cart.Basket"`,
		},
		{
			name:   "dedicated type in an external library",
			config: "axioms:\n  calisthenics/first-class-collections:\n    dedicated:\n      - example.com/elsewhere/cart.Cart\n",
			want:   "does not exist in the project",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := project(t, map[string]string{"go.mod": goMod, "cart/cart.go": cartSource, ".strictly.yaml": tt.config})
			_, err := audit.Conduct(audit.Scope{TargetPath: root})
			if err == nil {
				t.Fatal("expected the audit to reject the configuration")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error %q does not mention %q", err, tt.want)
			}
		})
	}
}

func TestConduct_TrainWreckKnowsFieldsOfTypesDeclaredInAnotherFile(t *testing.T) {
	root := project(t, map[string]string{
		"go.mod": goMod,
		"ledger/ledger.go": `package ledger

type Ledger struct {
	entries book
}

type book struct{}

func (b *book) add(line string) bool { return true }
func (b *book) has(line string) bool { return true }
func (b *book) pocket() *book        { return b }

func (l *Ledger) Has(line string) bool {
	return l.entries.has(line)
}
`,
		"ledger/post.go": `package ledger

func (l *Ledger) Post(line string) bool {
	return l.entries.add(line)
}
`,
		"ledger/deep.go": `package ledger

func (l *Ledger) Deep(line string) bool {
	return l.entries.pocket().add(line)
}
`,
	})

	audited := func(target string) []string {
		judgment, err := audit.Conduct(audit.Scope{TargetPath: filepath.Join(root, filepath.FromSlash(target)), Axioms: audit.Axioms{Enabled: []string{trust.Axiom}}})
		if err != nil {
			t.Fatalf("unexpected audit error: %v", err)
		}
		rendered := make([]string, 0, len(judgment.Violations()))
		for _, v := range judgment.Violations() {
			rendered = append(rendered, fmt.Sprintf("%s:%d %s", filepath.Base(v.At.Path), v.At.Line, v.Guidance))
		}
		return rendered
	}

	t.Run("only the chain that reaches past the owned field is rejected", func(t *testing.T) {
		assertViolations(t, audited("ledger"), "deep.go:4 don't hand your wallet to strangers: 'l.entries.pocket.add' reaches 2 hops deep")
	})

	t.Run("a single-file target still finds the owner type in its package", func(t *testing.T) {
		assertViolations(t, audited("ledger/post.go"))
	})
}

package charter_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/diurnel/strictly/governance/compliance/auditing/charter"
	"github.com/diurnel/strictly/governance/inspection/anatomy/artifact"
)

func TestParse_ReadsTheTermsOfEachAxiom(t *testing.T) {
	terms, err := charter.Parse([]byte(`
axioms:
  calisthenics/first-class-collections:
    enabled: true
    level: restrictive
    dedicated:
      - github.com/acme/shop/cart.Cart
      - gopkg.in/acme.v2/cart.Lines
  calisthenics/no-else:
    enabled: false
  demeter/train-wreck:
`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !terms.Enables("calisthenics/first-class-collections") || !terms.Enables("demeter/train-wreck") {
		t.Error("axioms without 'enabled: false' must stay enabled")
	}
	if terms.Enables("calisthenics/no-else") {
		t.Error("expected calisthenics/no-else to be disabled")
	}
	if terms.CollectionLevel() != "restrictive" {
		t.Errorf("got level %q, want restrictive", terms.CollectionLevel())
	}
	want := []artifact.Identity{
		{Package: "github.com/acme/shop/cart", Name: "Cart"},
		{Package: "gopkg.in/acme.v2/cart", Name: "Lines"},
	}
	got := terms.DedicatedTypes()
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("got dedicated types %v, want %v", got, want)
	}
}

func TestParse_ReadsWhetherTestsAreJudged(t *testing.T) {
	for raw, want := range map[string]bool{"": false, "tests: false\n": false, "tests: true\n": true} {
		terms, err := charter.Parse([]byte(raw))
		if err != nil {
			t.Fatalf("%q: unexpected error: %v", raw, err)
		}
		if terms.JudgesTests() != want {
			t.Errorf("%q: got tests judged %v, want %v", raw, terms.JudgesTests(), want)
		}
	}
}

func TestParse_DefaultsWhenEmpty(t *testing.T) {
	for _, raw := range []string{"", "# only a comment\n", "axioms:\n"} {
		terms, err := charter.Parse([]byte(raw))
		if err != nil {
			t.Fatalf("%q: unexpected error: %v", raw, err)
		}
		if !terms.Enables("calisthenics/no-else") || terms.CollectionLevel() != "" || len(terms.DedicatedTypes()) != 0 {
			t.Errorf("%q: expected the built-in defaults, got %+v", raw, terms)
		}
	}
}

func TestParse_RejectsWhatItDoesNotUnderstand(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{"unknown top-level key", "rules: {}\n", "rules"},
		{"unknown axiom", "axioms:\n  calisthenics/no-goto:\n    enabled: true\n", `unknown axiom "calisthenics/no-goto"`},
		{"unknown level", "axioms:\n  calisthenics/first-class-collections:\n    level: strict\n", `unknown level "strict"`},
		{"unknown axiom parameter", "axioms:\n  calisthenics/no-else:\n    level: restrictive\n", "level"},
		{"dedicated type without a type name", "axioms:\n  calisthenics/first-class-collections:\n    dedicated: [github.com/acme/shop/cart]\n", "<import path>.<TypeName>"},
		{"dedicated type without a package", "axioms:\n  calisthenics/first-class-collections:\n    dedicated: [.Cart]\n", "<import path>.<TypeName>"},
		{"max_depth that allows nothing", "axioms:\n  demeter/train-wreck:\n    max_depth: 0\n", "max_depth must be at least 1"},
		{"max_depth on an axiom that has no depth", "axioms:\n  calisthenics/no-else:\n    max_depth: 2\n", "max_depth"},
		{"tests that is not a boolean", "tests: sometimes\n", "sometimes"},
		{"malformed yaml", "axioms: [\n", "yaml"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := charter.Parse([]byte(tt.raw))
			if err == nil {
				t.Fatal("expected an error")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error %q does not mention %q", err, tt.want)
			}
		})
	}
}

func TestDiscover(t *testing.T) {
	disabled := "axioms:\n  calisthenics/no-else:\n    enabled: false\n"

	t.Run("reads the file at the root of the Git repository", func(t *testing.T) {
		root := t.TempDir()
		nested := filepath.Join(root, "internal", "cart")
		mustMkdir(t, filepath.Join(root, ".git"))
		mustMkdir(t, nested)
		mustWrite(t, filepath.Join(root, charter.FileName), disabled)
		mustWrite(t, filepath.Join(nested, "cart.go"), "package cart\n")

		for _, target := range []string{root, nested, filepath.Join(nested, "cart.go")} {
			terms, err := charter.Discover(target)
			if err != nil {
				t.Fatalf("%s: unexpected error: %v", target, err)
			}
			if terms.Enables("calisthenics/no-else") {
				t.Errorf("%s: expected the repository file to be applied", target)
			}
		}
	})

	t.Run("outside a repository, reads the file next to the target", func(t *testing.T) {
		root := t.TempDir()
		nested := filepath.Join(root, "cart")
		mustMkdir(t, nested)
		mustWrite(t, filepath.Join(root, charter.FileName), disabled)
		mustWrite(t, filepath.Join(nested, "cart.go"), "package cart\n")

		terms, err := charter.Discover(root)
		if err != nil || terms.Enables("calisthenics/no-else") {
			t.Errorf("expected the file in the target directory to be applied (err=%v)", err)
		}
		terms, err = charter.Discover(nested)
		if err != nil || !terms.Enables("calisthenics/no-else") {
			t.Errorf("a file in a parent directory must not apply outside a repository (err=%v)", err)
		}
	})

	t.Run("an invalid file is an error that names the file", func(t *testing.T) {
		root := t.TempDir()
		mustWrite(t, filepath.Join(root, charter.FileName), "axioms:\n  nope/nope: {}\n")

		_, err := charter.Discover(root)
		if err == nil || !strings.Contains(err.Error(), charter.FileName) {
			t.Errorf("expected an error naming %s, got %v", charter.FileName, err)
		}
	})
}

func mustMkdir(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

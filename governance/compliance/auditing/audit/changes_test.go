package audit_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/diurnel/strictly/governance/compliance/auditing/audit"
)

// git runs a Git command in the repository of a test and fails the test when it cannot.
func git(t *testing.T, root string, args ...string) {
	t.Helper()
	identity := []string{"-C", root, "-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "-c", "core.hooksPath=/dev/null"}
	if out, err := exec.Command("git", append(identity, args...)...).CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func write(t *testing.T, root, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(name)), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestConduct_JudgesOnlyWhatChangedSinceTheLastCommit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
	root := project(t, map[string]string{
		"go.mod":            goMod,
		"cart/cart.go":      cartSource,
		"ledger/ledger.go":  ledgerSource,
		"vendor/lib/lib.go": "package lib\n",
	})
	git(t, root, "init", "-q")
	git(t, root, "add", "-A")
	git(t, root, "commit", "-q", "-m", "start")
	changed := func(target string) ([]string, int) {
		judgment, err := audit.Conduct(audit.Scope{TargetPath: filepath.Join(root, target), ChangedOnly: true})
		if err != nil {
			t.Fatalf("unexpected audit error: %v", err)
		}
		rendered := make([]string, 0, judgment.ViolationCount())
		for _, v := range judgment.Violations() {
			rel, _ := filepath.Rel(root, v.At.Path)
			rendered = append(rendered, filepath.ToSlash(rel))
		}
		return rendered, judgment.InspectedCount()
	}

	t.Run("nothing changed is an approval of nothing", func(t *testing.T) {
		if found, inspected := changed(""); len(found) != 0 || inspected != 0 {
			t.Errorf("got %v across %d files, want nothing judged", found, inspected)
		}
	})

	write(t, root, "ledger/ledger.go", ledgerSource+"\nfunc (l *Ledger) Wipe() { clear(l.entries) }\n")
	write(t, root, "ledger/fresh.go", cartSource[:0]+"package ledger\n\ntype Pile struct {\n\tname string\n\trows []int\n}\n\nfunc (p *Pile) Add(n int) { p.rows = append(p.rows, n) }\n")
	write(t, root, "vendor/lib/lib.go", "package lib\n\ntype L struct {\n\ta string\n\tb []int\n}\n\nfunc (l *L) Add() { l.b = append(l.b, 1) }\n")
	write(t, root, "notes.md", "changed too\n")
	git(t, root, "add", "ledger/ledger.go")

	t.Run("staged and untracked files are judged, untouched and vendored ones are not", func(t *testing.T) {
		found, inspected := changed("")
		if strings.Join(found, " ") != "ledger/fresh.go ledger/ledger.go" || inspected != 2 {
			t.Errorf("got %v across %d files, want the two changed files of the project", found, inspected)
		}
	})

	t.Run("a target narrows the changed files", func(t *testing.T) {
		if found, inspected := changed("cart"); len(found) != 0 || inspected != 0 {
			t.Errorf("cart: got %v across %d files, want nothing", found, inspected)
		}
		if found, _ := changed("ledger/fresh.go"); strings.Join(found, " ") != "ledger/fresh.go" {
			t.Errorf("one file: got %v, want only that file", found)
		}
	})

	t.Run("with changed lines only, a violation on an untouched line is dropped", func(t *testing.T) {
		git(t, root, "add", "-A")
		git(t, root, "commit", "-q", "-m", "more")
		write(t, root, "ledger/fresh.go", "package ledger\n\ntype Pile struct {\n\tname string\n\trows []int\n}\n\nfunc (p *Pile) Add(n int) { p.rows = append(p.rows, n) }\n\nfunc (p *Pile) Wipe() { clear(p.rows) }\n")
		write(t, root, "ledger/brand.go", "package ledger\n\nfunc (p *Pile) Drop() { clear(p.rows) }\n")
		lines := func(only bool) []string {
			judgment, err := audit.Conduct(audit.Scope{TargetPath: root, ChangedOnly: true, ChangedLines: only})
			if err != nil {
				t.Fatalf("unexpected audit error: %v", err)
			}
			rendered := make([]string, 0, judgment.ViolationCount())
			for _, v := range judgment.Violations() {
				rel, _ := filepath.Rel(root, v.At.Path)
				rendered = append(rendered, fmt.Sprintf("%s:%d", filepath.ToSlash(rel), v.At.Line))
			}
			return rendered
		}
		if got := strings.Join(lines(false), " "); got != "ledger/brand.go:3 ledger/fresh.go:8 ledger/fresh.go:10" {
			t.Errorf("whole files: got %q", got)
		}
		if got := strings.Join(lines(true), " "); got != "ledger/brand.go:3 ledger/fresh.go:10" {
			t.Errorf("changed lines: got %q, want the new file whole and only the added line of the other", got)
		}
	})

	t.Run("outside a repository the audit cannot tell what changed", func(t *testing.T) {
		bare := project(t, map[string]string{"go.mod": goMod, "cart/cart.go": cartSource})
		_, err := audit.Conduct(audit.Scope{TargetPath: bare, ChangedOnly: true})
		if err == nil || !strings.Contains(err.Error(), "--diff needs a Git repository") {
			t.Errorf("got error %v, want the audit to refuse", err)
		}
	})
}

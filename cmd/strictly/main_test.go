package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const cartSource = `package cart

type Cart struct {
	Owner string
	Items []int
}

func (c *Cart) Add(n int) {
	c.Items = append(c.Items, n)
}
`

func workspace(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	files["go.mod"] = "module example.com/shop\n\ngo 1.27\n"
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

func execute(args ...string) (code int, stdout, stderr string) {
	var out, errs bytes.Buffer
	code = run(args, &out, &errs)
	return code, out.String(), errs.String()
}

func TestParseCheck(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string // rendered request, or "error: <fragment>"
	}{
		{"defaults", nil, ". [] human"},
		{"path only", []string{"pkg"}, "pkg [] human"},
		{"flags before the path", []string{"--format=agent", "--axioms=demeter", "pkg"}, "pkg [demeter] agent"},
		{"flags after the path", []string{"pkg", "--format=agent", "--axioms=demeter"}, "pkg [demeter] agent"},
		{"flags around the path", []string{"-format", "agent", "pkg", "-axioms", "a, b ,,"}, "pkg [a b] agent"},
		{"all axioms", []string{"--axioms=all"}, ". [all] human"},
		{"only some axioms", []string{"--only=demeter, calisthenics/no-else"}, ". [] human [demeter calisthenics/no-else]  "},
		{"changed files", []string{"--diff", "pkg"}, "pkg [] human [] files"},
		{"new violations", []string{"pkg", "--diff=new"}, "pkg [] human [] new"},
		{"changes since a commit", []string{"--since=main"}, ". [] human [] files main"},
		{"new violations since a commit", []string{"--diff=new", "--since", "v1"}, ". [] human [] new v1"},
		{"unknown diff mode", []string{"--diff=words"}, "error: invalid"},
		{"two paths", []string{"a", "b"}, "error: check takes one path"},
		{"unknown format", []string{"--format=json"}, "error: unknown format"},
		{"unknown flag", []string{"pkg", "--fromat=agent"}, "error: flag provided but not defined"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			asked, err := parseCheck(tt.args)
			got := fmt.Sprintf("%s %v %s %v %s %s", asked.target, asked.axioms, asked.format, asked.only, asked.diff, asked.since)
			if err != nil {
				got = "error: " + err.Error()
			}
			if !strings.HasPrefix(got, tt.want) {
				t.Errorf("got %q, want prefix %q", got, tt.want)
			}
		})
	}
}

func TestRun_Check(t *testing.T) {
	rejected := workspace(t, map[string]string{"cart/cart.go": cartSource})
	approved := workspace(t, map[string]string{"clean/clean.go": "package clean\n\nfunc Clean() {}\n"})
	incomplete := workspace(t, map[string]string{
		"clean/clean.go":  "package clean\n\nfunc Clean() {}\n",
		"clean/broken.go": "package clean\n\nfunc Broken( {\n",
	})
	both := workspace(t, map[string]string{"cart/cart.go": cartSource, "cart/broken.go": "package cart\n\nfunc Broken( {\n"})

	t.Run("approved exits 0", func(t *testing.T) {
		code, stdout, stderr := execute("check", approved)
		if code != 0 || !strings.HasPrefix(stdout, "APPROVED: 1 artifacts") || stderr != "" {
			t.Errorf("got code %d, stdout %q, stderr %q", code, stdout, stderr)
		}
	})

	t.Run("rejected exits 1", func(t *testing.T) {
		code, stdout, _ := execute("check", rejected)
		if code != 1 || !strings.Contains(stdout, "REJECTED: 1 violation(s) across 1 artifact(s)") {
			t.Errorf("got code %d, stdout %q", code, stdout)
		}
	})

	t.Run("a flag after the path is honoured", func(t *testing.T) {
		code, stdout, _ := execute("check", rejected, "--format=agent")
		if code != 1 || !strings.Contains(stdout, "cart.go:9|calisthenics/first-class-collections|") || strings.Contains(stdout, "REJECTED") {
			t.Errorf("got code %d, stdout %q", code, stdout)
		}
	})

	t.Run("an audit that left a file out exits 2 and says which", func(t *testing.T) {
		code, stdout, stderr := execute("check", incomplete)
		if code != 2 || !strings.HasPrefix(stdout, "INCOMPLETE: 0 violations across 1 artifact(s)") {
			t.Errorf("got code %d, stdout %q", code, stdout)
		}
		if !strings.Contains(stderr, "broken.go was not inspected") || !strings.Contains(stdout, "1 file(s) could not be inspected") {
			t.Errorf("got stdout %q, stderr %q", stdout, stderr)
		}
	})

	t.Run("violations win over omissions, and both are shown", func(t *testing.T) {
		code, stdout, stderr := execute("check", both)
		if code != 1 || !strings.Contains(stdout, "REJECTED") || !strings.Contains(stdout, "1 file(s) could not be inspected") {
			t.Errorf("got code %d, stdout %q", code, stdout)
		}
		if !strings.Contains(stderr, "broken.go was not inspected") {
			t.Errorf("got stderr %q", stderr)
		}
	})

	t.Run("the agent format reports an omission on stdout", func(t *testing.T) {
		code, stdout, stderr := execute("check", "--format=agent", incomplete)
		if code != 2 || !strings.Contains(stdout, "broken.go:1|audit/incomplete|not inspected: ") || stderr != "" {
			t.Errorf("got code %d, stdout %q, stderr %q", code, stdout, stderr)
		}
	})

	t.Run("usage and audit errors exit 2", func(t *testing.T) {
		for _, args := range [][]string{
			{"check", approved, "--format=json"},
			{"check", approved, rejected},
			{"check", approved, "--axioms=nonsense"},
			{"check", filepath.Join(approved, "missing")},
			{"check", approved, "--diff"},
			{"check", approved, "--axioms=demeter", "--only=demeter"},
			{"check", approved, "--only=nonsense"},
			{"check", workspace(t, map[string]string{"docs/README.md": "# no code\n"})},
			{"unknown"},
			{},
		} {
			if code, stdout, stderr := execute(args...); code != 2 || stderr == "" || stdout != "" {
				t.Errorf("%v: got code %d, stdout %q, stderr %q", args, code, stdout, stderr)
			}
		}
	})
}

func TestRun_AxiomsAndExplain(t *testing.T) {
	code, listed, _ := execute("axioms")
	if code != 0 || !strings.Contains(listed, "demeter/train-wreck\n") {
		t.Fatalf("got code %d, stdout %q", code, listed)
	}
	if code, stdout, _ := execute("explain", "calisthenics/no-else"); code != 0 || !strings.Contains(stdout, "Don't Use the ELSE Keyword") {
		t.Errorf("got code %d, stdout %q", code, stdout)
	}
	if code, _, stderr := execute("explain", "nonsense"); code != 1 || stderr == "" {
		t.Errorf("got code %d, stderr %q", code, stderr)
	}
	if code, _, stderr := execute("explain"); code != 2 || stderr == "" {
		t.Errorf("got code %d, stderr %q", code, stderr)
	}
}

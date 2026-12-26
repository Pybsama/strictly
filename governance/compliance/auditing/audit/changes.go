package audit

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/djurnel/strictly/governance/compliance/auditing/verdict"
)

// changes lists the files of a directory that differ from the last commit, as Git tells them.
type changes struct {
	dir string
}

// changesUnder looks at the directory of the target: the target itself, or the one that holds it.
func changesUnder(target string) changes {
	info, err := os.Stat(target)
	if err == nil && !info.IsDir() {
		return changes{dir: filepath.Dir(target)}
	}
	return changes{dir: target}
}

// files returns the files modified, staged or not yet tracked, by their path under the directory.
func (c changes) files() ([]string, error) {
	tracked, err := c.git("diff", "--name-only", "-z", "--relative", "--diff-filter=ACMR", "HEAD")
	if err != nil {
		return nil, err
	}
	untracked, err := c.git("ls-files", "-z", "--others", "--exclude-standard")
	if err != nil {
		return nil, err
	}
	names := slices.Concat(tracked, untracked)
	slices.Sort(names)
	return slices.Compact(names), nil
}

// run runs one Git command in the directory and returns what it prints.
func (c changes) run(args ...string) (string, error) {
	var stdout, stderr bytes.Buffer
	command := exec.Command("git", append([]string{"-C", c.dir}, args...)...)
	command.Stdout, command.Stderr = &stdout, &stderr
	if err := command.Run(); err != nil {
		return "", fmt.Errorf("--diff needs a Git repository with at least one commit: %w", errors.Join(err, errors.New(strings.TrimSpace(stderr.String()))))
	}
	return stdout.String(), nil
}

// git runs one Git command that prints names, which it separates with a NUL byte.
func (c changes) git(args ...string) ([]string, error) {
	printed, err := c.run(args...)
	if err != nil {
		return nil, err
	}
	names := strings.Split(strings.TrimRight(printed, "\x00"), "\x00")
	return slices.DeleteFunc(names, func(name string) bool { return name == "" }), nil
}

// under gives the path of a changed file as the audit reports it.
func (c changes) under(name string) string {
	return filepath.Join(c.dir, filepath.FromSlash(name))
}

// crossesOutOfScope reports whether a changed file lies in a directory the audit never walks.
func crossesOutOfScope(name string) bool {
	directories := strings.Split(filepath.ToSlash(filepath.Dir(name)), "/")
	return slices.ContainsFunc(directories, func(directory string) bool {
		return directory != "." && isOutOfScope(directory)
	})
}

// changed lists the files to judge among the ones that changed since the last commit. Nothing
// changed is not an error: there is nothing new to judge.
func (c coverage) changed(target string) ([]string, error) {
	differing := changesUnder(target)
	names, err := differing.files()
	if err != nil {
		return nil, err
	}
	var files []string
	for _, name := range names {
		files = append(files, c.changedFile(differing, target, name)...)
	}
	return files, nil
}

// changedFile keeps a changed file the audit reads: an admitted file, inside the walked
// directories, and the target itself when the target is one file.
func (c coverage) changedFile(differing changes, target, name string) []string {
	path := differing.under(name)
	if !c.admits(filepath.Base(name)) || crossesOutOfScope(name) || !differing.holds(target, path) {
		return nil
	}
	return []string{path}
}

// holds reports whether a changed file belongs to the target: any file under a directory, or
// the one file the target names.
func (c changes) holds(target, path string) bool {
	return target == c.dir || filepath.Clean(target) == path
}

// span is a run of lines of a file, both ends included.
type span struct {
	first int
	last  int
}

func (s span) holds(line int) bool {
	return line >= s.first && line <= s.last
}

// spans are the runs of lines of one file that changed.
type spans []span

func (s spans) hold(line int) bool {
	return slices.ContainsFunc(s, func(run span) bool { return run.holds(line) })
}

// rewritten holds, for each tracked file, the runs of lines that changed.
type rewritten map[string]spans

// add records a run of changed lines of a file.
func (r rewritten) add(path string, run span) {
	r[path] = append(r[path], run)
}

// newcomers are the files Git does not track yet: new as a whole.
type newcomers map[string]bool

func (n newcomers) add(path string) {
	n[path] = true
}

// touched says which lines of which files changed since the last commit.
type touched struct {
	lines rewritten
	fresh newcomers
}

// holds reports whether a Violation sits on a line that changed.
func (t touched) holds(found verdict.Violation) bool {
	at := found.At
	return t.fresh[at.Path] || t.lines[at.Path].hold(at.Line)
}

// touched reads which lines changed from the patch Git writes with no context around each change.
func (c changes) touched() (touched, error) {
	patch, err := c.run("-c", "core.quotepath=off", "diff", "--no-color", "--no-ext-diff", "-U0", "--relative", "--diff-filter=ACMR", "HEAD")
	if err != nil {
		return touched{}, err
	}
	untracked, err := c.git("ls-files", "-z", "--others", "--exclude-standard")
	if err != nil {
		return touched{}, err
	}
	fresh := newcomers{}
	for _, name := range untracked {
		fresh.add(c.under(name))
	}
	lines := rewritten{}
	c.read(patch, lines)
	return touched{lines: lines, fresh: fresh}, nil
}

// newFilePrefix opens the line of a patch that names the file as it is after the change.
const newFilePrefix = "+++ b/"

// read walks a patch: each `+++ b/<file>` line names the file the hunks after it belong to.
func (c changes) read(patch string, into rewritten) {
	current := ""
	for line := range strings.SplitSeq(patch, "\n") {
		current = c.readLine(line, current, into)
	}
}

// readLine reads one line of a patch and returns the file the next lines belong to.
func (c changes) readLine(line, current string, into rewritten) string {
	if name, names := strings.CutPrefix(line, newFilePrefix); names {
		return c.under(name)
	}
	into.addHunk(current, line)
	return current
}

// addHunk records the lines a hunk header says were added or rewritten: `@@ -a,b +c,d @@` is
// d lines from line c on; d is 1 when it is not written, and 0 for a hunk that only removes.
func (r rewritten) addHunk(path, header string) {
	if path == "" || !strings.HasPrefix(header, "@@ ") {
		return
	}
	fields := strings.Fields(header)
	if len(fields) < 3 {
		return
	}
	start, count, valid := added(strings.TrimPrefix(fields[2], "+"))
	if !valid || count == 0 {
		return
	}
	r.add(path, span{first: start, last: start + count - 1})
}

// added reads the `c,d` or `c` of a hunk header.
func added(written string) (start, count int, valid bool) {
	first, rest, counted := strings.Cut(written, ",")
	start, err := strconv.Atoi(first)
	if err != nil {
		return 0, 0, false
	}
	if !counted {
		return start, 1, true
	}
	count, err = strconv.Atoi(rest)
	return start, count, err == nil
}

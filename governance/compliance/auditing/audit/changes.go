package audit

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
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

// git runs one Git command in the directory and returns the names it prints, which it separates
// with a NUL byte.
func (c changes) git(args ...string) ([]string, error) {
	var stdout, stderr bytes.Buffer
	command := exec.Command("git", append([]string{"-C", c.dir}, args...)...)
	command.Stdout, command.Stderr = &stdout, &stderr
	if err := command.Run(); err != nil {
		return nil, fmt.Errorf("--diff needs a Git repository with at least one commit: %w", errors.Join(err, errors.New(strings.TrimSpace(stderr.String()))))
	}
	names := strings.Split(strings.TrimRight(stdout.String(), "\x00"), "\x00")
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

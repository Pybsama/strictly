// Command strictly judges source code against design axioms and exits with the verdict.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/diurnel/strictly/governance/compliance/auditing/audit"
	"github.com/diurnel/strictly/governance/compliance/auditing/catalog"
	"github.com/diurnel/strictly/governance/compliance/auditing/verdict"
)

// Exit codes of the command.
const (
	exitApproved = 0
	exitRejected = 1
	exitError    = 2 // Bad usage, an audit that could not run, or one that could not inspect everything
)

const (
	formatHuman = "human"
	formatAgent = "agent"
)

const usage = `strictly — Deterministic architectural & design guardrail for AI-generated code

Usage:
  strictly check [path] [--axioms=all|id1,id2 | --only=id1,id2]
                 [--format=human|agent] [--diff[=files|new]] [--since=<commit>]

  --axioms  add axioms to the ones the configuration enables, by id or by
            category; all adds every axiom, the opt-in ones included
  --only    enforce these axioms and no other, whatever the configuration says
  --diff    judge only the files that changed since the last commit: modified,
            staged or not yet tracked (needs Git). --diff=new judges everything
            and reports only the violations that were not there before
  --since   with --diff, count the changes from where the branch left this
            commit (a branch, a tag or a hash) instead of from the last commit
  strictly explain <axiom-id>
  strictly axioms

Exit codes:
  0  approved: everything was inspected and no violation was found
  1  rejected: at least one violation was found
  2  error: bad usage, nothing to inspect, or files that could not be inspected and no violation found`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes one command and returns its exit code.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, usage)
		return exitError
	}

	switch args[0] {
	case "check":
		return runCheck(args[1:], stdout, stderr)
	case "explain":
		return runExplain(args[1:], stdout, stderr)
	case "axioms":
		return runListAxioms(stdout)
	}
	fmt.Fprintln(stderr, usage)
	return exitError
}

// request is what a `check` command line asks for.
type request struct {
	target string
	axioms []string
	only   []string
	format string
	diff   diffMode
	since  string
}

// diffMode is how much of what changed an audit judges: nothing special, the changed files
// whole, or everything with only the violations the change brought.
type diffMode string

const (
	diffOff   diffMode = ""
	diffFiles diffMode = "files"
	diffNew   diffMode = "new"
)

// String is the mode as it is written on the command line.
func (d *diffMode) String() string {
	return string(*d)
}

// Set reads --diff (which the flag package hands over as "true"), --diff=files and --diff=new.
func (d *diffMode) Set(written string) error {
	switch written {
	case "true", string(diffFiles):
		*d = diffFiles
	case string(diffNew):
		*d = diffNew
	case "false":
		*d = diffOff
	default:
		return fmt.Errorf("unknown diff mode %q (want %q or %q)", written, diffFiles, diffNew)
	}
	return nil
}

// modeSince makes --since ask for the changed files when no mode was written.
func modeSince(mode diffMode, since string) diffMode {
	if mode == diffOff && since != "" {
		return diffFiles
	}
	return mode
}

// IsBoolFlag lets --diff be written without a value.
func (d *diffMode) IsBoolFlag() bool {
	return true
}

// parseCheck reads the arguments of `check`. Flags may come before or after the path.
func parseCheck(args []string) (request, error) {
	flags := flag.NewFlagSet("check", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	axioms := flags.String("axioms", "", "Comma-separated list of axioms to add to the configured ones, or all")
	format := flags.String("format", formatHuman, "Output format: human | agent")

	only := flags.String("only", "", "Comma-separated list of the only axioms to enforce")
	var diff diffMode
	flags.Var(&diff, "diff", "Judge only what changed since the last commit: files (default) or new")

	since := flags.String("since", "", "With --diff, the commit to count the changes from")

	paths, err := positionals(flags, args)
	if err != nil {
		return request{}, err
	}
	if len(paths) > 1 {
		return request{}, fmt.Errorf("check takes one path, got %d: %s", len(paths), strings.Join(paths, " "))
	}
	if *format != formatHuman && *format != formatAgent {
		return request{}, fmt.Errorf("unknown format %q (want %q or %q)", *format, formatHuman, formatAgent)
	}
	return request{target: targetAmong(paths), axioms: parseAxiomFilter(*axioms), only: parseAxiomFilter(*only), format: *format, diff: modeSince(diff, *since), since: *since}, nil
}

// positionals parses the flags and returns the arguments that are not flags. The flag package
// stops at the first of them, so parsing resumes after each one.
func positionals(flags *flag.FlagSet, args []string) ([]string, error) {
	if err := flags.Parse(args); err != nil {
		return nil, err
	}
	if flags.NArg() == 0 {
		return nil, nil
	}
	first, remaining := flags.Arg(0), flags.Args()[1:]
	rest, err := positionals(flags, remaining)
	return append([]string{first}, rest...), err
}

func targetAmong(paths []string) string {
	if len(paths) == 0 {
		return "."
	}
	return paths[0]
}

func runCheck(args []string, stdout, stderr io.Writer) int {
	asked, err := parseCheck(args)
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(stdout, usage)
		return exitApproved
	}
	if err != nil {
		fmt.Fprintf(stderr, "usage error: %v\n\n%s\n", err, usage)
		return exitError
	}

	started := time.Now()
	judgment, err := audit.Conduct(audit.Scope{
		TargetPath:    asked.target,
		EnabledAxioms: asked.axioms,
		OnlyAxioms:    asked.only,
		ChangedOnly:   asked.diff == diffFiles,
		NewOnly:       asked.diff == diffNew,
		Since:         asked.since,
	})
	if err != nil {
		fmt.Fprintf(stderr, "audit error: %v\n", err)
		return exitError
	}

	render(judgment, asked.format, time.Since(started), stdout, stderr)
	return exitCodeOf(judgment)
}

// exitCodeOf never approves an audit that left files out, even when nothing was found.
func exitCodeOf(judgment verdict.Verdict) int {
	if judgment.IsRejected() {
		return exitRejected
	}
	if !judgment.IsComplete() {
		return exitError
	}
	return exitApproved
}

func runExplain(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: strictly explain <axiom-id>")
		return exitError
	}

	doc, err := catalog.Explain(args[0])
	if err != nil {
		fmt.Fprintf(stderr, "explain error: %v\n", err)
		return exitRejected
	}
	fmt.Fprintln(stdout, doc)
	return exitApproved
}

func runListAxioms(stdout io.Writer) int {
	for _, id := range catalog.AvailableAxioms() {
		fmt.Fprintln(stdout, id)
	}
	return exitApproved
}

func render(v verdict.Verdict, format string, elapsed time.Duration, stdout, stderr io.Writer) {
	if format == formatAgent {
		renderForAgent(v, stdout)
		return
	}
	renderForHuman(v, elapsed.Round(time.Microsecond), stdout, stderr)
}

// incompleteAxiom labels, in the agent format, a file that could not be inspected.
// It is not an axiom: it tells the agent that the audit did not judge that file.
const incompleteAxiom = "audit/incomplete"

// renderForAgent prints the ultra-compact output: ~15 tokens per line to preserve LLM context window.
func renderForAgent(v verdict.Verdict, stdout io.Writer) {
	for viol := range v.AllViolations() {
		fmt.Fprintf(stdout, "%s:%d|%s|%s\n", viol.At.Path, viol.At.Line, viol.Axiom, viol.Guidance)
	}
	for omitted := range v.AllOmissions() {
		fmt.Fprintf(stdout, "%s:1|%s|not inspected: %s\n", omitted.Path, incompleteAxiom, omitted.Reason)
	}
}

func renderForHuman(v verdict.Verdict, elapsed time.Duration, stdout, stderr io.Writer) {
	for viol := range v.AllViolations() {
		fmt.Fprintf(stdout, "[%s] %s:%d:%d — %s\n", viol.Axiom, viol.At.Path, viol.At.Line, viol.At.Column, viol.Guidance)
	}
	for omitted := range v.AllOmissions() {
		fmt.Fprintf(stderr, "warning: %s was not inspected: %s\n", omitted.Path, omitted.Reason)
	}
	fmt.Fprintln(stdout, summaryOf(v, elapsed))
}

func summaryOf(v verdict.Verdict, elapsed time.Duration) string {
	if v.IsApproved() {
		return fmt.Sprintf("APPROVED: %d artifacts inspected in %s with 0 violations.", v.InspectedCount(), elapsed)
	}
	if v.IsRejected() {
		return fmt.Sprintf("\nREJECTED: %d violation(s) across %d artifact(s) in %s.%s",
			v.ViolationCount(), v.InspectedCount(), elapsed, omittedNote(v))
	}
	return fmt.Sprintf("INCOMPLETE: 0 violations across %d artifact(s) in %s.%s", v.InspectedCount(), elapsed, omittedNote(v))
}

func omittedNote(v verdict.Verdict) string {
	if v.IsComplete() {
		return ""
	}
	return fmt.Sprintf(" %d file(s) could not be inspected.", v.OmissionCount())
}

func parseAxiomFilter(raw string) []string {
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	for i, part := range parts {
		parts[i] = strings.TrimSpace(part)
	}
	return slices.DeleteFunc(parts, func(part string) bool { return part == "" })
}

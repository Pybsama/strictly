package main

import (
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/djurnel/strictly/governance/compliance/auditing/audit"
	"github.com/djurnel/strictly/governance/compliance/auditing/catalog"
	"github.com/djurnel/strictly/governance/compliance/auditing/verdict"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "check":
		runCheck(os.Args[2:])
	case "explain":
		runExplain(os.Args[2:])
	case "axioms":
		runListAxioms()
	default:
		printUsage()
		os.Exit(2)
	}
}

func runCheck(args []string) {
	fs := flag.NewFlagSet("check", flag.ExitOnError)
	axiomsFlag := fs.String("axioms", "all", "Comma-separated list of axioms to enforce (e.g., demeter/train-wreck)")
	formatFlag := fs.String("format", "human", "Output format: human | agent")
	_ = fs.Parse(args)

	target := "."
	if fs.NArg() > 0 {
		target = fs.Arg(0)
	}

	selected := parseAxiomFilter(*axiomsFlag)

	started := time.Now()
	judgment, err := audit.Conduct(audit.Scope{
		TargetPath:    target,
		EnabledAxioms: selected,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "audit error: %v\n", err)
		os.Exit(2)
	}
	elapsed := time.Since(started)

	renderVerdict(judgment, *formatFlag, elapsed)

	if !judgment.IsApproved() {
		os.Exit(1)
	}
}

func runExplain(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: strictly explain <axiom-id>")
		os.Exit(2)
	}

	doc, err := catalog.Explain(args[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "explain error: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(doc)
}

func runListAxioms() {
	for _, id := range catalog.AvailableAxioms() {
		fmt.Println(id)
	}
}

func renderVerdict(v verdict.Verdict, format string, elapsed time.Duration) {
	if format == "agent" {
		renderForAgent(v)
		return
	}

	if v.IsApproved() {
		fmt.Printf("APPROVED: %d artifacts inspected in %s with 0 violations.\n", v.InspectedCount(), elapsed.Round(time.Microsecond))
		return
	}

	for _, viol := range v.Violations() {
		fmt.Printf("[%s] %s:%d:%d — %s\n", viol.Axiom, viol.At.Path, viol.At.Line, viol.At.Column, viol.Guidance)
	}
	fmt.Printf("\nREJECTED: %d violation(s) across %d artifact(s) in %s.\n", len(v.Violations()), v.InspectedCount(), elapsed.Round(time.Microsecond))
}

// renderForAgent prints the ultra-compact output: ~15 tokens per violation to preserve LLM context window.
func renderForAgent(v verdict.Verdict) {
	for _, viol := range v.Violations() {
		fmt.Printf("%s:%d|%s|%s\n", viol.At.Path, viol.At.Line, viol.Axiom, viol.Guidance)
	}
}

func parseAxiomFilter(raw string) []string {
	if raw == "" || raw == "all" {
		return nil
	}
	parts := strings.Split(raw, ",")
	for i, part := range parts {
		parts[i] = strings.TrimSpace(part)
	}
	return slices.DeleteFunc(parts, func(part string) bool { return part == "" })
}

func printUsage() {
	fmt.Println(`strictly — Deterministic architectural & design guardrail for AI-generated code

Usage:
  strictly check [path] [--axioms=all|id1,id2] [--format=human|agent]
  strictly explain <axiom-id>
  strictly axioms`)
}

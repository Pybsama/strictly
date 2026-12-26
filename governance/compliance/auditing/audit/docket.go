package audit

import (
	"os"
	"runtime"
	"slices"
	"sync"

	"github.com/diurnel/strictly/dialects/golang"
	"github.com/diurnel/strictly/governance/axioms/calisthenics/branching"
	"github.com/diurnel/strictly/governance/axioms/calisthenics/collections"
	"github.com/diurnel/strictly/governance/axioms/calisthenics/encapsulation"
	"github.com/diurnel/strictly/governance/axioms/calisthenics/indentation"
	"github.com/diurnel/strictly/governance/axioms/calisthenics/naming"
	"github.com/diurnel/strictly/governance/axioms/calisthenics/primitives"
	"github.com/diurnel/strictly/governance/axioms/calisthenics/size"
	"github.com/diurnel/strictly/governance/axioms/calisthenics/state"
	"github.com/diurnel/strictly/governance/axioms/demeter/trust"
	"github.com/diurnel/strictly/governance/compliance/auditing/charter"
	"github.com/diurnel/strictly/governance/compliance/auditing/verdict"
	"github.com/diurnel/strictly/governance/inspection/anatomy/artifact"
)

// docket lists the axioms of an audit with their thresholds. Some judge one Artifact on its own;
// others need the Project, because the types an Artifact uses may be declared elsewhere.
type docket struct {
	enabled  func(string) bool
	boundary trust.Boundary
	ceiling  indentation.Ceiling
	policy   branching.Policy
	custody  collections.Custody
	fields   state.Limit
	sizes    size.Limit
	glossary naming.Glossary
}

func newDocket(enabled func(string) bool, terms *charter.Charter, custody collections.Custody) docket {
	return docket{
		enabled:  enabled,
		boundary: terms.Boundary(),
		ceiling:  terms.Ceiling(),
		fields:   terms.FieldLimit(),
		sizes:    terms.SizeLimit(),
		glossary: terms.Glossary(),
		policy:   branching.GuardClausesOnly(),
		custody:  custody,
	}
}

// hearing is the outcome of inspecting one file: the Artifact and the Violations found in it,
// or the Omission that says why the file could not be inspected.
type hearing struct {
	source     *artifact.Artifact
	violations []verdict.Violation
	omissions  []verdict.Omission
}

// unheard is the hearing of a file that could not be inspected.
func unheard(path string, cause error) hearing {
	return hearing{omissions: []verdict.Omission{{Path: path, Reason: cause.Error()}}}
}

// joining adds the inspected Artifact to the list, when there is one.
func (h hearing) joining(sources []*artifact.Artifact) []*artifact.Artifact {
	if h.source == nil {
		return sources
	}
	return append(sources, h.source)
}

// hearings holds the outcome of every file of the audit target, in the order of the files.
type hearings []hearing

// sources returns the Artifacts that could be inspected.
func (h hearings) sources() []*artifact.Artifact {
	var inspected []*artifact.Artifact
	for _, held := range h {
		inspected = held.joining(inspected)
	}
	return inspected
}

// judgedNothing reports whether no file was inspected and none was left out for a failure:
// every file found was written by a program.
func (h hearings) judgedNothing() bool {
	return len(h.sources()) == 0 && len(h.omissions()) == 0
}

func (h hearings) violations() []verdict.Violation {
	var found []verdict.Violation
	for _, held := range h {
		found = append(found, held.violations...)
	}
	return found
}

func (h hearings) omissions() []verdict.Omission {
	var omitted []verdict.Omission
	for _, held := range h {
		omitted = append(omitted, held.omissions...)
	}
	return omitted
}

// inspect reads every file with a bounded pool of workers and judges it with the axioms
// that need nothing beyond the file itself.
func (d docket) inspect(files []string) hearings {
	held := make(hearings, len(files))
	pending := make(chan int, len(files))
	for i := range files {
		pending <- i
	}
	close(pending)

	var workers sync.WaitGroup
	for range min(runtime.NumCPU(), len(files)) {
		workers.Go(func() { d.drain(pending, files, held) })
	}
	workers.Wait()
	return held
}

// drain hears the pending files one at a time; each worker writes only to the slots it takes.
func (d docket) drain(pending <-chan int, files []string, held hearings) {
	for i := range pending {
		held[i] = d.hear(files[i])
	}
}

// hear inspects and judges one file. A generated file is not judged and is not an Omission:
// nobody in the project wrote it. Its types are still read when the Project is assembled.
func (d docket) hear(path string) hearing {
	src, err := os.ReadFile(path)
	if err != nil {
		return unheard(path, err)
	}
	source, err := golang.Inspect(path, src)
	if err != nil {
		return unheard(path, err)
	}
	if source.Generated {
		return hearing{}
	}
	return hearing{source: source, violations: d.judge(source)}
}

func (d docket) judge(source *artifact.Artifact) []verdict.Violation {
	return slices.Concat(d.arrows(source), d.branches(source), d.crowded(source), d.exposed(source), d.abbreviated(source))
}

func (d docket) crowded(source *artifact.Artifact) []verdict.Violation {
	if !d.enabled(state.Axiom) {
		return nil
	}
	var violations []verdict.Violation
	for _, breach := range state.Detect(d.fields, source) {
		violations = append(violations, violation(breach.Axiom, breach.Guidance(), breach.At))
	}
	return violations
}

func (d docket) exposed(source *artifact.Artifact) []verdict.Violation {
	if !d.enabled(primitives.Axiom) {
		return nil
	}
	var violations []verdict.Violation
	for _, breach := range primitives.Detect(source) {
		violations = append(violations, violation(breach.Axiom, breach.Guidance(), breach.At))
	}
	return violations
}

func (d docket) abbreviated(source *artifact.Artifact) []verdict.Violation {
	if !d.enabled(naming.Axiom) {
		return nil
	}
	var violations []verdict.Violation
	for _, breach := range naming.Detect(d.glossary, source) {
		violations = append(violations, violation(breach.Axiom, breach.Guidance(), breach.At))
	}
	return violations
}

func (d docket) accessors(project *artifact.Project, source *artifact.Artifact) []verdict.Violation {
	if !d.enabled(encapsulation.Axiom) {
		return nil
	}
	var violations []verdict.Violation
	for _, breach := range encapsulation.Detect(project, source) {
		violations = append(violations, violation(breach.Axiom, breach.Guidance(), breach.At))
	}
	return violations
}

func (d docket) oversized(project *artifact.Project, source *artifact.Artifact) []verdict.Violation {
	if !d.enabled(size.Axiom) {
		return nil
	}
	var violations []verdict.Violation
	for _, breach := range size.Detect(d.sizes, project, source) {
		violations = append(violations, violation(breach.Axiom, breach.Guidance(), breach.At))
	}
	return violations
}

// needsProject reports whether any enabled axiom resolves types beyond the Artifact it judges.
func (d docket) needsProject() bool {
	return slices.ContainsFunc([]string{trust.Axiom, collections.Axiom, encapsulation.Axiom, size.Axiom}, d.enabled)
}

// dedicatedAmong keeps the configured dedicated types only while their axiom is enforced.
func (d docket) dedicatedAmong(configured []artifact.Identity) []artifact.Identity {
	if !d.enabled(collections.Axiom) {
		return nil
	}
	return configured
}

// judgeAcross judges the inspected Artifacts with the axioms that need the Project.
// It also returns the files of the Project that could not be read to resolve types.
func (d docket) judgeAcross(
	inspected []*artifact.Artifact,
	dedicated []artifact.Identity,
	covered coverage,
) ([]verdict.Violation, []verdict.Omission, error) {
	if !d.needsProject() {
		return nil, nil, nil
	}
	project, unread, err := assembleProject(inspected, d.dedicatedAmong(dedicated), covered)
	if err != nil {
		return nil, nil, err
	}
	var violations []verdict.Violation
	for _, source := range inspected {
		violations = append(violations, d.exposures(project, source)...)
		violations = append(violations, d.misplaced(project, source)...)
		violations = append(violations, d.accessors(project, source)...)
		violations = append(violations, d.oversized(project, source)...)
	}
	return violations, unread, nil
}

func (d docket) exposures(project *artifact.Project, source *artifact.Artifact) []verdict.Violation {
	if !d.enabled(trust.Axiom) {
		return nil
	}
	var violations []verdict.Violation
	for _, exposure := range trust.Detect(d.boundary, project, source) {
		violations = append(violations, violation(exposure.Axiom, exposure.Guidance(), exposure.At))
	}
	return violations
}

func (d docket) misplaced(project *artifact.Project, source *artifact.Artifact) []verdict.Violation {
	if !d.enabled(collections.Axiom) {
		return nil
	}
	var violations []verdict.Violation
	for _, breach := range collections.Detect(d.custody, project, source) {
		violations = append(violations, violation(breach.Axiom, breach.Guidance(), breach.At))
	}
	return violations
}

func (d docket) arrows(source *artifact.Artifact) []verdict.Violation {
	if !d.enabled(indentation.Axiom) {
		return nil
	}
	var violations []verdict.Violation
	for _, breach := range indentation.Detect(d.ceiling, source) {
		violations = append(violations, violation(breach.Axiom, breach.Guidance(), breach.At))
	}
	return violations
}

func (d docket) branches(source *artifact.Artifact) []verdict.Violation {
	if !d.enabled(branching.Axiom) {
		return nil
	}
	var violations []verdict.Violation
	for _, breach := range branching.Detect(d.policy, source) {
		violations = append(violations, violation(breach.Axiom, breach.Guidance(), breach.At))
	}
	return violations
}

func violation(axiom, guidance string, at artifact.Location) verdict.Violation {
	return verdict.Violation{
		Axiom:    axiom,
		Guidance: guidance,
		At:       verdict.Location{Path: at.Path, Line: at.Line, Column: at.Column},
	}
}

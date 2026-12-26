package audit

import (
	"os"
	"runtime"
	"sync"

	"github.com/djurnel/strictly/dialects/golang"
	"github.com/djurnel/strictly/governance/axioms/calisthenics/branching"
	"github.com/djurnel/strictly/governance/axioms/calisthenics/collections"
	"github.com/djurnel/strictly/governance/axioms/calisthenics/indentation"
	"github.com/djurnel/strictly/governance/axioms/demeter/trust"
	"github.com/djurnel/strictly/governance/compliance/auditing/verdict"
	"github.com/djurnel/strictly/governance/inspection/anatomy/artifact"
)

// docket lists the axioms of an audit with their thresholds. Some judge one Artifact on its own;
// others need the Project, because the types an Artifact uses may be declared elsewhere.
type docket struct {
	enabled  func(string) bool
	boundary trust.Boundary
	ceiling  indentation.Ceiling
	policy   branching.Policy
	custody  collections.Custody
}

func newDocket(enabled func(string) bool, custody collections.Custody) docket {
	return docket{
		enabled:  enabled,
		boundary: trust.Establish(1, true),
		ceiling:  indentation.Enforce(1),
		policy:   branching.GuardClausesOnly(),
		custody:  custody,
	}
}

// hearing is the outcome of inspecting one file; source is nil when the file could not be inspected.
type hearing struct {
	source     *artifact.Artifact
	violations []verdict.Violation
}

// joining adds the inspected Artifact to the list, when there is one.
func (h hearing) joining(sources []*artifact.Artifact) []*artifact.Artifact {
	if h.source == nil {
		return sources
	}
	return append(sources, h.source)
}

// inspect reads every file with a bounded pool of workers and judges it with the axioms
// that need nothing beyond the file itself.
// It returns the Artifacts that could be inspected and the Violations found in them.
func (d docket) inspect(files []string) ([]*artifact.Artifact, []verdict.Violation) {
	hearings := make([]hearing, len(files))
	pending := make(chan int, len(files))
	for i := range files {
		pending <- i
	}
	close(pending)

	var workers sync.WaitGroup
	for range min(runtime.NumCPU(), len(files)) {
		workers.Go(func() {
			for i := range pending {
				hearings[i] = d.hear(files[i])
			}
		})
	}
	workers.Wait()

	var inspected []*artifact.Artifact
	var violations []verdict.Violation
	for _, held := range hearings {
		inspected = held.joining(inspected)
		violations = append(violations, held.violations...)
	}
	return inspected, violations
}

func (d docket) hear(path string) hearing {
	src, err := os.ReadFile(path)
	if err != nil {
		return hearing{}
	}
	source, err := golang.Inspect(path, src)
	if err != nil {
		return hearing{}
	}
	return hearing{source: source, violations: d.judge(source)}
}

func (d docket) judge(source *artifact.Artifact) []verdict.Violation {
	return append(d.arrows(source), d.branches(source)...)
}

// needsProject reports whether any enabled axiom resolves types beyond the Artifact it judges.
func (d docket) needsProject() bool {
	return d.enabled(trust.Axiom) || d.enabled(collections.Axiom)
}

// dedicatedAmong keeps the configured dedicated types only while their axiom is enforced.
func (d docket) dedicatedAmong(configured []artifact.Identity) []artifact.Identity {
	if !d.enabled(collections.Axiom) {
		return nil
	}
	return configured
}

// judgeAcross judges the inspected Artifacts with the axioms that need the Project.
func (d docket) judgeAcross(inspected []*artifact.Artifact, dedicated []artifact.Identity) ([]verdict.Violation, error) {
	if !d.needsProject() {
		return nil, nil
	}
	project, err := assembleProject(inspected, d.dedicatedAmong(dedicated))
	if err != nil {
		return nil, err
	}
	var violations []verdict.Violation
	for _, source := range inspected {
		violations = append(violations, d.exposures(project, source)...)
		violations = append(violations, d.misplaced(project, source)...)
	}
	return violations, nil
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

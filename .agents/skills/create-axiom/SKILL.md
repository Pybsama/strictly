---
name: create-axiom
description: Research, specify, and implement a new deterministic software engineering axiom (SOLID, Object Calisthenics, Complexity, Architecture) inside strictly.
---

# Skill: Create a New Software Engineering Axiom

Use this skill whenever asked to add a new validation rule, code metric, or design principle to `strictly`.

## Mandatory Protocol (Spec-Driven)

### Step 1: Academic & Engineering Research (`knowledge/`)
Never write Go code before creating the specification document.
1. Read `knowledge/_template.md` and `knowledge/demeter/train-wreck.md` to match tone and rigor.
2. Research the canonical literature (papers, books, formal definitions) for the requested principle.
3. Create `knowledge/<category>/<axiom-slug>.md` including:
   - YAML frontmatter (`id`, `category`, `default_severity` (`error` | `warning` | `notice`), `ir_requirements`, `references`), plus `default_enabled: false` when the axiom is opt-in: off until a project enables it.
   - A relatable real-world **Mental Model / Analogy** (like the Cashier & Wallet for Demeter).
   - An $O(N)$ deterministic algorithm operating strictly on `governance/inspection/anatomy/artifact`.
   - Known edge cases and false positives to avoid.
   - Concise `Violation` vs `Compliant` refactoring examples for AI agents.

### Step 2: Check Anatomy Capabilities (`governance/inspection/anatomy/artifact/`)
1. Verify if `artifact.Artifact` (`TypeSpec`, `FieldSpec`, `Behavior`, `Block`, `Chain`, `Handling`) already exposes the structural data required by the heuristic. An axiom that needs types declared in other files or packages receives the `artifact.Project`.
2. If new structural metadata is needed, add it to `artifact` in a language-agnostic way and update `dialects/golang/golang.go` + `golang_test.go` to populate it.

### Step 3: Implement the Vertical Slice (`governance/axioms/<category>/<single_word>/`)
1. Create a **single-word lowercase Go package** (e.g., `cohesion`, `collections`, `complexity`, `boundaries`).
2. Follow the Aggregate vertical-slice structure:
   - Aggregate Root (policy/threshold struct, e.g., `Limit`, `Ceiling`, `Boundary`)
   - Value Object (`Breach` or `Exposure` with a token-efficient `Guidance() string` method)
   - Action (`Detect(...)` pure function)
3. Write comprehensive table-driven unit tests in `detect_test.go` covering compliant cases, violations, and edge cases.

### Step 4: Wire & Verify
1. Register the axiom in `governance/compliance/auditing/audit/docket.go`: on the `fileBench` when it judges one Artifact on its own, on the `projectBench` when it needs the Project. The `Breach` carries no axiom id: the bench records each Violation under the package's `Axiom` constant. `knowledge/embed.go` already embeds every `knowledge/<category>/*.md`, and `catalog_test.go` fails until the spec and the implementation both exist.
2. If the axiom has parameters, read them in `governance/compliance/auditing/charter` and list in the spec only the parameters that are read.
3. Add an end-to-end case to `governance/compliance/auditing/audit` that audits real Go source.
4. Run `go test -race -cover ./...`, `make lint` and `make dogfood`.
5. Run `./bin/strictly explain <category>/<axiom-slug>`.
6. Review the documentation as described in `AGENTS.md` ("Documentation review").

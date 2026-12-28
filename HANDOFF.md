# HANDOFF.md — Agent State Transfer & Parallel Delegation

## 1. Current Repository State
- **Module:** `github.com/diurnel/strictly` (Go 1.27+, `CGO_ENABLED=0`). One dependency: `go.yaml.in/yaml/v3`, pure Go.
- **Checks that must pass:** `go test -race ./...`, `make lint` (golangci-lint: complexity budget of 10 cyclomatic and 10 cognitive, dependency direction between packages, correctness, idiom, doc comments and formatting) and `make dogfood` (Strictly auditing itself). `make check` runs all of them with `go vet`. The `pre-commit` hook in `.githooks` runs the last two; enable it with `make install-githooks`.
- **Implemented axioms:**
  - `demeter/train-wreck` — `governance/axioms/demeter/trust`.
  - `calisthenics/one-level-indentation` — `governance/axioms/calisthenics/indentation`.
  - `calisthenics/no-else` — `governance/axioms/calisthenics/branching`.
  - Opt-in, off until enabled: `calisthenics/wrap-primitives` (`primitives`), `calisthenics/no-abbreviations` (`naming`), `calisthenics/small-entities` (`size`), `calisthenics/max-instance-variables` (`state`), `calisthenics/no-getters-setters` (`encapsulation`), each under `governance/axioms/calisthenics/`.
  - `calisthenics/first-class-collections` — `governance/axioms/calisthenics/collections`, with a default and a restrictive level.
- **Audit:** `governance/compliance/auditing` holds `audit` (the process), `charter` (`.strictly.yaml`), `catalog` (the embedded specifications) and `verdict`. Types are resolved across files and packages through `artifact.Project`. A file that cannot be inspected is an Omission, and an audit with omissions is not an approval.
- **CLI:** `check [path] [--axioms=... | --only=...] [--format=human|agent] [--diff[=files|new]] [--since=<commit>] [--fail-on=error|warning | --fail-on-warning]`, `explain <axiom-id>` and `axioms`. Exit codes: `0` approved, `1` rejected, `2` error or incomplete.
- **Object Calisthenics:** all nine rules are covered; rules 3, 6, 7, 8 and 9 are opt-in, and rule 5 is the train wreck.

---

## 2. Ubiquitous Language Quick Reference
`GLOSSARY.md` is the source of truth; use its terms and avoid the synonyms it lists. Never use technical suffixes (`Service`, `Handler`, `Parser`, `Engine`, `DTO`, `VO`). Always use single-word Go packages. The terms met most often in the code:
- `Artifact`: Normalized representation of a source file (`governance/inspection/anatomy/artifact`).
- `Behavior`: Function or method belonging to an `Artifact`.
- `Chain`: Sequence of `Hops` (calls and field reads) from an `Initiator`, evaluated for stranger depth through the types the `Project` resolves.
- `Block`: Control structure that opens a level of nesting.
- `Handling`: Mutation, iteration or aggregation applied to a collection field.
- `Project`: The code an audit may consult to resolve types, ending where external libraries begin.
- `Boundary` / `Ceiling` / `Policy` / `Custody`: Aggregate roots defining design thresholds.
- `Verdict`: Final judgment: approved, rejected with `Violations` whose `Severity` reaches the threshold, or incomplete with `Omissions`.
- `Severity`: How much a `Violation` weighs: `error`, `warning` or `notice`.
- `Charter`: The terms a project sets for its audits in `.strictly.yaml`.
- `Dialect`: Language-specific translator (`dialects/golang`, future `dialects/typescript`, `dialects/python`).

---

## 3. Ready-to-Delegate Work Packages (Parallelizable)

Other agents can pick up any of the following isolated workstreams without merge conflicts:

### Workstream A: Multi-Language Support via WebAssembly (`dialects/treesitter` + `dialects/typescript`)
- **Goal:** Add TypeScript support while preserving `CGO_ENABLED=0`.
- **Approach:** Use pure Go WASM runtime to execute the official Tree-sitter TypeScript WASM grammar and map classes, fields, methods, control blocks, call chains and collection handlings into `artifact.Artifact`. The audit is wired to the Go dialect only: file discovery, package identity and project reach live in `dialects/golang` and `governance/compliance/auditing/audit` and need a seam first.
- **Acceptance Criteria:** `dialects/typescript/typescript_test.go` passes with `CGO_ENABLED=0 go test -race ./...`.

### Workstream B: Architectural Boundary Axiom (`governance/axioms/architecture/layers`)
- **Goal:** Enforce Clean Architecture / DDD dependency rules (e.g., `governance/` must NEVER import `dialects/` or `cmd/`).
- **Approach:**
  1. Write `knowledge/architecture/layer-boundaries.md`.
  2. Use the imports of an `artifact.Artifact` (`AllImports`) and its `Package`, which the Go dialect and the audit already populate.
  3. Implement `governance/axioms/architecture/layers`, reading layer rules from `.strictly.yaml` through `charter`.

### Workstream C: Complexity Metrics (`governance/axioms/complexity/cyclomatic` & `cognitive`)
- **Goal:** Implement deterministic McCabe Cyclomatic Complexity and SonarSource Cognitive Complexity (penalizing nested control blocks) using `artifact.Block`.
- **Approach:** Write academic specs in `knowledge/complexity/` first, then implement `O(N)` evaluators over the blocks of each `Behavior` (`AllBlocks`). `Block` does not record boolean operators or the number of `case` clauses, which both metrics count.
- **Today:** Strictly's own code is held to these two metrics by golangci-lint (`make lint`), not by axioms.
- **Also today:** the dependency rules of Workstream B are enforced on Strictly's own code by `depguard` in `.golangci.yml`.

### Workstream D: Thresholds & Git Diff Filtering (`.strictly.yaml` + `--diff`)
- **Done:** discovery and strict decoding of `.strictly.yaml`, `enabled` per axiom, the level and dedicated types of first-class collections, `max_depth` for chains and for nesting, `tests` to judge test files, and `strictly check --diff` to audit only the files that changed since the last commit.
- `--diff=new` reports only the violations a change brought, by also auditing the commit the change is counted from; `--since` names that commit, and `--only` enforces the named axioms alone.
- **Done:** a severity per axiom (`error`, `warning` or `notice`): `severity` under any axiom in `.strictly.yaml`, defaulting to the `default_severity` of its specification (`error` for every axiom today). An error rejects, a warning rejects only with `--fail-on=warning`, a notice never does; both output formats carry the severity of each violation.
- **Left (not implemented):** `--diff=new` matches a violation by its path, so a file renamed or moved since the base commit brings all its violations as new, old ones included. The same happens to every file under a renamed directory. Git already knows the renames (`git diff --find-renames --name-status <base>`): mapping each old path to its new one before the comparison would remove the limit. A file renamed and heavily edited in the same change may fall below Git's similarity threshold and still count as new.

### Workstream E: Remaining Object Calisthenics Rules
- **Done:** rules 3, 6, 7, 8 and 9 exist as opt-in axioms; `BOOTSTRAP.md`, section 3, lists them.
- **Done:** Strictly passes `calisthenics/no-getters-setters`, `calisthenics/no-abbreviations` and `calisthenics/max-instance-variables` with `max_fields: 5` (the axiom's default stays `2` for other projects), and its `.strictly.yaml` enables the three for its own audit (`make dogfood`), all with severity `error`.
- **Left:** Strictly does not pass the other two itself, `calisthenics/wrap-primitives` and `calisthenics/small-entities` (`./bin/strictly check . --axioms=all` reports what each one finds), and neither is enabled for its own audit.

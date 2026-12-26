# BOOTSTRAP.md — Strictly Architectural & Implementation Guide

## 1. Project Identity & Mission
**Repository:** `github.com/djurnel/strictly`  
**Description:** Deterministic architectural & design guardrail for AI-generated code. Enforce your standards in milliseconds and prevent architectural drift before the PR.

### Core Non-Negotiable Constraints
1. **Zero CGO (`CGO_ENABLED=0`):** Static cross-platform compilation using Go standard library (`go/ast`, `go/parser`) for Go and `wazero` (pure Go WebAssembly) for future multi-language Tree-sitter grammars.
2. **Low Memory & Millisecond Execution:** Bounded worker pools (`runtime.NumCPU()`), streaming file discovery, and `O(N)` single-pass AST/IR evaluation.
3. **Token-Optimized Agent Output:** `--format=agent` outputs strictly `<path>:<line>|<axiom-id>|<actionable-guidance>` (~15 tokens per violation).
4. **Spec-Driven Rule Engineering:** No axiom is implemented without a corresponding academic/technical Markdown spec in `knowledge/` embedded via `//go:embed`.
5. **Project Code Only:** An audit judges the code of the project and nothing else. External libraries (the standard library, dependencies, vendored trees) belong to another person, company or community: they are never read and never judged. Generated files are written by a program and are not judged either, and what a project is forced to write by their design (a field it must read, a chain of calls a builder demands) is not held against the project.

---

## 2. Architectural Style (DDD + Screaming Architecture + Vertical Slices)
- **Screaming Architecture:** Zero technical suffixes or layer names (`domain`, `application`, `infrastructure`, `service`, `repository`, `dto`, `parser`, `engine`). Every directory and type speaks the ubiquitous language of code governance.
- **Single-Word Go Packages:** Every package name MUST be a single lowercase word without underscores or camelCase (e.g., `artifact`, `trust`, `indentation`, `branching`, `collections`, `cohesion`, `verdict`, `catalog`, `audit`, `golang`).
- **Vertical Slices Hierarchy:**
  ```text
  DOMAIN (governance/)
  └── SUBDOMAIN (inspection/, axioms/, compliance/)
      └── BOUNDED CONTEXT (anatomy/, demeter/, calisthenics/, auditing/)
          ├── AGGREGATE (artifact/, trust/, indentation/, branching/, collections/, charter/, verdict/)
          │   ├── AGGREGATE ROOT
          │   ├── ENTITIES
          │   ├── VALUE OBJECTS
          │   └── ACTIONS (slices: inspect.go, detect.go, issue.go)
          ├── READ MODEL (catalog/)
          └── BUSINESS PROCESS (audit/: conduct.go, docket.go, reach.go)
  ```

---

## 3. Agreed Rule and Audit Behavior

Use [Object Calisthenics em Golang](https://eltonminetto.dev/post/2019-06-01-object-calisthenics-golang/#first-class-collections) as a reference, subject to the project-specific decisions below. In particular, the article does not recommend a two-field limit for Go; this project retains it as an opt-in rule.

### First-Class Collections

Implemented as `calisthenics/first-class-collections`. Its specification, `knowledge/calisthenics/first-class-collections.md`, is the source of truth; the decisions behind it are:

1. **Default:** A collection field may coexist with other fields. Initialization, replacement, `len` and `cap`, nil comparison, reads by index or key and delegation to the field are allowed. Mutations, aggregations and iteration belong to the dedicated collection type, not to an enclosing type or other caller, including operations through local aliases.
2. **Restrictive:** Apply the default-level checks and additionally require a direct collection field to be the struct's only field, even when it is not manipulated. This also applies to configured dedicated structs with auxiliary fields and to transport structs. A pointer to a direct slice is subject to the same isolation rule.

A defined collection type such as `type Items []Item` can serve as a dedicated collection type with its own methods. A type alias such as `type Items = []Item` does not create a dedicated type and counts as a direct collection for isolation. A struct whose only field is a collection is recognized automatically as dedicated; a dedicated struct with additional fields must be declared in project configuration. Configured structs are identified by Go import path and type name, and a configured type that does not exist in the project is rejected.

Collection declarations are resolved across files and packages within the project, including packages outside the audit target; external libraries are never read. Within a function, the analysis follows local aliases, range variables, indexed elements and the results of functions and methods declared in the project, respecting lexical scope. A field passed as an argument to a function or method of the project is followed through every function it is passed on to: what any of them does to that parameter counts at the call. A function that returns a collection field as it is yields it, so handling the result is handling the field. Package-level variables that hold a collection are judged like fields.

### Other Axioms

Not implemented yet. The decisions already taken:

- `calisthenics/max-instance-variables` is opt-in. When enabled, apply its `max_fields` limit (default `2`) universally to inspected types, without exceptions.
- `calisthenics/wrap-primitives` is opt-in. Detect direct predeclared primitive syntax, including pointers to primitives, but do not resolve primitive aliases. Check exported fields of exported structs and parameters of exported functions and methods, including methods on unexported receiver types. This syntactic rule also flags generic utility parameters.

### Configuration and Selection

- `.strictly.yaml` lives at the Git repository root. Outside a Git repository, it is looked up in the target directory, or the target file's directory.
- Without a configuration file, the built-in defaults apply. Configuration is written per axiom, under `axioms.<id>`: `enabled` for every axiom, plus `level` (`default` | `restrictive`) and `dedicated` (list of `<import path>.<TypeName>`) for first-class collections, and `max_depth` (default `1`) for the train wreck and for one level of indentation.
- `tests` (bool, default `false`), at the top of the file, makes the audit judge `_test.go` files too. They are left out by default. An external test package (`package cart_test`) is a package of its own: it may declare the same names as the package it tests.
- Decoding is strict: an unknown key, axiom, parameter or level, and a dedicated type that does not exist, are errors. Nothing is silently replaced by a default.
- An explicit `--axioms` selection replaces the configured selection and re-enables an explicitly selected axiom that the configuration disables. A category (`calisthenics`) selects every axiom under it. A selection that names no axiom is an error.
- **Not implemented:** the additive selection originally agreed (explicit `--axioms` adding to the configured selection, and `--axioms=all` including opt-in axioms). It only matters once opt-in axioms exist.

### Incomplete Audits

A file that cannot be read or parsed does not stop the audit. It becomes an Omission of the Verdict, with the file and the cause, and the remaining files are inspected. The same holds for a file read only to resolve types.

- An audit with omissions never reports `APPROVED`. With no violation it prints `INCOMPLETE` and exits `2`; with violations it prints `REJECTED`, exits `1`, and still lists the omissions.
- The count of inspected files excludes the omitted ones.
- A generated file, one that carries the line `// Code generated ... DO NOT EDIT.` before its package clause, is not judged and is not counted: nobody in the project wrote it. The types it declares are still read to resolve the code that uses them.
- A target with nothing to inspect (a path that holds no Go file, or only files the audit leaves out) is an error and exits `2`: an audit that judged nothing is never an approval.
- The human format writes omissions to stderr. The agent format writes them to stdout as `<path>:1|audit/incomplete|not inspected: <cause>`.
- Like the Go tool, the audit does not walk `vendor`, `node_modules`, `bin`, `testdata`, nor directories whose name starts with a dot or an underscore. The directory given as the target is always walked.

### Exit Codes

| Code | Meaning |
|---|---|
| `0` | Approved: everything was inspected and no violation was found |
| `1` | Rejected: at least one violation was found |
| `2` | Bad usage, an audit that could not run (a target with nothing to inspect included), or an incomplete audit with no violation |

Flags of `check` may come before or after the path.

### Changed Files Only

`strictly check --diff [path]` judges only the files under the path that changed since the last commit: modified, staged or not yet tracked, as Git reports them. It is meant for a pre-commit hook and for the loop of an AI agent.

- A changed file is judged whole, not only its changed lines. Types are still resolved across the Project.
- The same files are left out as in a full audit: tests (unless `tests: true`), generated files and the directories that are never walked.
- When nothing changed, the audit approves with `0 artifacts` and exits `0`.
- Outside a Git repository, or in one without a commit, it is an error and exits `2`.

### Known Gaps

- Each specification lists the blind spots of its own axiom.

---

## 4. Work Status

Done:

- The inspection model carries types, fields, imports, call chains, control blocks, collection handlings and function results; the `Project` resolves types across files and packages.
- Axioms: `demeter/train-wreck`, `calisthenics/one-level-indentation`, `calisthenics/no-else`, `calisthenics/first-class-collections`.
- The knowledge base is embedded and served by `catalog`; a test enforces 1:1 parity between specifications and implemented axioms.
- `.strictly.yaml`, incomplete audits and the exit codes above.
- Strictly passes its own audit (`make dogfood`) and golangci-lint (`make lint`: complexity budget, dependency direction between packages, correctness, idiom and doc comments); a `pre-commit` hook runs both.

Remaining Object Calisthenics rules, each needing its specification in `knowledge/calisthenics/` first:

| # | Rule | Notes |
|---|---|---|
| 3 | Wrap primitives (`calisthenics/wrap-primitives`) | Decisions above; `Behavior` must learn its parameters |
| 6 | Don't abbreviate | No decision yet; the least deterministic |
| 7 | Keep entities small | `TypeSpec.LineCount` exists; function and package sizes do not |
| 8 | Max instance variables (`calisthenics/max-instance-variables`) | Decisions above; the model already has the fields |
| 9 | No getters/setters | The dialect does not record method bodies at that level yet |

Rule 5 (one dot per line) is covered by `demeter/train-wreck`.

---
name: add-dialect
description: Add support for a new programming language dialect (e.g., TypeScript, Python, Rust, Java) while preserving CGO_ENABLED=0 and pure Go portability.
---

# Skill: Add a Programming Language Dialect

Use this skill when adding support for parsing and inspecting a new programming language.

## Technical Constraints
1. **Zero CGO (`CGO_ENABLED=0`):** Never import C-based Tree-sitter bindings (`go-tree-sitter`). All dialects MUST compile cleanly with `CGO_ENABLED=0` across Linux, macOS, and Windows.
2. **Pure Go Execution:** Use native Go AST libraries (for Go) or `wazero` (pure Go WebAssembly runtime) executing Tree-sitter `.wasm` grammars for external languages.
3. **Single-Word Package:** Place the dialect under `dialects/<language>/` using a single lowercase word (e.g., `dialects/typescript`, `dialects/python`, `dialects/rust`).

## Implementation Steps
1. **Translate Syntax to `artifact.Artifact`:**
   Implement `Inspect(path string, src []byte) (*artifact.Artifact, error)` mapping language constructs to:
   - `TypeSpec` & `FieldSpec` (distinguishing primitives vs collections).
   - `Behavior` (functions/methods and the initializers of package-level variables, named after the variable, `OwnerType`, `OwnerAlias`, and `ReturnType` so structural fluent interfaces `OwnerType == ReturnType` work automatically).
   - `Block` (`BlockIf`, `BlockLoop`, `BlockSwitch`, `BlockSelect`, `HasElse`, `ElseAt`, `ElseBranch`) for Object Calisthenics and complexity metrics. The clauses of a switch and the bodies of closures are not levels of their own; see `knowledge/calisthenics/one-level-indentation.md`.
   - `Chain` (`Initiator`, `IsPackageCall`, `Steps`, `Route`, `At`) for Law of Demeter: chains with a call, chains of two or more field reads, and the ones inside call arguments and closures. `Route` is the chain as an `Access`: the type it starts at and each hop written as a read (`wallet`) or a call (`Wallet()`).
   - `Handling` (`Kind`, `Subject`, `At`), `Intake` (what a behavior does to its own parameters), `Handover` (fields passed as arguments), `Forward` (parameters passed on), `Behavior.Yields` (the field or variable returned as it is), `Artifact.Variables` and the `Methods` of interfaces and `Behavior.Result` for First-Class Collections, plus `Artifact.Imports` and `PackageName` so the `Project` can resolve types across files. The functions of the language's standard library that walk or change a Collection they receive are the dialect's Toolkit (`dialects/golang/toolkit.go`): record a `Handling` for each Collection passed to one of them.
2. **Normalize Module/Package Imports:**
   Mark standard library or imported module prefixes with `IsPackageCall = true` so namespace calls (e.g., `os.path.join`, `Math.max`) do not trigger false Law of Demeter violations.
3. **Unit Tests (`<language>_test.go`):**
   Test type extraction, fluent method detection (`self`/`this` return), nested control blocks, `else` branches, and method call chains.
4. **Register Extension:**
   Wire the file extension(s) into `governance/compliance/auditing/audit` (`conduct.go` discovers the files, `docket.go` inspects them, `reach.go` reads the rest of the Project).

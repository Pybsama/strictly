# Strictly

Strictly is a deterministic design guardrail: it judges source code against named design principles and returns a verdict before the code reaches review.

## Judgment

**Audit**:
One run of Strictly over a target, ending in a **Verdict**.
_Avoid_: Scan, run, check (as a noun)

**Axiom**:
A named design principle that Strictly can check, backed by a written specification.
_Avoid_: Rule, check, linter

**Breach**:
A single occurrence of code contradicting an **Axiom**, described in that Axiom's own terms.
_Avoid_: Issue, finding, offense

**Violation**:
A **Breach** as recorded in a **Verdict**: where it occurred, which **Axiom** it contradicts, and how to resolve it.
_Avoid_: Error, problem

**Verdict**:
The final judgment of an audit: incomplete when any file could not be inspected, otherwise approved when it holds no **Violations** and rejected when it does.
_Avoid_: Result, report

**Omission**:
A file an **Audit** needed and could not inspect, recorded in the **Verdict** with its cause.
_Avoid_: Skipped file, warning, parse error

**Charter**:
The terms a project sets for its **Audits**: which **Axioms** apply and how strictly.
_Avoid_: Config, settings

**Project**:
The body of source code an audit may consult to understand its target, ending where external libraries begin.
_Avoid_: Repository, workspace

## Inspection

**Dialect**:
The translator of one programming language into **Artifacts**.
_Avoid_: Parser, driver, language plugin

**Artifact**:
One source file in the normalized form **Axioms** judge, free of the syntax of its language.
_Avoid_: File, AST, IR, module

**Behavior**:
A function or method of an **Artifact**.
_Avoid_: Function, routine

**Chain**:
A sequence of calls made one on the result of another, starting from one name.
_Avoid_: Call chain, pipeline

**Block**:
A control structure inside a **Behavior** that opens a level of nesting.
_Avoid_: Statement, scope, branch

**Handling**:
A mutation, iteration or aggregation that a **Behavior** applies to a **Collection** field.
_Avoid_: Operation, usage, access

## Design vocabulary

**Stranger**:
An object a **Behavior** reaches only through another object, at the far end of a **Chain**.
_Avoid_: Transitive dependency, indirect collaborator

**Fluent Interface**:
A type whose methods return the type itself, so a **Chain** over them never leaves the same object.
_Avoid_: Builder (when only the self-return is meant)

**Wrapped Primitive**:
A value whose type is declared by the project instead of being a language primitive, whether a named type over the primitive or a structure holding it.
_Avoid_: Value object (when only the typing is meant)

**Collection**:
A slice, map or array of any element type, other than raw bytes or runes.
_Avoid_: List, array (as generic words)

**First-Class Collection**:
A project type dedicated to one **Collection** that owns all behavior over it; a structure whose only field is a Collection is one automatically.
_Avoid_: Wrapper, collection class

**Direct Collection**:
A **Collection** held in a field without a project type of its own.
_Avoid_: Raw collection, bare slice

**Dedicated Struct**:
A structure accepted as a **First-Class Collection**: one whose only field is a **Direct Collection**, or one with auxiliary fields that the **Charter** declares.
_Avoid_: Wrapper struct, container

**Home**:
The one type allowed to perform a **Handling** on a given **Collection** field.
_Avoid_: Owner (the owner of the field may not be its Home)

# Strictly

Strictly is a deterministic design guardrail: it judges source code against named design principles and returns a verdict before the code reaches review.

## Judgment

**Audit**:
One run of Strictly over a target, ending in a **Verdict**.
_Avoid_: Scan, run, check (as a noun)

**Axiom**:
A named design principle that Strictly can check, backed by a written specification.
_Avoid_: Rule, check, linter

**Opt-in Axiom**:
An **Axiom** that stays off until a project switches it on in its **Charter** or names it for one **Audit**.
_Avoid_: Optional rule, extra check

**Breach**:
A single occurrence of code contradicting an **Axiom**, described in that Axiom's own terms.
_Avoid_: Issue, finding, offense

**Violation**:
A **Breach** as recorded in a **Verdict**: where it occurred, which **Axiom** it contradicts, its **Severity**, and how to resolve it.
_Avoid_: Error, problem

**Severity**:
How much a **Violation** weighs in the **Verdict**: an error rejects it, a warning rejects it only when the **Audit** fails on warnings, and a notice is reported and never rejects. Each **Axiom** has one, set by the **Charter** or, by default, by its specification.
_Avoid_: Level, priority, importance

**Verdict**:
The final judgment of an audit: rejected when it holds a **Violation** whose **Severity** reaches the failing threshold (errors by default), otherwise incomplete when any file could not be inspected, and approved when everything was.
_Avoid_: Result, report

**Omission**:
A file an **Audit** needed and could not inspect, recorded in the **Verdict** with its cause.
_Avoid_: Skipped file, warning, parse error

**Charter**:
The terms a project sets for its **Audits**: which **Axioms** apply, how strictly, and with which **Severity**.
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
A function or method of an **Artifact**, or the code that initializes one of its package-level variables.
_Avoid_: Function, routine

**Chain**:
A sequence of **Hops** taken one from the result of another, starting from one name.
_Avoid_: Call chain, pipeline

**Hop**:
One step of a **Chain**: a call made on a value, or a read of one of its fields.
_Avoid_: Link, segment, dot

**Data Structure**:
A struct that declares no method and embeds no type that has one: it exposes its data and has no **Behavior** to ask, so reading through it is not talking to a **Stranger**.
_Avoid_: DTO, value object, record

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

**Handover**:
A **Behavior** passing a **Collection** field as an argument to another Behavior, or calling a method on the field converted to another type of the project, which makes that Behavior responsible for every **Handling** it applies to it.
_Avoid_: Delegation (which is asking the Collection's own type to act), pass-through

**Toolkit**:
The functions of a language's standard library known to walk or change a **Collection** they receive, which makes passing a Collection field to one of them a **Handling**.
_Avoid_: Helpers, utilities, stdlib table

**Yield**:
A **Behavior** returning a **Collection** field or a package-level Collection as it is, or converted to another type of the project, so that whoever handles the result handles the Collection itself.
_Avoid_: Getter (a getter may return a copy), exposure

**Traffic**:
Everything a **Behavior** does with **Collections**: the **Handlings** it applies to fields, the **Handovers** it makes, what it does with the Collections it receives as parameters, and what it **Yields**.
_Avoid_: Usage, collection operations

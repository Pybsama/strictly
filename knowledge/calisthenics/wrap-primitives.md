---
id: calisthenics/wrap-primitives
category: calisthenics
default_severity: error
default_enabled: false
ir_requirements:
  - TypeSpec
  - FieldSpec
  - Behavior
  - Input
references:
  - "Bay, J. (2008). Object Calisthenics. In The ThoughtWorks Anthology. Pragmatic Bookshelf."
  - "Fowler, M. (2018). Refactoring: Improving the Design of Existing Code (Replace Primitive with Object)."
---

# Object Calisthenics #3: Wrap All Primitives and Strings

## 1. Abstract & Theoretical Foundation
- **Core Concept:** A primitive value that has a meaning in the domain (an amount, an email, an identifier) gets a type of its own. The type names the concept, holds its rules and stops one meaning from being passed where another is expected.
- **Mental Model (The Labelled Jar):** Flour, sugar and salt are all white powder. In unlabelled jars you find out which one you used when the cake is served. A label costs nothing and makes the mistake impossible to make quietly.
- **Why it matters for AI-generated code:** AI assistants reach for `string` and `int` everywhere, so a function ends as `Transfer(from, to string, amount, fee int)`. Arguments swapped at a call still compile, and the rules of each value are re-validated, or forgotten, at every use.

## 2. Deterministic Heuristic (Algorithm)
The axiom judges the public surface of a package, where a primitive leaks to every caller.
1. A **primitive** is a predeclared type written directly: `string`, `bool`, `byte`, `rune`, the integer types, `uintptr`, the floating-point types and the complex types. A pointer to one (`*int`) is the same primitive.
2. For each exported struct of the audited `artifact.Artifact`, inspect each exported field. **Violation Condition:** the field is declared with a primitive. Report at the field.
3. For each exported function and each exported method, inspect each parameter. **Violation Condition:** the parameter is declared with a primitive. Report at the parameter. A method is judged by its own name: an exported method of an unexported type is inspected.
4. **Complexity:** $O(N)$ over the fields and parameters declared in the file.

## 3. Known Exceptions & False Positives (Edge Cases)
These **MUST NOT** trigger a violation:
- **Unexported fields, and fields of unexported structs:** how a type stores its state is its own business.
- **Parameters of unexported functions and methods.**
- **Results:** what a function returns is not inspected.
- **Named types:** `type Email string` is the wrap the axiom asks for, wherever it is used.
- **Collections of primitives** (`[]string`, `map[string]int`) and **variadic parameters** (`...string`) are not a primitive written directly. A collection as a field is the business of `calisthenics/first-class-collections`.
- **`error`, `any` and interfaces** are not primitives.

Known blind spots, by design of the syntactic analysis:
- An alias or a defined type is not resolved: `type Text = string` hides the primitive from the axiom.
- The axiom does not know which primitives carry a meaning. A parameter that really is just a number (the `n` of a generic utility) is reported like any other.
- The parameters of function literals and of the methods an interface declares are not inspected.

## 4. Configuration Parameters
Configured in `.strictly.yaml` under `axioms`:

```yaml
axioms:
  calisthenics/wrap-primitives:
    enabled: true
```

- `enabled` (bool, default: `false`): the axiom is opt-in. It applies when the project sets `enabled: true`, or when the command line names it (`--axioms=calisthenics/wrap-primitives`, `--axioms=calisthenics` or `--axioms=all`).
- `severity` (`error` | `warning` | `notice`, default: `error`, the `default_severity` of the frontmatter): how much a violation weighs in the verdict. An `error` rejects the audit, a `warning` rejects it only with `--fail-on=warning`, and a `notice` is reported and never rejects.

## 5. Refactoring Guide (For AI Agents & Developers)
Declare a type for the concept, move the validation into the function that builds it, and take that type in the signature.

### ❌ Violation Example
```go
type Account struct {
    Email string // Violation: primitive in an exported field
}

func Transfer(from, to string, amount int) error { // Violation: three primitive parameters
    return nil
}
```

### ✅ Compliant Example
```go
type Email string

type AccountID string

type Money struct{ cents int }

type Account struct {
    Email Email
}

func Transfer(from, to AccountID, amount Money) error {
    return nil
}
```

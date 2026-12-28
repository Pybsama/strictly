---
id: calisthenics/small-entities
category: calisthenics
default_severity: error
default_enabled: false
ir_requirements:
  - TypeSpec
  - Behavior
  - Project
references:
  - "Bay, J. (2008). Object Calisthenics. In The ThoughtWorks Anthology. Pragmatic Bookshelf."
  - "Martin, R. C. (2008). Clean Code: A Handbook of Agile Software Craftsmanship (Classes Should Be Small). Prentice Hall."
---

# Object Calisthenics #7: Keep All Entities Small

## 1. Abstract & Theoretical Foundation
- **Core Concept:** No class over 50 lines and no package over 10 files. A type that fits on one screen has one responsibility that can be read at once; a package with few files has one purpose that its name can state.
- **Mental Model (The Toolbox):** A toolbox with a drawer for each kind of tool is used without thinking. A single deep chest holds the same tools, and every job starts by digging. Size is what forces the drawers to exist.
- **Why it matters for AI-generated code:** AI assistants add the next method to the type that is already open and the next file to the package that already exists. Nothing pushes back, so types and packages grow until no one can say what they are for.

## 2. Deterministic Heuristic (Algorithm)
1. **Type size:** for each `artifact.TypeSpec` of the audited `artifact.Artifact`, add the lines of its declaration to the lines of every method it declares, in any file of its package, each from its signature to the end of its body. The methods are found through the `Project`. **Violation Condition:** the sum is greater than `max_lines` (default `50`). Report at the type declaration.
2. **Package size:** count the files of the Artifact's package. **Violation Condition:** the count is greater than `max_files` (default `10`). Report once per package, at the first line of its first file in path order.
3. Test files and generated files are counted neither as files of the package nor for the methods they declare.
4. **Complexity:** $O(N)$ over the declarations of the package.

## 3. Known Exceptions & False Positives (Edge Cases)
These **MUST NOT** trigger a violation:
- **Blank lines and comments between declarations** are not counted: only the lines of the type declaration and of each method.
- **Package-level functions** belong to no type and do not count toward one.

Known blind spots:
- Comments and blank lines inside a declaration or a method body are counted as lines.
- A long package-level function is not reported by this axiom: its length is not an entity size. `calisthenics/one-level-indentation` judges its shape.
- The package is reported in its first file among the audited ones only when that file is the first of the package; when an audit targets other files of a large package (`--diff`, a single file), the package size is not reported.
- The methods a type receives from an embedded type are not counted.

## 4. Configuration Parameters
Configured in `.strictly.yaml` under `axioms`:

```yaml
axioms:
  calisthenics/small-entities:
    enabled: true
    max_lines: 50
    max_files: 10
```

- `enabled` (bool, default: `false`): the axiom is opt-in. It applies when the project sets `enabled: true`, or when the command line names it (`--axioms=calisthenics/small-entities`, `--axioms=calisthenics` or `--axioms=all`).
- `severity` (`error` | `warning` | `notice`, default: `error`, the `default_severity` of the frontmatter): how much a violation weighs in the verdict. An `error` rejects the audit, a `warning` rejects it only with `--fail-on=warning`, and a `notice` is reported and never rejects.
- `max_lines` (int, default: `50`): the most lines a type may have, its methods included. A value below `1` is rejected.
- `max_files` (int, default: `10`): the most files a package may have. A value below `1` is rejected.

## 5. Refactoring Guide (For AI Agents & Developers)
Group the methods of the type by the fields they use. Each group that leaves the others alone is a type waiting to be extracted. Split a package along the same lines: the files that import each other stay together.

### ❌ Violation Example
```go
// Violation: type 'Order' with its methods has 180 lines.
type Order struct { /* lines, customer, payment, shipping */ }

func (o *Order) AddLine(...)      { /* ... */ }
func (o *Order) Charge(...)       { /* ... */ }
func (o *Order) Refund(...)       { /* ... */ }
func (o *Order) ShippingLabel()   { /* ... */ }
```

### ✅ Compliant Example
```go
type Order struct {
    lines   Lines
    payment Payment
}

type Lines []Line          // adding and totalling

type Payment struct{ ... } // charging and refunding

type Shipment struct{ ... } // labels and tracking
```

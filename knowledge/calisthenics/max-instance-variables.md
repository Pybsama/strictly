---
id: calisthenics/max-instance-variables
category: calisthenics
default_severity: error
default_enabled: false
ir_requirements:
  - TypeSpec
  - FieldSpec
references:
  - "Bay, J. (2008). Object Calisthenics. In The ThoughtWorks Anthology. Pragmatic Bookshelf."
  - "Martin, R. C. (2008). Clean Code: A Handbook of Agile Software Craftsmanship (Cohesion). Prentice Hall."
---

# Object Calisthenics #8: No Classes With More Than Two Instance Variables

## 1. Abstract & Theoretical Foundation
- **Core Concept:** A type holds at most two instance variables. Every further field is a sign that the type gathers more than one concept, and that some of its fields change together and deserve a type of their own.
- **Mental Model (The Glove Compartment):** A glove compartment that holds the manual and the registration is easy to use. One that also holds receipts, cables, sunglasses and a flashlight makes every search a rummage. Small containers, each named after what they hold, are found by name instead.
- **Why it matters for AI-generated code:** AI assistants grow a struct one field at a time, feature after feature. No single addition looks wrong, and the type ends as a bag of loosely related data that every method touches a different half of.

## 2. Deterministic Heuristic (Algorithm)
1. Traverse every `artifact.TypeSpec` of the audited `artifact.Artifact` whose underlying type is a struct.
2. Count its declared fields. A declaration with several names (`a, b int`) counts one field per name, and an embedded field counts as one.
3. **Violation Condition:** if the count is greater than `max_fields` (default `2`), emit a violation at the type declaration.
4. **Complexity:** $O(N)$ over the fields declared in the file.

## 3. Known Exceptions & False Positives (Edge Cases)
The limit applies to every inspected struct, without exceptions: transport structs, configuration structs and options structs are judged like any other. A project that accepts a larger number raises `max_fields`.

These **MUST NOT** trigger a violation:
- **Types that are not structs:** defined types over a collection, a function, an interface or a primitive declare no field.
- **Anonymous structs** written inside a function or as the type of a field are not type declarations and are not inspected.

Known blind spots:
- The fields a struct receives from an embedded type are not counted; the embedded type counts as one field.

## 4. Configuration Parameters
Configured in `.strictly.yaml` under `axioms`:

```yaml
axioms:
  calisthenics/max-instance-variables:
    enabled: true
    max_fields: 2
```

- `enabled` (bool, default: `false`): the axiom is opt-in. It applies when the project sets `enabled: true`, or when the command line names it (`--axioms=calisthenics/max-instance-variables`, `--axioms=calisthenics` or `--axioms=all`).
- `severity` (`error` | `warning` | `notice`, default: `error`, the `default_severity` of the frontmatter): how much a violation weighs in the verdict. An `error` rejects the audit, a `warning` rejects it only with `--fail-on=warning`, and a `notice` is reported and never rejects.
- `max_fields` (int, default: `2`): the most fields a struct may declare. A value below `1` is rejected.

## 5. Refactoring Guide (For AI Agents & Developers)
Find the fields that change together or are always passed together, and give them a type that names what they are. Move the behavior that only touches them onto that type.

### ❌ Violation Example
```go
type Customer struct { // Violation: 4 instance variables
    first  string
    last   string
    street string
    city   string
}
```

### ✅ Compliant Example
```go
type Name struct {
    first string
    last  string
}

type Address struct {
    street string
    city   string
}

type Customer struct {
    name    Name
    address Address
}
```

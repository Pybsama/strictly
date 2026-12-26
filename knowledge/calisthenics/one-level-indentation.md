---
id: calisthenics/one-level-indentation
category: calisthenics
default_severity: warning
ir_requirements:
  - Behavior
  - ControlBlock
references:
  - "Bay, J. (2008). Object Calisthenics. In The ThoughtWorks Anthology: Essays on Software Technology and Innovation. Pragmatic Bookshelf."
---

# Object Calisthenics #1: Only One Level of Indentation Per Method

## 1. Abstract & Theoretical Foundation
- **Core Concept:** Every method or function should contain at most one level of control-flow indentation (a single `if`, `for`, `while`, or `switch` block).
- **Mental Model (The Arrow Anti-Pattern):** Deeply nested blocks form an "arrowhead" (`>>>`) pointing to the right. Each indentation level forces the human reader—or LLM—to hold another active boolean condition in working memory, exponentially increasing cognitive load and hiding multiple responsibilities inside a single routine.
- **Why it matters for AI-generated code:** LLMs frequently solve edge cases by wrapping existing logic in another `if` or `for` block instead of extracting cohesive, well-named helper methods.

## 2. Deterministic Heuristic (Algorithm)
1. Inspect every `artifact.Behavior` (function or method) in an `artifact.Artifact`.
2. Traverse its `ControlBlock` tree starting at depth `0` (the behavior body itself).
3. Each nested control structure (`if`, `for`, `switch`, `select`) increments `depth` by `1`.
4. **Violation Condition:** If `depth > max_depth` (default `1`), emit a violation at the offending block's location.
5. **Note on `else if`:** Chained `else if` branches stay at the same logical decision level as the parent `if` unless a new block is nested inside them.

## 3. Refactoring Guide (For AI Agents & Developers)
Apply **Extract Method** (Composing Methods): give each nested loop or conditional block a descriptive name that reveals *what* it does rather than *how* it iterates.

### ❌ Violation Example
```go
func ProcessOrders(orders []Order) {
    for _, o := range orders {          // depth 1
        if o.IsPaid() {                 // depth 2 -> Violation!
            o.Ship()
        }
    }
}
```

### ✅ Compliant Example
```go
func ProcessOrders(orders []Order) {
    for _, o := range orders {          // depth 1
        shipIfPaid(o)
    }
}

func shipIfPaid(o Order) {
    if o.IsPaid() {                     // depth 1
        o.Ship()
    }
}
```

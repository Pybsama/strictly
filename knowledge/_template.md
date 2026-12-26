---
id: <category>/<rule-name>
category: <category>
default_severity: warning # error | warning | info
ir_requirements:
  - <Required IR struct/field, e.g., CallChain, Block, TypeDecl>
references:
  - "<Author(s) (Year). Title. Publication/Publisher.>"
---

# <Rule Human-Readable Name>

## 1. Theoretical Foundation & Motivation
- **Core Concept:** Formal definition of the principle or metric.
- **Why it matters (especially for AI-generated code):** Explain the structural failure mode this prevents (e.g., tight coupling, high cognitive load, hidden dependencies).

## 2. Deterministic Heuristic (Algorithm)
Step-by-step specification of how the rule evaluates the language-agnostic `pkg/ir` nodes.
1. Target IR nodes inspected (e.g., `ir.FuncDecl` -> `ir.Block` -> `ir.CallChain`).
2. Exact mathematical or structural condition that triggers a violation.
3. Complexity target (must be $O(N)$ relative to AST/IR nodes).

## 3. Known Exceptions & False Positives (Edge Cases)
Explicitly list patterns that look similar syntactically but **MUST NOT** trigger a violation (or require configurable flags):
- **Exception 1:** Description and rationale.
- **Exception 2:** Description and rationale.

## 4. Configuration Parameters
List configurable thresholds exposed in `strictly.yaml`:
- `enabled` (bool, default: `true`)
- `<param_name>` (<type>, default: `<value>`): Description.

## 5. Refactoring Guide (For AI Agents & Developers)
Concise, actionable pattern showing how to resolve the violation without altering behavior.

### ❌ Violation Example
```<lang>
// Minimal snippet demonstrating the anti-pattern
```

### ✅ Compliant Example
```<lang>
// Minimal snippet demonstrating the refactored design
```


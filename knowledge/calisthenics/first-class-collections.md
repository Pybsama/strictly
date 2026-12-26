---
id: calisthenics/first-class-collections
category: calisthenics
default_severity: warning
ir_requirements:
  - TypeSpec
  - FieldSpec
  - Reference
  - Behavior
  - Handling
  - Project
references:
  - "Bay, J. (2008). Object Calisthenics. In The ThoughtWorks Anthology. Pragmatic Bookshelf."
  - "Fowler, M. (2018). Refactoring: Improving the Design of Existing Code (Encapsulate Collection)."
  - "Minetto, E. (2019). Object Calisthenics em Golang. https://eltonminetto.dev/post/2019-06-01-object-calisthenics-golang/"
---

# Object Calisthenics #4: First-Class Collections

## 1. Abstract & Theoretical Foundation
- **Core Concept:** A **Collection** (a slice, map or array of any element type, other than raw bytes or runes) gets a type of its own, a **First-Class Collection**, and every behavior over that Collection (adding, removing, sorting, filtering, totalling, walking each element) lives on that type. Nobody else reaches inside.
- **Mental Model (The Librarian):** In a library you do not walk into the stacks and reshelve books yourself. You ask the librarian, who knows the ordering rules, the lending limits and which shelf is full. A struct that appends to, sorts and loops over its own raw slice next to unrelated fields is a reading room where every visitor reshelves books: the rules of the Collection end up scattered across every caller.
- **Why it matters for AI-generated code:** AI assistants reach for a bare `[]Item` field and write the loop wherever the data is needed. Each new feature adds another `for _, item := range c.items` in another method, so invariants (no duplicates, a size limit, an ordering) have no single place to live and silently diverge.

## 2. Deterministic Heuristic (Algorithm)

### 2.1 Vocabulary
- **Direct Collection:** a field whose declared type is a slice, map or array literal, a pointer to one, or a type alias (`type Items = []Item`) that resolves to one. `[]byte`, `[]rune` and arrays of them are raw text, not Collections.
- **Defined Collection type:** a defined type over a Collection (`type Items []Item`). It is a First-Class Collection.
- **Dedicated struct:** a struct whose only field is a Direct Collection (recognized automatically), or a struct with auxiliary fields that the project declares in `dedicated`.
- **Home of a Collection field:** the one type allowed to handle it.
  - Field of a Defined Collection type: that type.
  - Direct Collection field of a Dedicated struct: that struct.
  - Direct Collection field of any other struct: none.
- **Handling:** an operation that mutates, iterates or aggregates a field:
  - *Mutation:* `append(f, ...)`, `f[k] = v`, `f[k] += v`, `f[k]++`, `delete(f, k)`, `clear(f)`, `copy(f, src)`, `f = f[a:b]`, and the mutating functions of `slices`, `maps` and `sort` (`Sort`, `SortFunc`, `Reverse`, `Insert`, `Delete`, `Compact`, `Copy`, ...).
  - *Iteration:* `for ... range f`, `for ... range f[a:b]`, `for range len(f)`, and `for i := 0; i < len(f); i++`.
  - *Aggregation:* any other function of `slices`, `maps` or `sort` that receives `f` (`Contains`, `Index`, `Max`, `Keys`, ...).

### 2.2 Default level (`level: default`)
1. For each `Behavior`, take its `Handling` list. Each Handling names a subject: where a value comes from (the type of a variable, or the function that returned it) and a path of steps that ends at a field (`c.items`, `order.cart.items`). A step is a field name, an element of a Collection (`orders[i]`, a `range` variable) or the result of a method (`repo.Cart()`).
2. Resolve the subject through the `Project`, one step at a time: a field must belong to the struct reached so far, an element must come from a Collection whose element type is declared in the Project, and a method must be declared on the type reached so far. A subject that cannot be resolved is skipped.
3. If the final field is not a Collection, skip it.
4. **Violation Condition:** the field is a Collection and the Behavior is not a method of the field's Home. Report at the Handling's location.

### 2.3 Restrictive level (`level: restrictive`)
Apply the default level, and additionally:
5. For each struct in the audited `Artifact`, **Violation Condition:** the struct has a Direct Collection field and more than one field. Report at the field's location, whether or not the Collection is handled anywhere. A struct declared in `dedicated` and a transport struct are not exempt.

### 2.4 Resolution
- Type declarations are resolved across files and packages of the Project by import path and type name. Packages outside the audit target are read when the target depends on them. External libraries are never read: a type that lives outside the Project is unresolved and is not treated as a Collection.
- Variable types are inferred syntactically within one function: the receiver, parameters, named results, `var x T`, `x := T{}`, `x := &T{}`, `x := new(T)`, `x := make(T, n)`, and package-level variables declared in the same file.
- Simple local aliases are followed: after `items := c.items`, `p := &c.items` or `cart := o.cart`, operations on `items`, `*p` or `cart.items` count as operations on the original field. An alias ends when the variable is assigned something else.
- **Elements:** the value variable of a `range`, an indexed element (`orders[i]`) and a map lookup (`v, ok := byName[k]`) stand for an element of the Collection, whether it is a field, a variable or a parameter. `for _, o := range orders { o.lines = append(o.lines, l) }` handles `Order.lines`.
- **Results:** a call stands for what it returns, taken from the declaration of the function or method in the Project: `repo.Cart().items`, `cart := load()`, `cart, err := repo.Find()` (the first result). A conversion (`Cart(x)`) stands for the type it converts to.
- **Scopes:** a name declared inside a block, a statement header or a function literal shadows the outer name only until that scope ends. An assignment (`=`) inside a block or a closure changes the outer variable.
- **Complexity:** $O(N)$ over the nodes of each audited file, plus one read of each Project package the target depends on.

## 3. Known Exceptions & False Positives (Edge Cases)
These **MUST NOT** trigger a violation:
- **Size and emptiness reads:** `len(f)`, `cap(f)`, `f == nil`.
- **Point reads:** `f[i]`, `f[key]`, `v, ok := f[key]` and slicing reads such as `f[1:]` that are not assigned back to `f`.
- **Initialization and replacement:** composite literals (`Cart{items: xs}`), `f = nil`, `f = make(...)`, `f = []T{}` and `f = other`.
- **Delegation:** calling a method on the field (`c.items.Add(x)`) is the intended design.
- **Raw text:** `[]byte`, `[]rune` and arrays of them.
- **Handing the field over whole:** returning `f` or passing it to a function outside `slices`, `maps` and `sort`.

Known blind spots, by design of the syntactic analysis:
- A Collection reached through a variable whose type is not written in the function is not resolved: the result of a call through a function value, a channel receive, a type assertion, the variable of a `range` over an iterator function, or a Collection of Collections (`[][]Order`).
- The result of a method is resolved only when the method is declared on the type itself: methods promoted from an embedded type, methods of an interface and methods of generic instantiations are not followed.
- Manipulation inside an auxiliary function that receives the Collection as an argument is not traced.
- Package-level functions, including constructors, are not methods of the Home: build the Collection with a composite literal or a method.
- Collections held in local variables and parameters are out of scope; the axiom judges fields.

## 4. Configuration Parameters
Configured in `.strictly.yaml` under `axioms`:

```yaml
axioms:
  calisthenics/first-class-collections:
    enabled: true
    level: restrictive
    dedicated:
      - github.com/acme/shop/cart.Cart
```

- `enabled` (bool, default: `true`)
- `level` (`default` | `restrictive`, default: `default`): an unknown level is rejected.
- `dedicated` (list of `<import path>.<TypeName>`, default: empty): structs with auxiliary fields that the project accepts as the Home of their Direct Collection fields. An entry that does not name a type declared in the Project is rejected. Requires a Go module, since types are identified by import path.

## 5. Refactoring Guide (For AI Agents & Developers)
Move the Collection into a type of its own and move every loop, append and lookup rule onto that type. The former owner asks the Collection instead of walking it.

### ❌ Violation Example
```go
type Cart struct {
    owner string
    items []Item
}

func (c *Cart) Add(item Item) {
    c.items = append(c.items, item) // Violation: mutation outside a First-Class Collection
}

func (c *Cart) Total() int {
    total := 0
    for _, item := range c.items { // Violation: iteration outside a First-Class Collection
        total += item.Price
    }
    return total
}
```

### ✅ Compliant Example
```go
type Items []Item

func (i Items) With(item Item) Items { return append(i, item) }

func (i Items) Total() int {
    total := 0
    for _, item := range i {
        total += item.Price
    }
    return total
}

type Cart struct {
    owner string
    items Items
}

func (c *Cart) Add(item Item) { c.items = c.items.With(item) }
func (c *Cart) Total() int    { return c.items.Total() }
```

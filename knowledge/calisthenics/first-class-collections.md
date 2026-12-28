---
id: calisthenics/first-class-collections
category: calisthenics
default_severity: error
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
- **Package-level Collection:** a package-level variable that holds a Collection is judged like a field. Its Home is its Defined Collection type when it has one; a Direct Collection held in a package-level variable has no Home.
- **Handling:** an operation that mutates, iterates or aggregates a field:
  - *Mutation:* `append(f, ...)`, `f[k] = v`, `f[k] += v`, `f[k]++`, `delete(f, k)`, `clear(f)`, `copy(f, src)`, `f = f[a:b]`, and passing `f` as the first argument of a mutating function of the Toolkit.
  - *Iteration:* `for ... range f`, `for ... range f[a:b]`, `for range len(f)`, and `for i := 0; i < len(f); i++`.
  - *Aggregation:* passing `f` to any other function of the Toolkit, or to a mutating one in another position (`maps.Copy(dst, f)` reads `f`).
- **Toolkit:** the functions of the standard library known to walk or change a Collection they receive. They are the only functions outside the Project whose effect on an argument is known:

  | Package | Mutate their first argument | Read the Collections they receive |
  |---|---|---|
  | `slices` | `Sort`, `SortFunc`, `SortStableFunc`, `Reverse`, `Insert`, `Delete`, `DeleteFunc`, `Compact`, `CompactFunc`, `Replace`, `Grow`, `Clip`, `AppendSeq` | every other function |
  | `maps` | `Copy`, `DeleteFunc`, `Insert`, `Clear` | every other function |
  | `sort` | `Sort`, `Stable`, `Slice`, `SliceStable`, `Strings`, `Ints`, `Float64s` | every other function |
  | `strings`, `bytes` | none | `Join` |
  | `errors`, `path`, `path/filepath` | none | `Join` |

  `golang.org/x/exp/slices` and `golang.org/x/exp/maps` are read as `slices` and `maps`. The wrappers of `sort` (`sort.IntSlice(f)`, `sort.StringSlice(f)`, `sort.Float64Slice(f)`, `sort.Reverse(...)`) are looked through and are not Handlings on their own: `sort.Sort(sort.Reverse(sort.IntSlice(f)))` mutates `f`. A package is recognized by its import path, under whatever name the file imports it.

- **Handover:** passing a field as an argument to a function or method declared in the Project (`sortItems(c.items)`, `report.Add(c.items)`). When the callee applies a Handling to the parameter that receives the field, the Handover counts as that Handling, performed by the callee: by its receiver type when it is a method, by nobody when it is a package-level function. A callee that passes the parameter on to another function hands it over in turn, and whoever finally handles it is the performer.
- **Yield:** a function or method that returns a Collection field or a Package-level Collection as it is (`func (c *Cart) Items() []Item { return c.items }`) yields it. The result of the call stands for the Collection itself, so handling the result is handling the Collection: `for _, i := range c.Items()` iterates `Cart.items`. Returning a copy (`slices.Clone(c.items)`) yields nothing.

- **Behavior:** a function, a method, or the initializer of a package-level variable, named after the variable. A variable initialized with a function literal (`var handle = func(c *Cart) { ... }`) is read as the function it holds, parameters and results included; any other initializer (a table of handlers) is a Behavior with no parameters. An initializer is not a method of any Home.

### 2.2 Default level (`level: default`)
1. For each `Behavior`, take its `Handling` list. Each Handling names a subject: where a value comes from (the type of a variable, a package-level variable, or the function that returned it) and a path of steps (`c.items`, `order.cart.items`, `c.Items()`). A step is a field name, an element of a Collection (`orders[i]`, a `range` variable) or the result of a method (`repo.Cart()`). The subject ends at a field, at a Package-level Collection or at a call that yields one of them.
2. Resolve the subject through the `Project`, one step at a time: a field must belong to the struct reached so far, an element must come from a Collection whose element type is declared in the Project, and a method must be declared on the type reached so far, on a type it embeds or, for its result, on an interface of the Project. A subject that cannot be resolved is skipped.
3. If the final field is not a Collection, skip it.
4. **Violation Condition:** the field is a Collection and the Behavior is not a method of the field's Home. Report at the Handling's location.
5. For each Handover of the `Behavior`, resolve the callee and the field through the `Project`, and follow the parameter through every function it is passed on to. **Violation Condition:** the field is a Collection, and some function along the way handles the parameter that receives it without being a method of the field's Home. Report once at the call, naming the callee, with the strongest such Handling (mutation, then iteration, then aggregation). `a.items.Merge(b.items)` is compliant when `Merge` is a method of the Home of `b.items`.

### 2.3 Restrictive level (`level: restrictive`)
Apply the default level, and additionally:
6. For each struct in the audited `Artifact`, **Violation Condition:** the struct has a Direct Collection field and more than one field. Report at the field's location, whether or not the Collection is handled anywhere. A struct declared in `dedicated` and a transport struct are not exempt.

### 2.4 Resolution
- Type declarations are resolved across files and packages of the Project by import path and type name. Packages outside the audit target are read when the target depends on them. External libraries are never read: a type that lives outside the Project is unresolved and is not treated as a Collection.
- Variable types are inferred syntactically within one function: the receiver, parameters, named results, `var x T`, `x := T{}`, `x := &T{}`, `x := new(T)`, `x := make(T, n)`, a type assertion (`x := v.(T)`), a receive from a channel (`x := <-queue`, or the variable of a `range` over it), a call through a variable declared with a function type (`load func() *Cart`, `load := func() *Cart { ... }`), and package-level variables declared in the same file.
- Simple local aliases are followed: after `items := c.items`, `p := &c.items` or `cart := o.cart`, operations on `items`, `*p` or `cart.items` count as operations on the original field. An alias ends when the variable is assigned something else.
- **Elements:** the value variable of a `range`, an indexed element (`orders[i]`) and a map lookup (`v, ok := byName[k]`) stand for an element of the Collection, whether it is a field, a variable or a parameter. `for _, o := range orders { o.lines = append(o.lines, l) }` handles `Order.lines`. A Collection of Collections is followed level by level (`[][]Order`, `map[string][]Order`).
- **Iterators:** a `range` over a function that returns `iter.Seq[T]` gives its variable the type `T`, and over `iter.Seq2[K, V]` gives its second variable the type `V`. An iterator written without the names of package `iter` is read the same way: `func(yield func(T) bool)` delivers `T`, and `func(yield func(K, V) bool)` delivers pairs of `V`. A channel (`chan T`) delivers `T` to the variable of a `range` and to a receive.
- **Type parameters:** in a value of a generic type written with its arguments (`Stack[Order]`, `Pair[string, Order]`), a field or a method result declared as a type parameter stands for the argument: `Pop() T` returns an `Order`, and `items []T` holds `Order`s. A method may name the parameters differently from the type (`func (s *Stack[E]) Pop() E`). The first two arguments are followed, when they are named types.
- **Results:** a call stands for what it returns, taken from the declaration of the function or method in the Project: `repo.Cart().items`, `cart := load()`, `cart, err := repo.Find()` (the first result). A conversion (`Cart(x)`) stands for the type it converts to.
- **Scopes:** a name declared inside a block, a statement header or a function literal shadows the outer name only until that scope ends. An assignment (`=`) inside a block or a closure changes the outer variable.
- **Parameters:** inside the callee of a Handover, the parameter is followed like a field: through slicing, pointers and local aliases (`xs := items`), within lexical scope. A parameter passed on to another function of the Project is followed there too, up to 8 calls deep.
- **Complexity:** $O(N)$ over the nodes of each audited file, plus one read of each Project package the target depends on.

## 3. Known Exceptions & False Positives (Edge Cases)
These **MUST NOT** trigger a violation:
- **Size and emptiness reads:** `len(f)`, `cap(f)`, `f == nil`.
- **Point reads:** `f[i]`, `f[key]`, `v, ok := f[key]` and slicing reads such as `f[1:]` that are not assigned back to `f`.
- **Initialization and replacement:** composite literals (`Cart{items: xs}`), `f = nil`, `f = make(...)`, `f = []T{}` and `f = other`.
- **Delegation:** calling a method on the field (`c.items.Add(x)`) is the intended design.
- **Raw text:** `[]byte`, `[]rune` and arrays of them.
- **Handing the field over whole:** returning `f`, or passing it to a function that does not handle it: one that only stores it, measures it, reads it by index or passes it on.

Known blind spots, by design of the syntactic analysis:
- A Collection reached through a variable whose type is not written in the function is not resolved: the result of a call through a function value that was not declared with its type (`load := repo.Load`), or the variable of a `range` over an iterator that is not written as `iter.Seq` or `iter.Seq2`.
- Type parameters are followed only for a type written with its arguments. A generic function (`Map[Order](xs)`, or `Map(xs)` with the argument inferred), a third type argument, an argument that is not a named type (`Stack[[]Order]`) and a field promoted from an embedded generic type are not resolved.
- A Handover is followed only into the Project and the Toolkit: any other function of the standard library or of an external library (`json.Marshal(c.items)`, `fmt.Println(c.items)`), a call through a function value held in a local variable, a parameter or a field, and a method of an interface, are not followed, because what they do to the parameter is not known. A package-level variable initialized with a function literal (`var wipe = func(xs []Item) { ... }`) is followed like the function it holds, and a later assignment to the variable is not seen. A conversion to a type of the Project (`sort.Sort(byPrice(c.items))`) is not looked through. A field handed over inside a struct (`process(c)`) is judged where the callee handles `c.items`, not at the call.
- A Yield is recognized when the function returns the field or the variable directly or through a local alias. A Collection sent on a channel or captured by a returned closure is not followed. One stored in a struct that is returned (`View{items: c.items}`) is judged as the field of that struct, not as the field it came from.
- Package-level functions, including constructors, are not methods of the Home: build the Collection with a composite literal or a method.
- Collections held in local variables and parameters are out of scope; the axiom judges fields and package-level variables.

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
- `severity` (`error` | `warning` | `notice`, default: `error`, the `default_severity` of the frontmatter): how much a violation weighs in the verdict. An `error` rejects the audit, a `warning` rejects it only with `--fail-on=warning`, and a `notice` is reported and never rejects.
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

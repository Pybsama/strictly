---
id: demeter/train-wreck
category: demeter
default_severity: warning
ir_requirements:
  - Behavior
  - Chain
  - TypeSpec
  - Project
references:
  - "Lieberherr, K., & Holland, I. (1989). Assuring good style for object-oriented programs. IEEE Software, 6(5), 38-48."
  - "Bock, D. (2003). The Paperboy, the Wallet, and the Law of Demeter."
  - "Fowler, M., & Evans, E. (2005). FluentInterface."
  - "Hunt, A., & Thomas, D. (1999). The Pragmatic Programmer (Chapter 5: Decoupling and the Law of Demeter)."
  - "Martin, R. C. (2008). Clean Code (Chapter 6: Objects and Data Structures)."
---

# Law of Demeter: Don't Talk to Strangers (No Train Wrecks)

## 1. Abstract & Theoretical Foundation
The **Law of Demeter (LoD)**, famously summarized as **"Don't talk to strangers"** (or *"Only talk to your immediate friends"*), states that a unit of code should have minimal knowledge of the internal structure of other objects.

- **The Mental Model (The Cashier & The Wallet):**
  Imagine paying for groceries at a checkout counter. When the cashier tells you the total, you do **not** hand your entire wallet (`customer.GetWallet()`) over to a stranger so they can open it, rummage through your cards and bills, and take the money out themselves (`wallet.TakeMoney(amount)`). Nobody would ever feel comfortable handing their open wallet to a stranger—it violates personal boundaries, exposes private contents, and makes you vulnerable if you ever change how you carry money (e.g., switching from a leather wallet to a digital payment app).
  Instead, the cashier simply asks you to pay (`customer.Pay(amount)`), and **you** manage your own wallet privately.

- **Formal Object Definition:** For any class or type `C`, a method `M` attached to `C` may only invoke methods or access properties belonging to:
  1. `C` itself (`this` / `self` / receiver);
  2. Arguments passed directly into `M`;
  3. Objects instantiated locally within `M`;
  4. Direct fields/properties of `C`;
  5. Global/package-level constants or functions.

- **Why it matters for AI-generated code:** LLMs optimize for the shortest path to fetch data, frequently generating "wallet-handing" code (`cashier` reaching into `customer.GetWallet().GetBills()`). These "train wrecks" expose internal object graphs, couple callers to transitive dependencies, and turn unit testing into a nightmare of nested mocks.

## 2. Deterministic Heuristic (Algorithm)
1. Traverse all `artifact.Behavior` nodes inside an `artifact.Artifact`.
2. Inspect every `artifact.Chain` (`Initiator` + `Steps`) executed within the behavior:
   - **Package Scope Exclusion:** If `Chain.IsPackageCall == true` (e.g., `fmt.Println`), treat depth as `0` (module boundary, not an object traversal).
   - **Fluent Interface Exclusion:** If `allow_fluent` is enabled and `Chain.IsFluentPipeline == true` (every method in the chain returns the exact same type as its receiver), treat depth as `0` because the caller remains talking to the exact same immediate friend.
     Fluent methods are resolved through the `Project`: the ones declared in the Artifact's own package, in any file, and the ones declared in the Project packages it imports. A builder that lives in an external library is not read, so its chains are still reported.
   - **Direct Owned Field Normalization:** If `Chain.Initiator` is the behavior's own receiver (`this`/`self`/`c`) and `Steps[0]` is a direct field owned by `Behavior.OwnerType` (e.g., `c.wallet.Deduct()`), discount the first hop (`StrangerDepth = len(Steps) - 1`). The fields of `Behavior.OwnerType` are resolved through the `Project`, within the Artifact's own package: in languages such as Go a type and its methods may be declared in different files.
   - **Violation Condition:** If `StrangerDepth > max_depth` (default `1`), emit a violation at `Chain.At`.
3. **Where chains are looked for:** everywhere in the behavior, including the arguments of another call (`log.Print(customer.GetWallet().GetBalance())`) and the bodies of function literals (closures).
4. **Where a chain starts:** at the name its first hop is called on. Indexing, slicing, dereferencing, parentheses and type assertions are transparent, so `orders[0].Customer().Wallet()` starts at `orders` and is two hops deep. A chain that starts at the result of a function (`load().Customer().Wallet()`) starts at that function, and one that starts at a composite literal (`Cart{}.Items().First()`) starts at its type. A chain that starts at any other expression, such as a called function literal, is not reported.

## 3. Known Exceptions & False Positives (Edge Cases)
To keep analysis deterministic and free of brittle naming heuristics across languages, the dialect inspector and rule enforce these structural boundaries:
- **Fluent Interfaces & Builders (Structural Self-Return):** When each chained method returns the receiver's own type (`ReceiverType == ReturnType`, e.g., `func (b *QueryBuilder) Where(...) *QueryBuilder`), the caller never traverses to a stranger—every call interacts with the exact same instance (`IsFluentPipeline == true`). Controlled via `allow_fluent: true`.
- **Direct Field Delegation on `this`/`self`:** Calling `c.wallet.Deduct(10)` inside a `Customer` method accesses a direct possession of the current object (`wallet`), which is permitted by Law of Demeter Rule #4 (`StrangerDepth == 1`). Reaching deeper (`c.wallet.GetPocket().Deduct(10)`) yields `StrangerDepth == 2` and triggers a violation.
- **Package / Namespace Qualifiers:** In languages like Go (`http.DefaultClient.Do(req)`) or Python (`os.path.join()`), the package name is a namespace rather than an object instance. The dialect inspector marks package roots (`IsPackageCall = true`) before evaluating depth.
- **Pure Data Structures (DTOs):** Accessing nested fields on passive data structures without behavior (e.g., deserialized JSON config structs) is permitted under Clean Code's distinction between *Objects* (hide data, expose behavior) and *Data Structures* (expose data, no behavior). The axiom only inspects chains that contain a call, so plain field access (`config.Server.Port`) is never reported.

Known blind spots:
- A chain of field accesses without a call (`order.customer.wallet.balance`) is not reported, whether or not the structures involved have behavior.
- The fluent methods of an external library are not known, so its builders are reported as train wrecks.
- A chain that starts at a called function literal is not reported.

## 4. Configuration Parameters
Configured in `.strictly.yaml` under `axioms`:

```yaml
axioms:
  demeter/train-wreck:
    enabled: true
```

- `enabled` (bool, default: `true`)

`max_depth` is fixed at `1` and `allow_fluent` at `true`. They are not read from the configuration yet, and a key the audit does not know is rejected.

## 5. Language-Agnostic Fixtures & Refactoring Guide
Apply **"Tell, Don't Ask"** or **"Hide Delegate"**: never ask a collaborator for its internal possessions; tell the collaborator what outcome you need.

### ❌ Violation Example (Handing the Wallet to the Cashier)
```go
// Cashier reaches inside the customer's private wallet to extract money
func Checkout(customer *Customer, amount float64) error {
    // Violation: demeter/train-wreck (talking to a stranger: Wallet)
    if customer.GetWallet().GetBalance() < amount {
        return ErrInsufficientFunds
    }
    return customer.GetWallet().TakeMoney(amount)
}
```

### ✅ Compliant Example (Asking the Customer to Pay)
```go
// Cashier only talks to its immediate friend (Customer); Customer manages their own wallet
func Checkout(customer *Customer, amount float64) error {
    return customer.Pay(amount)
}
```

### ✅ Compliant Example (True Fluent Interface: ReceiverType == ReturnType)
```go
// Every method returns *QueryBuilder, keeping the caller on the exact same friend
query := NewQueryBuilder().Where("active = true").OrderBy("created_at")
```

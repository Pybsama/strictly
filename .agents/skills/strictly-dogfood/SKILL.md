---
name: strictly-dogfood
description: Run strictly against modified code in token-optimized agent mode to self-correct architectural drift, Law of Demeter, and Object Calisthenics violations before finishing a task.
---

# Skill: Self-Audit Code with strictly (Dogfooding Guardrail)

Use this skill before completing any coding task in this repository (or any repository guarded by `strictly`).

## Execution Loop
1. Build the latest binary if source files in `strictly` changed:
   ```bash
   make build
   ```
2. Run the audit using the token-optimized agent format:
   ```bash
   ./bin/strictly check . --format=agent
   ```
3. **If exit code is 0:** Proceed to finish the task.
4. **If exit code is 2:** The audit did not run or is incomplete. A line labelled `audit/incomplete` names a file that could not be inspected, usually because it does not parse. Fix the cause and run again; an incomplete audit is not an approval.
5. **If exit code is 1 (a violation rejects the audit):**
   - Each line follows `<file>:<line>|<severity>|<axiom-id>|<concise-guidance>`. The severity is `error`, `warning` or `notice`; an `error` rejects, a `warning` rejects only under `--fail-on=warning`, and a `notice` never does. Fix every line anyway: Strictly's own axioms are all errors.
   - If you need the theoretical rationale or refactoring pattern for a specific axiom, run:
     ```bash
     ./bin/strictly explain <axiom-id>
     ```
   - Refactor the violating code (e.g., extract nested blocks into cohesive helpers, replace `else` with early-return guard clauses, or apply Tell-Don't-Ask instead of chained calls).
   - Re-run `./bin/strictly check . --format=agent` until exit code is `0`.

## Also before committing
Run `make lint` for the linters in `.golangci.yml` (complexity budget, dependency direction, doc comments, formatting); `make fmt` fixes formatting. The `pre-commit` hook in `.githooks` runs both checks once `make install-githooks` has been run in the clone.

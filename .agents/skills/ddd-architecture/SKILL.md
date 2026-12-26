---
name: ddd-architecture
description: Enforce Domain-Driven Design, Screaming Architecture, Vertical Slices, and Go single-word package conventions across all contributions.
---

# Skill: DDD & Screaming Architecture Guardian

Consult this skill whenever creating new files, packages, structs, or refactoring existing modules in `strictly`.

## Architectural Invariants
1. **Screaming Architecture (No Technical Suffixes):**
   - Directory, package, and struct names must reflect the domain of static code governance (`governance`, `anatomy`, `artifact`, `axioms`, `demeter`, `calisthenics`, `verdict`, `dialects`).
   - **Forbidden names:** `utils`, `helpers`, `common`, `models`, `dto`, `service`, `repository`, `handler`, `manager`, `processor`, `engine`, `parser`.
2. **Vertical Slice Hierarchy:**
   Organize domain logic following:
   `DOMAIN (governance) -> SUBDOMAIN (inspection | axioms | compliance) -> BOUNDED CONTEXT -> AGGREGATE (Root + Entities + VOs + Actions) / READ MODEL / BUSINESS PROCESS`
3. **Single-Word Go Packages:**
   - Every Go package name MUST be a single lowercase word without underscores or camelCase (`trust`, `indentation`, `branching`, `cohesion`, `collections`, `verdict`, `catalog`, `audit`).
4. **Dependency Direction (Clean Boundaries):**
   - `governance/inspection/anatomy/artifact` depends ONLY on the Go standard library.
   - `governance/axioms/...` depends ONLY on `artifact` and the Go standard library.
   - `dialects/...` depends ONLY on `artifact` and the Go standard library (or `wazero` for WASM grammars).
   - Axioms MUST NEVER import `dialects` or `cmd`.

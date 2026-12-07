# Domain Docs

How the engineering skills should consume this repo's domain documentation when exploring the codebase.

## Before exploring, read these

- **`GLOSSARY.md`** at the repo root.
- **`docs/adr/`**: read ADRs that touch the area you're about to work in.

If either does not exist, proceed silently. Don't flag its absence or suggest creating it upfront. The `/domain-modeling` skill creates them lazily when terms or decisions are resolved.

## File structure

This repo uses a single-context layout:

```text
/
├── GLOSSARY.md
└── docs/adr/
    ├── 0001-example.md
    └── 0002-example.md
```

## Use the glossary's vocabulary

When your output names a domain concept (in an issue title, a refactor proposal, a hypothesis, or a test name), use the term defined in `GLOSSARY.md`. Don't drift to synonyms the glossary explicitly avoids.

If the concept isn't in the glossary yet, either reconsider the invented language or note the gap for `/domain-modeling`.

## Flag ADR conflicts

If your output contradicts an existing ADR, surface it explicitly rather than silently overriding it.
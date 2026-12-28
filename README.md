# Strictly

Strictly is a command-line guardrail that judges Go source code against design principles, called axioms. It is deterministic, reads only syntax, and answers in milliseconds, so it fits a pre-commit hook and the edit loop of an AI coding agent.

It judges the code of your project and nothing else: external libraries, vendored trees and generated files are never judged.

## Install

Strictly needs Go 1.27 or newer and has no CGO.

```sh
go install github.com/diurnel/strictly/cmd/strictly@latest
```

Or from a clone:

```sh
git clone git@github.com:diurnel/strictly.git
cd strictly
make build        # writes bin/strictly
```

## Use

```sh
strictly check                      # audit the current directory
strictly check ./internal/billing   # audit one directory or one file
strictly check --diff               # only the files that changed since the last commit
strictly check --diff=new           # only the violations your change brought
strictly check --diff=new --since=origin/main   # the same, for a whole branch or pull request
strictly check --format=agent       # one compact line per violation, for an AI agent
strictly axioms                     # list the axioms
strictly explain demeter/train-wreck   # print the specification of an axiom
```

A violation names the file, the line, the axiom and what to do:

```
[calisthenics/no-else] cart/cart.go:14:9 — ...
```

The agent format is `<path>:<line>|<axiom-id>|<guidance>`.

| Exit code | Meaning |
|---|---|
| `0` | Approved: everything was inspected and no violation was found |
| `1` | Rejected: at least one violation was found |
| `2` | Bad usage, nothing to inspect, or files that could not be inspected |

## Axioms

Enabled by default:

| Axiom | Principle |
|---|---|
| `demeter/train-wreck` | Law of Demeter: do not reach through an object into its collaborators |
| `calisthenics/one-level-indentation` | One level of control block per function |
| `calisthenics/no-else` | Guard clauses instead of `else` |
| `calisthenics/first-class-collections` | A collection gets a type of its own, which holds its behavior |

Opt-in, off until you enable them:

| Axiom | Principle |
|---|---|
| `calisthenics/wrap-primitives` | No bare primitives in exported fields and parameters |
| `calisthenics/no-abbreviations` | Declared names written in full |
| `calisthenics/small-entities` | Small types and small packages |
| `calisthenics/max-instance-variables` | Few fields per struct |
| `calisthenics/no-getters-setters` | No method that only returns or stores a field |

`strictly explain <axiom-id>` prints what an axiom detects, what it accepts, its blind spots and how to fix a violation.

## Choosing axioms

```sh
strictly check --axioms=calisthenics/wrap-primitives   # add an axiom to the configured ones
strictly check --axioms=all                            # add every axiom, the opt-in ones included
strictly check --only=demeter/train-wreck              # enforce this axiom and no other
```

`--axioms` and `--only` take ids and categories (`calisthenics`, `demeter`), separated by commas. They cannot be combined.

## Configuration

Strictly reads `.strictly.yaml` at the root of the Git repository. Without the file, the defaults apply. An unknown key is an error.

```yaml
tests: false   # true also audits _test.go files

axioms:
  demeter/train-wreck:
    max_depth: 1
  calisthenics/one-level-indentation:
    max_depth: 1
  calisthenics/no-else:
    enabled: false
  calisthenics/first-class-collections:
    level: default            # or restrictive
    dedicated:
      - github.com/acme/shop/cart.Cart
  calisthenics/max-instance-variables:
    enabled: true
    max_fields: 2
  calisthenics/small-entities:
    enabled: true
    max_lines: 50
    max_files: 10
  calisthenics/no-abbreviations:
    enabled: true
    min_length: 3
    allowed: [tx]
    forbidden: [qty]
```

## In a pre-commit hook

```sh
#!/bin/sh
strictly check --diff
```

`--diff` judges each changed file whole, old violations included. On a code base that already has violations, use `--diff=new`: it reports only the ones your change brought, wherever they show up.

```sh
#!/bin/sh
strictly check --diff=new
```

In CI, compare with the branch the pull request targets:

```sh
strictly check --diff=new --since=origin/main
```

## Development

```sh
make install-githooks   # once per clone: run the checks before each commit
make check              # go vet, the lint gate, the tests with the race detector and the self-audit
make fmt                # rewrite the formatting
make help               # list every target
```

Every change must pass `make lint` and `make dogfood`, which audits Strictly with Strictly and must print `APPROVED`. A linter is never disabled by a comment in the code. The same checks run in CI on every push to `main` and on every pull request.

More detail:

- `BOOTSTRAP.md`: architecture and the agreed behavior of the audit.
- `GLOSSARY.md`: the vocabulary of the project.
- `HANDOFF.md`: what is done and what is left.
- `AGENTS.md`: the rules for whoever changes the code, human or agent.
- `knowledge/`: the specification of each axiom.

## License

See `LICENSE`.

# Triage Labels

The skills use five canonical triage roles. This table maps them to this repo's GitHub issue states.

| Canonical role | GitHub state | Meaning |
| --- | --- | --- |
| `needs-triage` | No labels | Maintainer needs to evaluate this issue. |
| `needs-info` | `needs-info` | Waiting on the reporter for more information. |
| `ready-for-agent` | `ready-for-agent` | Fully specified, ready for an agent. |
| `ready-for-human` | `ready-for-human` | Requires human implementation. |
| `wontfix` | `wontfix` | Will not be actioned. |

`needs-triage` is not a literal label: query issues with `no:label`, and do not create or apply a `needs-triage` label. To return an issue to that state, all labels must be removed, including non-triage labels; confirm with the user before removing unrelated labels. A labelled issue is not in this state.

For other roles, use the corresponding label string from the table.
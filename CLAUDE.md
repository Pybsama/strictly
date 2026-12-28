# Claude

## Implementation by subagent

Every implementation runs in a subagent: code, tests, specifications and the documents a change updates. A fix found while reviewing a subagent's work is implementation too, and goes back to a subagent.

The main session briefs, reviews and verifies:

- **Brief:** the goal, the findings and files involved, the rules of `AGENTS.md` that bind the change, and what stays with the main session: commits and pushes.
- **Review:** read the diff against the brief and the architecture, beyond the subagent's report.
- **Verify:** run `make check` before reporting to the user.

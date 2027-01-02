## Why

The specification now says that upkeep is not a terminus unless the person keeps it up for its own sake, and that `unresolved` leaves out an intention that only holds others together (nodelogicau/intentions#57). The CLI does neither (#37). In an intentions-bench trial, agents that asked what a want was for and drafted the right terminus still linked the two in only three of eight runs, because nothing in the skill says a desire may serve a draft (#32).

## What Changes

- `unresolved` leaves out an intention with neither duration nor window while an unretired intention serves it `in-order-to`, in the CLI, MCP and the HTTP API.
- The skill records upkeep as a desire, asks what it is for, and links a want to its terminus as soon as the person says, draft or not.
- The `desire_add` and `desire_edit` tool descriptions say the same, for clients that read no skill.
- The **Termini** section `init` writes gives the second question, "what is it for?".
- The skill, the stub, two tool descriptions and the README no longer say that an unserved write is accepted with a warning. That holds only in a 0.1 workspace, and contradicted holding upkeep as a desire until its terminus is firm.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `resolution`: what `unresolved` lists.
- `skill-distribution`: the upkeep question, linking a desire, and the second test for a terminus.

## Impact

`internal/resolve/unresolved.go`, `internal/store/workspace.go`, tool descriptions in `internal/mcp`, `skills/intentions/SKILL.md` and its installed copy, README, CHANGELOG. No field, flag, exit code or format change. An `unresolved` count may fall after upgrading. An existing `intentions.md` is not rewritten.

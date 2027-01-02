## Why

In a six-scenario intentions-bench trial of 0.23.0, the agent asked what upkeep was for and recorded it as a desire every time it was new, and then went wrong in two ways. Where the person had committed and the terminus was firm, it kept the desire in the inbox until there was a duration and a window (#40). Where the upkeep was already an intention, it wrote the daily task's duration, window and cadence onto it (#41), just after `unresolved` had said that both were required.

## What Changes

- The skill's adoption rule says what calls for adoption: the person has taken the want on. With a firm terminus no time is needed. A reason alone is not a commitment.
- The skill says that what is done for an intention is added, serving it, and never written over it.
- The `reason` `unresolved` gives for an intention with neither duration nor window, that nothing serves, names both readings: one piece of work, or something kept up.
- The `desire_adopt`, `intention_add` and `intention_edit` descriptions say the same, for clients that read no skill.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `resolution`: the reason given for an intention with neither duration nor window.
- `skill-distribution`: when a desire is adopted, and what is done for upkeep.

## Impact

`internal/resolve/unresolved.go`, tool descriptions in `internal/mcp`, `skills/intentions/SKILL.md` and its installed copy, CHANGELOG. No field, flag, status, count, exit code or format change, and none to the specification. Only the text of one `reason` changes.

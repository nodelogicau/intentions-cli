## Context

The rule and its alternatives are settled in the specification (`upkeep-is-not-a-terminus`). This covers how the CLI does it.

## Decisions

**One set, built once per listing.** `Unresolved` walks every unretired intention's `in-order-to` links and marks what they reach, following supersession. The graph's `Inbound` index holds direct links only, so it can't answer the superseded case.

**An abandoned end passes nothing on.** If the watering serves something abandoned that served the garden, the garden is listed. The specification follows `superseded_by` only.

**The cycle check runs last.** It walks the whole graph, so it is made only for an intention that would otherwise be left out.

**The upkeep rule sits in the termini section, with a short rule under desires.** The agent meets a want in the second and reasons about termini in the first. The tool descriptions carry one sentence each.

**The stale warning text is corrected here.** An agent that believes an adoption under a draft is accepted will try it, be refused, and may drop the link.

## Risks / Trade-offs

- [The skill gets longer] → About twenty lines. Nothing else is repeated.
- [An agent asks about every want] → The rule names upkeep and says other wants need no question. The bench's `rung/desire` scenarios expect none.

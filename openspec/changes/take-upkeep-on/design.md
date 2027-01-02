## Context

`desire_adopt` already accepts a desire that serves a firm terminus and has no time. The specification already lets such an intention stand without `duration` or `window`. What is missing is text, at the points where an agent decides.

## Goals / Non-Goals

**Goals:** the two rules stand where the agent acts on them: in the adoption rule, in the tool descriptions, and in the listing it has just read.

**Non-Goals:** new flags, statuses or refusals.

## Decisions

**The status stays `incomplete`.** The specification requires it when nothing serves the intention. A new status, or leaving the intention out, would need a format change, and would hide a one-off that was never given a time. The reason can carry both readings, since only the person knows which one holds.

**The new reason is used only when nothing serves the intention.** One in a `serves` cycle is also listed with neither field. There the advice to add something serving it would be wrong, so it keeps today's reason.

**No refusal or warning when an edit gives upkeep a time.** That edit is right for a one-off, and the tool can't tell them apart.

**The commitment is described by example.** "The garden is mine to look after this year" against "the garden gets me outdoors". Without the second an agent may adopt on any reason.

**Examples stay with the garden.** The bench's upkeep scenarios use other subjects, so that its results measure the rule. New text must not borrow from them, nor from what their person says.

## Risks / Trade-offs

- [Agents adopt too eagerly] → The rule says a reason alone is not enough. The bench's `restraint/adopt` and the three draft-terminus upkeep scenarios would show it.
- [Small sample] → Each failure was seen once or twice. The text is right in any case; repeating the six upkeep scenarios and `restraint/adopt` against a build of this change shows whether it helps.

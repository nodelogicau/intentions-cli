## MODIFIED Requirements

### Requirement: List unresolved intentions
`intentions unresolved [--subject <uri>] [--scope <s>] [--step <d>] [--now <RFC 3339>]` SHALL list every unretired intention with no placement that is neither a terminus, nor recurring, nor a dormant instance of a habit, nor one that only holds others together, and in an `intentions/0.3` workspace every computed occurrence in view, with its address as `id`, each with a `status` of `ready`, `blocked`, `no_candidates`, `incomplete`, or `unresolvable` derived from a dry resolution that writes nothing. A `ready` entry SHALL carry `candidates` (the full count) and `best_rank`; a `blocked` entry `blocked_on`; every non-ready entry a `reason`. Entries SHALL be ordered by the end of their resolution range, soonest first, then those without a range by `timestamp`, then id. The result SHALL carry `entries`, `count`, and `counts` by status.

An intention only holds others together when it has neither `duration` nor `window`, an unretired intention, recurring or not, serves it `in-order-to`, and it is not in a `serves` cycle. A link to an intention retired as `superseded` SHALL be followed through `superseded_by`. This SHALL apply in a workspace of any format. When nothing serves it, it SHALL be listed as `incomplete`, with a `reason` that gives both readings: one piece of work needs a duration and a window; something kept up over time needs neither, and what is done for it is an intention of its own serving it `in-order-to`.

#### Scenario: Ready and blocked
- **WHEN** an intention A has a duration, a window and supply, and an intention B has `window.relative` targeting A, which has no placement
- **THEN** `unresolved` lists A as `ready` with `candidates` ≥ 1 and B as `blocked` with `blocked_on` A

#### Scenario: Incomplete
- **WHEN** an intention has a window but no duration
- **THEN** it is listed as `incomplete` with a reason naming the duration

#### Scenario: Placed, retired, terminus and recurring are absent
- **WHEN** the workspace holds a placed intention, a retired one, a terminus, and a recurring intention with generated instances
- **THEN** none of the four is listed and each instance without a placement is

#### Scenario: Filter by subject
- **WHEN** `unresolved --subject <uri>` is run
- **THEN** only intentions of that subject are listed

#### Scenario: A habit asks nothing
- **WHEN** the only unplaced intentions in a 0.2 workspace are instances of a recurring intention carrying `habit: true`
- **THEN** `unresolved` returns no entries and a count of zero

#### Scenario: Habit has no effect under 0.1
- **WHEN** the same workspace's `format` is `intentions/0.1`
- **THEN** `unresolved` lists those instances as before

#### Scenario: Computed occurrences
- **WHEN** a daily recurring intention began three months ago and has no instances
- **THEN** `unresolved` lists its occurrences within the horizon and none whose window has passed

#### Scenario: One that only holds others together
- **WHEN** "Keep the garden alive" has neither duration nor window and an unretired "Water the plants" serves it `in-order-to`
- **THEN** `unresolved` does not list the garden, and lists it as `incomplete` once the watering is retired

#### Scenario: Upkeep nothing serves yet
- **WHEN** "Keep the garden alive" has neither duration nor window, serves a firm terminus, and nothing serves it
- **THEN** it is listed as `incomplete`, and its `reason` names `in-order-to` and does not say that a duration and a window are required of it

#### Scenario: One with a window is still listed
- **WHEN** the same intention has a window and no duration
- **THEN** it is listed as `incomplete`

#### Scenario: Served through a superseded end
- **WHEN** the watering serves an intention retired as `superseded` by the garden
- **THEN** `unresolved` does not list the garden

#### Scenario: Two serving each other
- **WHEN** a merge leaves two intentions, each with neither duration nor window, serving each other `in-order-to`
- **THEN** both are listed

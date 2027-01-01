## MODIFIED Requirements

### Requirement: Resolve an intention
`intentions resolve <id or address> [--limit N] [--step <ISO duration>] [--scope <s>] [--now <RFC 3339>]` SHALL compute ranked candidate placements for one unretired, unplaced intention with both `duration` and `window`, and SHALL write nothing, except that before `intentions/0.3` it writes the instances generated over its range. The result SHALL carry `candidates` (each with `rank`, `start`, `end`, `duration`, `location` when constrained, `displaces`, and the supplying availability ids), `candidates_considered` (the full count before `--limit`), `range`, `generated`, and, when empty, `reason`.

#### Scenario: Candidates in supply
- **WHEN** an intention has `duration: PT2H` and `window: {calendar: 2026-W38, clock: 08:00/12:00}` and the subject's availability for that week has `clock: 10:00/16:00`
- **THEN** every candidate starts at or after 10:00 and ends at or before 12:00 on a day of that week

#### Scenario: Clock bounds disjoint
- **WHEN** an intention has `clock: 18:00/21:00` and the subject's only availability for the window has `clock: 09:00/17:00`
- **THEN** the candidate set is empty and `reason` names the subject as having no supply

#### Scenario: Limit and count
- **WHEN** an intention has forty grid positions in supply and `resolve --limit 5` is run
- **THEN** five candidates are returned and `candidates_considered` is 40

### Requirement: List unresolved intentions
`intentions unresolved [--subject <uri>] [--scope <s>] [--step <d>] [--now <RFC 3339>]` SHALL list every unretired intention with no placement that is neither a terminus, nor recurring, nor a dormant instance of a habit, and in an `intentions/0.3` workspace every computed occurrence in view, with its address as `id`, each with a `status` of `ready`, `blocked`, `no_candidates`, `incomplete`, or `unresolvable` derived from a dry resolution that writes nothing. A `ready` entry SHALL carry `candidates` (the full count) and `best_rank`; a `blocked` entry `blocked_on`; every non-ready entry a `reason`. Entries SHALL be ordered by the end of their resolution range, soonest first, then those without a range by `timestamp`, then id. The result SHALL carry `entries`, `count`, and `counts` by status.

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

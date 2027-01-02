# Resolution

## Purpose

`resolve`: an intention's demand matched against the eligible availability of the subject and every party, the resolution range, capacity per occasion, candidate enumeration on a step grid, the relational anchor, ranking by reconsideration cost and preference, and preconditions; and `unresolved`, the standing listing of what still awaits a placement and why.
## Requirements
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

### Requirement: Range and now
The resolution range SHALL start at the later of the window's start and now, and end at the earlier of the window's end and now plus `resolver.horizon` (default `P4W`); an open side contributes nothing. Candidates before now SHALL never be offered. A window that has passed, or that starts beyond the horizon, SHALL yield an empty set with a reason.

#### Scenario: Open deadline
- **WHEN** an intention's window is `../2026-12` and `resolve --now 2026-09-10T00:00:00Z` runs with the default horizon
- **THEN** candidates lie between 2026-09-10 and 2026-10-08

#### Scenario: Past window
- **WHEN** an intention's window is `2026-W30` and now is in week 37
- **THEN** the candidate set is empty and `reason` says the window has passed

#### Scenario: Beyond the horizon
- **WHEN** an intention's window is `2027-03` and now is 2026-09-10 with the default horizon
- **THEN** the candidate set is empty and `reason` says the window starts beyond the horizon

### Requirement: Eligible supply and intersection
Supply SHALL be the intersection of eligible availability for the subject and for every URI in `parties`. An availability is eligible when unretired, not past its effective horizon at now, its `conditional` absent or containing the intention's `activity`, its `location` absent or sharing a URI with the intention's `location` (or the intention has none), and visible to the resolver. Visibility SHALL be: a `personal` availability is visible only when its `subject` is the intention's `subject` or one of its `parties`; an `organisation` or `public` availability is visible when its scope is at or wider than the resolver's. A recurring availability contributes one occasion per cadence day, each clipped to its `clock`. A tracked party with no eligible availability SHALL yield an empty set naming the party.

#### Scenario: Multi-party intersection
- **WHEN** an intention lists a counterparty and a room in `parties`
- **THEN** every candidate lies inside the subject's, the counterparty's, and the room's eligible supply

#### Scenario: Party held elsewhere
- **WHEN** an intention lists a party for which no availability exists in the workspace
- **THEN** that party is untracked, contributes no supply constraint, and resolution places against the subject's and the tracked parties' supply

#### Scenario: Location excludes supply
- **WHEN** an intention requires `location: [https://h/]` and the subject's only availability carries `location: [https://o/]`
- **THEN** the candidate set is empty

#### Scenario: Retired and expired availability ignored
- **WHEN** the only matching availability is retired, or is recurring with its horizon passed
- **THEN** the candidate set is empty and `reason` names it as retired or expired

#### Scenario: Another person's personal availability is invisible
- **WHEN** an organisation workspace holds Rob's `personal` availability and Ada resolves an intention that does not involve Rob
- **THEN** it is not used as supply

#### Scenario: A wider resolver scope keeps the subject's own capacity
- **WHEN** an intention is resolved with `--scope organisation` and the subject's own availability is `personal`
- **THEN** it is still supply, because a personal availability is judged by whose plan it serves rather than by the resolver's scope

#### Scenario: A party's personal availability is visible
- **WHEN** Ada's intention lists Rob in `parties` and Rob's availability is `personal`
- **THEN** it is used as Rob's supply for that intention

#### Scenario: Untracked party is not reported as missing supply
- **WHEN** an intention lists a party the workspace holds no availability for
- **THEN** the candidate set is computed without them and `no_supply` does not name them

### Requirement: Capacity per occasion
An occasion SHALL offer its availability's nominal duration (the max when ranged). A candidate SHALL NOT exceed it, and the opaque unretired placements already resting on the occasion plus the candidate SHALL NOT exceed it. A commitment SHALL consume a party's capacity only where that party's own entry is `tentative` or `accepted`. An intention's placement and the commitment created from it SHALL count once against the subject, and that placement SHALL consume the subject's capacity whatever their party entry says.

#### Scenario: Capacity shorter than the interval
- **WHEN** an availability has `clock: 09:00/17:00` and `duration: PT3H`
- **THEN** a three-hour intention may be placed anywhere from 09:00 to 17:00 and a four-hour intention finds no candidate there

#### Scenario: Capacity consumed
- **WHEN** a two-hour intention is already placed on a three-hour occasion
- **THEN** a second two-hour intention finds no candidate on that occasion

#### Scenario: Declined import does not consume
- **WHEN** the subject declines an imported one-hour commitment resting on a three-hour occasion
- **THEN** the occasion offers three hours to them again

### Requirement: Candidate enumeration
Candidate starts SHALL lie on a grid of `resolver.step` (default `PT15M`, overridable with `--step`) aligned to each supply interval's start, with the candidate spanning the intention's nominal duration. When the duration is ranged and the nominal yields no candidate, resolution SHALL try successively shorter durations on the same grid, down to `min`, and SHALL offer the longest that yields any. Each candidate SHALL carry the duration actually offered, `candidates_considered` SHALL count the set offered, and a selection SHALL place the offered duration rather than the nominal.

#### Scenario: Grid alignment
- **WHEN** supply runs 10:00 to 12:00, the step is PT30M and the duration is PT1H
- **THEN** the candidates start at 10:00, 10:30 and 11:00

#### Scenario: Shorter duration offered
- **WHEN** an intention has `duration: {nominal: PT90M, min: PT1H}` and the only supply left that day is one hour
- **THEN** candidates of PT1H are offered, each carrying that duration, and selecting one places PT1H

#### Scenario: Nominal wins when it fits
- **WHEN** the nominal duration yields candidates
- **THEN** no shorter duration is tried and every candidate spans the nominal

#### Scenario: Below min is not offered
- **WHEN** the largest gap is shorter than `min`
- **THEN** the candidate set is empty and `reason` says no grid position holds the duration within capacity

### Requirement: Relational anchor
When the window carries a `relative` anchor whose target has a placement, candidates SHALL satisfy it: `FINISHTOSTART` puts the start in `[target end + min, target end + max]`; `STARTTOSTART` the start in `[target start + min, target start + max]`; `FINISHTOFINISH` the end in `[target end + min, target end + max]`; `STARTTOFINISH` the end in `[target start + min, target start + max]`. An absent gap SHALL mean min zero and no max. A target with no placement, or retired, SHALL make the intention blocked.

#### Scenario: After another intention
- **WHEN** a window is `relative: {target: int_A, relation: FINISHTOSTART, gap: {min: P0D, max: P3D}}` and int_A is placed to end on 2026-09-15T11:00+10:00
- **THEN** every candidate starts between that instant and 2026-09-18T11:00+10:00

#### Scenario: Blocked on anchor
- **WHEN** the target of a relative anchor has no placement
- **THEN** `resolve` returns no candidates and `reason` says blocked on the target

### Requirement: Ranking by reconsideration cost
Candidates SHALL be ordered by rank: 1, overlapping no opaque placed intention and no commitment occupying an involved particular; 2, overlapping only tentative intentions or commitments the resolving subject holds at `tentative`; 3, overlapping a firm intention or a commitment the resolving subject holds at `accepted`. Where a rung names a commitment's status it SHALL mean the resolving subject's own party entry, never another party's. A commitment that does not occupy the subject, because their entry is `declined` or because it is transparent, SHALL NOT be treated as displaced by any candidate and SHALL NOT raise a candidate's rank. Within a rank, order SHALL follow the intention's `preference`, else that of the recurring intention it is an instance of, else earliest start: `earliest`, `latest`, `adjacent` (nearest to an existing placement with the same activity), `spread` (farthest).

#### Scenario: Firm outranks tentative
- **WHEN** candidate X overlaps a tentative placed intention and candidate Y overlaps nothing
- **THEN** Y is ranked above X

#### Scenario: Declared preference breaks ties
- **WHEN** two candidates displace nothing and the intention declares `preference: latest`
- **THEN** the later candidate is ranked first

#### Scenario: Adjacent
- **WHEN** an intention with `activity: deep-work` declares `preference: adjacent` and a deep-work placement exists on Tuesday morning
- **THEN** a candidate abutting it ranks above an isolated candidate of the same rank

#### Scenario: Transparent overlap is free
- **WHEN** candidate X overlaps an accepted commitment with `transparent: true` and candidate Y overlaps nothing
- **THEN** X and Y have the same rank

#### Scenario: The subject's own entry decides the rung
- **WHEN** a candidate overlaps a commitment on which the subject is `tentative` and a counterparty is `accepted`
- **THEN** the candidate is ranked as displacing a tentative commitment

#### Scenario: A declined commitment is not displaced
- **WHEN** a candidate overlaps a commitment with no intention that the subject has declined, and nothing else
- **THEN** the candidate is ranked as displacing nothing and the commitment is not listed in `displaces`

### Requirement: Preconditions
`resolve` SHALL refuse with exit code 2 and a reason an intention that lacks `duration` or `window`, is retired, is in a serves cycle, is already placed, or is a dormant instance of a habit: unplaced, unretired, and `instance-of` a recurring intention held as habit under `intentions/0.2`. The dormant refusal SHALL name the recurring intention, say it is held as habit, and name `intentions intention edit <id> --clear-habit` as the person's way to plan it again. A blocked relational target and an empty supply SHALL be reported in the result with exit code 0.

#### Scenario: No duration
- **WHEN** `resolve` runs on an intention with a window and no duration
- **THEN** the command exits with code 2 saying duration is required before resolution

#### Scenario: In a cycle
- **WHEN** the intention is in a serves cycle
- **THEN** the command exits with code 2 naming the cycle

#### Scenario: Dormant instance
- **WHEN** `resolve` or `select` runs on an unplaced instance whose recurring intention carries `habit: true` in a 0.2 workspace
- **THEN** the command exits with code 2 naming the recurring intention as held as habit, and nothing is written

#### Scenario: Placed instance of a habit
- **WHEN** `select --replace` runs on a placed instance of a habit
- **THEN** it re-resolves as before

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

### Requirement: A party the workspace does not track is unconstrained
A workspace tracks a party exactly when it holds at least one availability whose `subject` is that party's URI, whether or not that availability is retired, expired, or eligible. A party in an intention's `parties` that the workspace does not track SHALL contribute no supply constraint: resolution SHALL place against the subject's supply and that of every tracked party, and SHALL NOT report no supply on the untracked party's account. The intention's `subject` SHALL NEVER be unconstrained by this rule, whatever their records, including where the subject also appears in `parties`. An untracked party is unconstrained, not satisfied: the commitment created from the placement carries them at `tentative` as any party would be.

#### Scenario: External party has no records
- **WHEN** an intention lists `mailto:someone@another-company.example` in `parties` and the workspace holds no availability for that URI
- **THEN** candidates are computed from the subject's own supply and that party is not reported as having no supply

#### Scenario: Tracked party with nothing eligible
- **WHEN** an intention lists a party the workspace tracks, whose eligible availability does not overlap the window
- **THEN** the candidate set is empty and `reason` names that party

#### Scenario: A retired record still counts as tracked
- **WHEN** the only availability for a party carries a `retired` record
- **THEN** that party is tracked, contributes no eligible supply, and resolution reports no supply for them

#### Scenario: Subject with no records
- **WHEN** an intention's subject has no eligible availability for the window
- **THEN** the candidate set is empty and `reason` names the subject, whether or not the subject also appears in `parties`

### Requirement: An untracked party's placements still constrain
Every unretired placement that names an untracked party and occupies them by their own party entry SHALL constrain candidates for that party exactly as a tracked party's placements do. A candidate that would place a second commitment on an untracked party at an overlapping time SHALL be treated as displacing that commitment and ranked accordingly.

#### Scenario: No double-booking an external party
- **WHEN** a commitment already places an untracked party at an hour and a candidate for another intention would place the same party at an overlapping hour
- **THEN** the candidate is ranked as displacing that commitment and names it in `displaces`

#### Scenario: Declined untracked party frees the hour
- **WHEN** the untracked party's entry on the earlier commitment is `declined`
- **THEN** that commitment does not occupy them and a candidate at the same hour displaces nothing on their account


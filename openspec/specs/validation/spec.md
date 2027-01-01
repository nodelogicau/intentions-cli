# Validation

## Purpose

The `validate` verb as the workspace invariant over all four object types: structural, referential and graph errors, warnings for stale versions and index drift, and info for lonely terms.
## Requirements
### Requirement: Validate the whole workspace
`intentions validate` SHALL load every file under `intentions/`, `availability/`, `commitments/`, and `resolutions/` regardless of which tool wrote them, plus `intentions.yaml` and `index.yaml`, and report findings as `{severity, code, path, id, message}` with severity `error`, `warning`, or `info`. It SHALL exit 4 when any error is found and 0 otherwise. `--json` SHALL return the findings and counts per severity. It SHALL modify no file.

#### Scenario: Clean workspace
- **WHEN** `validate` runs on a workspace with no defects
- **THEN** it exits 0 and reports zero errors

#### Scenario: JSON findings
- **WHEN** `validate --json` runs on a workspace with one error and two warnings
- **THEN** stdout carries `findings` with three entries and `counts: {error: 1, warning: 2, info: 0}` and the exit code is 4

### Requirement: Structural errors
Validation SHALL report an error for: a file that does not parse as a single YAML mapping; an `id` that disagrees with the file name or directory; a missing required field for the type; an unknown value for `stability`, `preference`, `scope`, party `status`, `origin`, `external.system`, `relation`, `serves` role, or a retirement kind not admitted for the type; a `superseded` retirement without `superseded_by` or `superseded_by` on another kind; a 0.2 commitment with `resolution` present while `origin` is `import`, or `origin: resolution` with no `resolution`; an `adopted` retirement without `adopted_as` or `adopted_as` on another kind; a desire carrying `duration`, `window`, `stability`, `firmed_under`, `parties`, `cadence`, `occurrence`, `placement`, `preference`, `auto_select`, `auto_firm` or `acknowledgements`, naming the field; a desire `serves` entry with any role but `for-the-sake-of`; an unparseable or unadmitted duration, EDTF expression, clock, cadence, or datetime; a sub-day RRULE part; a `cadence` on an object whose window has no calendar anchor; `auto_select` or `auto_firm` on an intention that is not a terminus; a terminus retired as `fulfilled` (code `terminus_fulfilled`), since a terminus admits `abandoned` and `superseded` only; a malformed activity or conditional term; a ranged duration whose nominal is outside its range; a relative URI where an absolute one is required.

#### Scenario: Unknown retirement kind
- **WHEN** an intention file carries `retired: {kind: cancelled, …}`
- **THEN** `validate` reports an error naming the file and the admitted kinds

#### Scenario: Desire with a window
- **WHEN** a desire file carries `window`
- **THEN** `validate` reports an error naming `window`

#### Scenario: Adopted without pointer
- **WHEN** a desire file carries `retired: {kind: adopted}` and no `adopted_as`
- **THEN** `validate` reports an error

#### Scenario: Qualifier in EDTF
- **WHEN** a file carries `calendar: 2026-09~`
- **THEN** `validate` reports an error

#### Scenario: Sub-day cadence
- **WHEN** a file carries `cadence: FREQ=DAILY;BYHOUR=9`
- **THEN** `validate` reports an error naming `clock`

#### Scenario: Cadence without a calendar anchor
- **WHEN** a file carries `cadence: FREQ=WEEKLY;BYDAY=TU` and a window with only a `clock` anchor
- **THEN** `validate` reports an error

#### Scenario: Condition on a scheduled intention
- **WHEN** an intention file carries `auto_select` and a `window`
- **THEN** `validate` reports an error saying conditions are admitted on termini only

#### Scenario: Fulfilled terminus
- **WHEN** a terminus file carries `retired: {kind: fulfilled, …}`
- **THEN** `validate` reports an error with code `terminus_fulfilled`, in a 0.1 workspace as in a 0.2 one

### Requirement: Referential errors
Validation SHALL report an error for every outbound reference that resolves to no file: `serves[].id`, `window.relative.target`, `retired.superseded_by`, `retired.adopted_as`, a commitment's `intention`, a commitment's `origin.resolution`, a resolution's `intention` and `displaced[]`. It SHALL report an error when `retired.adopted_as` names anything but an intention, when a desire's `retired.superseded_by` names anything but a desire, when a desire's `serves` target is not a terminus of the desire's subject, and when a terminus's `retired.superseded_by` names anything but a terminus of the same subject (code `terminus_successor`). A reference to a retired object SHALL NOT be an error.

#### Scenario: Dangling serves
- **WHEN** an intention's `serves` names an id with no file
- **THEN** `validate` reports an error naming the referencing object and the missing id

#### Scenario: Reference to retired object
- **WHEN** an intention serves an intention retired as `fulfilled`
- **THEN** `validate` does not report it

#### Scenario: Adopted as a desire
- **WHEN** a desire's `retired.adopted_as` names another desire
- **THEN** `validate` reports an error

#### Scenario: Desire serving a scheduled intention
- **WHEN** a desire's `serves` names an intention with a duration
- **THEN** `validate` reports an error

#### Scenario: Terminus superseded by a scheduled intention
- **WHEN** a terminus carries `retired: {kind: superseded, superseded_by: int_B}` and int_B has a window
- **THEN** `validate` reports an error with code `terminus_successor`

#### Scenario: Terminus superseded across subjects
- **WHEN** Ada's terminus is superseded by Priya's terminus
- **THEN** `validate` reports an error with code `terminus_successor`

### Requirement: Graph errors
Validation SHALL detect cycles in the serves graph and report each strongly connected component as one error naming every member. It SHALL report an error on any intention targeted by `for-the-sake-of` that carries `serves` entries.

#### Scenario: Cycle by merge
- **WHEN** the workspace contains int_A serving int_B and int_B serving int_A
- **THEN** `validate` reports one error naming int_A and int_B and exits 4

#### Scenario: Terminus with outbound reference
- **WHEN** int_B targets int_T `for-the-sake-of` and int_T carries a `serves` entry
- **THEN** `validate` reports an error on int_T

### Requirement: Authorship and stability errors
Validation SHALL report an error for an intention or availability with no `source.author`; for an intention with `stability: firm` whose `source` carries a `harness` and which has no `firmed_under`; for `firmed_under` on an intention that is not firm; for `firmed_under` on a terminus, with code `firmed_under_terminus`, because no policy applies to a terminus; and for `firmed_under` naming anything other than an existing, active, firm terminus of the same subject that carries `auto_firm`. When the named policy exists but has been withdrawn, by being set tentative or retired, the finding SHALL name the intention, the policy, and the two ways out: re-firm by the person's own act, or set the intention tentative.

#### Scenario: Intention without author
- **WHEN** an intention file carries `source: {harness: claude}` and no `author`
- **THEN** `validate` reports an error

#### Scenario: Unauthorised firming detected after the fact
- **WHEN** a merged intention carries `stability: firm`, a `source.harness`, and no `firmed_under`
- **THEN** `validate` reports an error naming the intention

#### Scenario: Policy named is not a policy
- **WHEN** an intention carries `firmed_under` naming an intention with a window or without `auto_firm`
- **THEN** `validate` reports an error

#### Scenario: Policy named is a draft
- **WHEN** an intention carries `firmed_under` naming a policy whose `stability` is `tentative`
- **THEN** `validate` reports an error naming the intention and the policy, saying to re-firm by the person's own act or set the intention tentative

#### Scenario: Policy withdrawn after firming
- **WHEN** a person sets a policy tentative, or retires it, after a harness has firmed an intention under it
- **THEN** `validate` reports that intention in error with the same two ways out

#### Scenario: Terminus carrying firmed_under
- **WHEN** a merged terminus carries `stability: firm` and `firmed_under` naming a policy of the subject
- **THEN** `validate` reports an error with code `firmed_under_terminus` saying no policy applies to a terminus

#### Scenario: Authorised firming passes
- **WHEN** a firm intention with a harness source carries `firmed_under` naming an active, firm terminus of the same subject with `auto_firm`
- **THEN** `validate` reports nothing for it

### Requirement: Instance and placement errors
Validation SHALL report an error for two active intentions carrying `instance-of` the same recurring intention and the same `occurrence`; for an instance whose `occurrence` lies outside its recurring intention's calendar anchor, in a workspace older than `intentions/0.3`; for a placement whose `start` is a calendar day and whose `duration` is not whole days; for a placement that lies outside its own intention's window bounds; for a RESOLUTION whose `selector` names anything other than `person` or a terminus of the intention's subject carrying `auto_select`, whatever that terminus's current stability or retirement; and for `transparent: true` on a commitment whose `origin` is a resolution. Validation SHALL NOT compute consistency flags.

#### Scenario: Duplicate active instance
- **WHEN** two active intentions each carry `serves: [{id: int_S, role: instance-of}]` and `occurrence: 2026-09-15`
- **THEN** `validate` reports an error naming both

#### Scenario: Retired duplicate tolerated
- **WHEN** one of the two instances carries a `retired` record
- **THEN** `validate` does not report a duplicate

#### Scenario: Occurrence outside the recurring window
- **WHEN** in a 0.2 workspace an instance carries `occurrence: 2027-03-02` and its recurring intention's window is `2026-09/2026-12`
- **THEN** `validate` reports an error

#### Scenario: Placement outside window
- **WHEN** an intention with `window.calendar: 2026-W37` carries a placement starting 2026-09-21T10:00:00+10:00
- **THEN** `validate` reports an error

#### Scenario: Selector is not a policy
- **WHEN** a resolution file carries `selector: int_X` and int_X has a window or no `auto_select`
- **THEN** `validate` reports an error

#### Scenario: Transparent resolution-born commitment
- **WHEN** a commitment file carries `origin: {resolution: res_A}` and `transparent: true`
- **THEN** `validate` reports an error

#### Scenario: Flags are not findings
- **WHEN** two placed intentions overlap
- **THEN** `validate` reports nothing about it and `check` does

### Requirement: Warnings and info
Validation SHALL report a warning for a cached `version` that disagrees with the computed value, for an object file with no `version`, for any drift between `index.yaml` and the files, for an intention that reaches no firm terminus of its own subject (code `unserved`), for an unretired intention with an `in-order-to` or `instance-of` link to an intention retired as `abandoned` (code `abandoned_end`), naming the dependent and the abandoned end and suggesting it be retired or re-pointed, while a link to one retired as `fulfilled` raises nothing, for a RESOLUTION record whose `selector` names a policy that has since been set tentative or retired (code `selector_withdrawn`), as an act authorised when it happened under a policy since withdrawn; the placement it produced stands and is the person's to keep or re-resolve, and for an intention, retired or not, whose `external` `system` and `uid` match an unretired commitment's `external` (code `hold_imported`), reported on the intention once per matching commitment, naming the commitment, the link and the fixes: if the commitment is the intention's own hold imported before it was recognised, cancel the commitment; if it is a real event that shares the UID, clear the intention's `external` (offered only for an unretired intention). It SHALL report at info level every activity or conditional term used by exactly one object, the absence of `intentions.md`, every tentative terminus as a draft (code `draft_terminus`), and any unknown key under `resolver` or `generation` in `intentions.yaml`, naming `week_start` as no longer a key and `generation.horizon` as replaced by `resolver.horizon` when that is what it finds.

#### Scenario: Stale version
- **WHEN** a file's `version` differs from the computed value
- **THEN** `validate` reports a warning naming the file and both values

#### Scenario: Missing version
- **WHEN** a file carries no `version`
- **THEN** `validate` reports a warning and exits 0 if nothing else is wrong

#### Scenario: Selected under a policy since withdrawn
- **WHEN** a resolution record's `selector` names a policy that has since been set tentative or retired
- **THEN** `validate` reports a warning with code `selector_withdrawn` on the record and exits 0 for it

#### Scenario: Stale week_start
- **WHEN** `intentions.yaml` carries `resolver.week_start`
- **THEN** `validate` reports it at info level

#### Scenario: Stale generation horizon
- **WHEN** `intentions.yaml` carries `generation.horizon`
- **THEN** `validate` reports it at info level saying `resolver.horizon` is the planning horizon, and the value is ignored

#### Scenario: Lonely term
- **WHEN** only one object uses the term `piano-practice`
- **THEN** `validate` reports it at info level and exits 0

#### Scenario: Draft terminus
- **WHEN** a terminus is `tentative`
- **THEN** `validate` reports it at info level with code `draft_terminus` and exits 0

#### Scenario: Abandoned end
- **WHEN** an unretired int_A serves int_B `in-order-to` and int_B is retired as `abandoned`
- **THEN** `validate` reports a warning with code `abandoned_end` on int_A naming int_B, and exits 0 for it

#### Scenario: Ended arrangement
- **WHEN** a recurring intention serving a firm terminus is retired as `abandoned` and two of its instances are unretired
- **THEN** `validate` reports each instance with `abandoned_end` naming the recurring intention, and neither as `unserved`

#### Scenario: Fulfilled end is silent
- **WHEN** an unretired int_A serves int_B `in-order-to` and int_B is retired as `fulfilled`
- **THEN** `validate` reports nothing about the link

#### Scenario: Hold imported before it was recognised
- **WHEN** int_A carries `external: {system: icalendar, uid: U}` and unretired cmt_X with `origin: import` carries `external: {system: icalendar, uid: U}`
- **THEN** `validate` reports a warning with code `hold_imported` on int_A naming cmt_X, `icalendar:U`, `commitment cancel cmt_X` and `intention edit int_A --clear-external`, and exits 0 for it

#### Scenario: Retired intention offers only the cancel
- **WHEN** int_A, retired as `fulfilled`, carries the link an unretired commitment also carries
- **THEN** `validate` reports `hold_imported` on int_A naming `commitment cancel` and not `--clear-external`

#### Scenario: Recurring import
- **WHEN** three unretired commitments carry the link int_A carries
- **THEN** `validate` reports three `hold_imported` warnings on int_A, one naming each commitment

#### Scenario: Cancelled duplicate is quiet
- **WHEN** the commitment sharing int_A's `external` is retired as `cancelled`
- **THEN** `validate` reports no `hold_imported` for the pair

#### Scenario: Same UID under another system
- **WHEN** int_A carries `{system: icalendar, uid: U}` and an unretired commitment carries `{system: jscalendar, uid: U}`
- **THEN** `validate` reports no `hold_imported`

### Requirement: Order is never a finding
Validation SHALL NOT report the arrangement of fields in a file.

#### Scenario: Reordered file
- **WHEN** a valid file lists its keys in reverse canonical order
- **THEN** `validate` reports nothing for it

### Requirement: Every intention reaches a terminus
Validation SHALL report with code `unserved`, at error level in a `intentions/0.2` workspace and at warning level in a `intentions/0.1` workspace, every active intention that is not a terminus and does not reach a firm, active terminus of its own `subject` through its `serves` graph by any path of `in-order-to`, `for-the-sake-of` and `instance-of` references. Reachability SHALL be the test, not the presence of an entry: a chain that ends on an intention with a window or a duration, or on a terminus that is `tentative`, or only on termini of another subject, is unserved. A generated instance SHALL reach a terminus through the recurring intention it is `instance-of`. The walk SHALL pass through retired intentions: at a link whose target is retired as `superseded` it SHALL continue at the target's `superseded_by`, and when that is a list it SHALL continue at each successor and ground if any of them grounds; at a link whose target is retired as any other kind it SHALL continue through the target's own `serves`. A terminus SHALL ground the walk only when it is firm and unretired, so a retired terminus grounds nothing while a superseded terminus grounds through its successor or, superseded by a list, through any of its successors. A walk that reaches an intention it has already visited, through `superseded_by` or otherwise, SHALL end there without grounding, on each branch of a split alike. An intention in a serves cycle SHALL be reported as a cycle error and SHALL NOT also be reported as unserved. The message SHALL name the intention and the fix: a firm terminus of the subject to serve when one exists, else the draft terminus to firm, else that the workspace needs a terminus first; when the walk reached a retired terminus the message SHALL name it as retired. Validation SHALL report at info level, with code `draft_terminus`, every active terminus whose `stability` is `tentative`.

#### Scenario: Chain ends on a scheduled intention
- **WHEN** int_A serves int_B `in-order-to`, int_B has a window and a duration, and int_B has no `serves`
- **THEN** `validate` reports int_A and int_B as `unserved` at warning level and exits 0

#### Scenario: Chain ends on a tentative terminus
- **WHEN** int_A serves int_T `for-the-sake-of`, int_T has no window, duration or serves, and int_T is `tentative`
- **THEN** `validate` reports int_A as `unserved` naming int_T as the draft to firm, and int_T as `draft_terminus` at info level

#### Scenario: Instance reaches through the recurring intention
- **WHEN** an instance carries only `instance-of` to a recurring intention that serves a firm terminus of the same subject
- **THEN** `validate` reports nothing for the instance

#### Scenario: Another subject's terminus
- **WHEN** Ada's intention serves Priya's firm terminus `for-the-sake-of` and no terminus of Ada's
- **THEN** `validate` reports Ada's intention as `unserved`

#### Scenario: Workspace without termini under 0.1
- **WHEN** a 0.1 workspace holds intentions and no terminus
- **THEN** `validate` reports every non-terminus intention as `unserved` at warning level, saying the workspace needs a terminus first, and exits 0

#### Scenario: Workspace without termini under 0.2
- **WHEN** a 0.2 workspace holds intentions and no terminus
- **THEN** `validate` reports every non-terminus intention as `unserved` at error level and exits 4

#### Scenario: Served through a means
- **WHEN** int_A serves int_B `in-order-to` and int_B serves the subject's firm terminus `for-the-sake-of`
- **THEN** `validate` reports nothing for int_A or int_B

#### Scenario: Cycle is not doubled
- **WHEN** int_A and int_B serve each other
- **THEN** `validate` reports each as a `cycle` error and neither as `unserved`

#### Scenario: Retired intentions are not checked
- **WHEN** a retired intention reaches no terminus
- **THEN** `validate` reports nothing for it

#### Scenario: Superseded reason
- **WHEN** int_A serves int_T `for-the-sake-of`, and int_T is retired as `superseded` with `superseded_by` naming a firm terminus int_U of the same subject
- **THEN** `validate` reports nothing for int_A

#### Scenario: Abandoned reason
- **WHEN** int_A's only ground is int_T and int_T is retired as `abandoned`
- **THEN** `validate` reports int_A as `unserved`, naming int_T as a retired terminus

#### Scenario: Through a fulfilled means
- **WHEN** int_A serves int_B `in-order-to`, int_B is retired as `fulfilled`, and int_B serves a firm terminus
- **THEN** `validate` reports nothing for int_A

#### Scenario: Supersession loop
- **WHEN** int_B is retired as `superseded` by int_C, int_C as `superseded` by int_B, and int_A serves int_B `in-order-to`
- **THEN** `validate` reports int_A as `unserved` and terminates

#### Scenario: Split with one firm successor
- **WHEN** int_A serves int_T `for-the-sake-of`, and int_T is retired as `superseded` by `[int_U, int_V]`, int_U tentative and int_V firm, both termini of the subject
- **THEN** `validate` reports no `unserved` for int_A

#### Scenario: Split with only drafts
- **WHEN** int_A's only ground is int_T, retired as `superseded` by `[int_U, int_V]`, both tentative
- **THEN** `validate` reports int_A as `unserved`, naming the drafts to firm

#### Scenario: Split then merge
- **WHEN** int_T is superseded by `[int_U, int_V]`, int_U and int_V are each superseded by firm int_W, and int_A serves int_T
- **THEN** `validate` reports no `unserved` for int_A and terminates

### Requirement: Habit errors
Validation SHALL report an error with code `habit_not_recurring` for an intention carrying `habit: true` without `cadence`, which covers instances and termini, and an error with code `habit_format` for an intention carrying `habit: true` in a workspace whose `format` is `intentions/0.1`, naming `intentions migrate` as the fix. Each finding SHALL name the intention and the field.

#### Scenario: Habit on an instance
- **WHEN** a generated instance carries `habit: true`
- **THEN** `validate` reports `habit_not_recurring` naming the instance and exits 4

#### Scenario: Habit in a 0.1 workspace
- **WHEN** a recurring intention in a 0.1 workspace carries `habit: true` by merge
- **THEN** `validate` reports `habit_format` naming the intention and `migrate`, exits 4, and reports no `stale_version` for a cached version computed without `habit`

### Requirement: Hold link errors
`validate` SHALL report as errors, under either format:
- `hold_unplaced`: an intention carrying `external` with no `placement`;
- `hold_with_parties`: an intention carrying `external` and `parties`, naming the commitment as the place for the link;
- `hold_duplicate`: an intention carrying the same `external` `system` and `uid` as another, retired or not, reported on each holder after the first in id order and naming the first.

An unknown `external.system` or an empty `uid` on an intention SHALL be reported as on a commitment.

#### Scenario: Merged link on an intention with parties
- **WHEN** a merged intention with `parties` carries `external`
- **THEN** `validate` reports `hold_with_parties` naming the intention and exits non-zero

#### Scenario: Merged duplicate
- **WHEN** two branches each record a hold with the same `system` and `uid` on different intentions
- **THEN** `validate` reports one `hold_duplicate` on the later id, naming the earlier

#### Scenario: Same UID under different systems
- **WHEN** one intention carries `{system: icalendar, uid: x}` and another `{system: jscalendar, uid: x}`
- **THEN** `validate` reports no `hold_duplicate`

#### Scenario: Valid hold under 0.1
- **WHEN** a placed solo intention in an `intentions/0.1` workspace carries `external`
- **THEN** `validate` reports no finding for it and no `stale_version`

### Requirement: Import and adoption findings
`validate` SHALL report, under either format:
- as errors, for an unretired commitment with `origin: import` naming an intention: `adopted_subject_not_party` when the intention's `subject` is not among its parties, `adopted_with_parties` when the intention has `parties`, `adopted_with_hold` when the intention carries `external`;
- as an error, `intention_two_commitments` on each intention that two or more unretired commitments name, naming them;
- as a warning, `adopted_moved` on an unretired imported commitment named by an unretired intention whose placement differs from it in start instant, duration or location, naming the intention and `commitment adopt` as the fix;
- at info level, `directed_at_no_one` on an unretired imported commitment with exactly one party, no `intention`, and an `external` no intention carries, saying it may be better recorded as an intention that adopts it;
- at info level, `calendar_addresses_missing` on `intentions.yaml` when the workspace holds an imported commitment and declares no `calendar.addresses`.

#### Scenario: Merged adoption of an intention with parties
- **WHEN** a merged imported commitment names an intention with `parties`
- **THEN** `validate` reports `adopted_with_parties` and exits non-zero

#### Scenario: Two commitments for one intention
- **WHEN** two unretired commitments name int_A
- **THEN** `validate` reports `intention_two_commitments` on int_A naming both

#### Scenario: Event moved
- **WHEN** an adopted commitment's start is later than its intention's placement
- **THEN** `validate` reports `adopted_moved` naming both and exits 0 for it

#### Scenario: Ticket directed at no one
- **WHEN** an unretired imported commitment's only party is the subject and it names no intention
- **THEN** `validate` reports `directed_at_no_one` and exits 0 for it

#### Scenario: Own hold is not a ticket
- **WHEN** that commitment's `external` equals an intention's
- **THEN** `validate` reports `hold_imported` and no `directed_at_no_one`

#### Scenario: Addresses missing
- **WHEN** a workspace holds an imported commitment and no `calendar.addresses`
- **THEN** `validate` reports `calendar_addresses_missing` at info level

### Requirement: Zone findings
`validate` SHALL report at warning level, on the object, for every placement `start` carrying a zone on an intention, a commitment or a RESOLUTION record:
- `zone_unknown` when this binary's tz database does not know the zone, naming it and saying the instant is taken from the offset;
- otherwise `zone_offset_mismatch` when the written offset differs from the zone's offset at that instant, naming both offsets and a replacing selection (`select <int> --replace`) as the fix.

A `start` in UTC (`Z`) with a zone SHALL raise neither.

#### Scenario: Rules changed since selection
- **WHEN** a placement's start is `2026-07-15T10:00:00+11:00[Australia/Melbourne]`, when Melbourne is at `+10:00`
- **THEN** `validate` reports `zone_offset_mismatch` naming `+11:00`, `+10:00` and `--replace`, and exits 0 for it

#### Scenario: Unknown zone
- **WHEN** a placement's start carries `[Mars/Olympus_Mons]`
- **THEN** `validate` reports `zone_unknown` naming it and exits 0 for it

### Requirement: Split terminus errors
A `retired.superseded_by` that is a YAML sequence SHALL decode on any object, and validation SHALL report with code `superseded_by` at error level, naming the object: a list on anything but a terminus; a list of fewer than two entries; and a list with a repeated entry. Each entry of a list SHALL be an outbound reference, reported as dangling when it resolves to no file, and reported with code `terminus_successor` when it names anything but a terminus of the same subject. An entry naming the terminus itself SHALL be reported with code `superseded_by`. A list in any order SHALL be accepted, and the order SHALL raise no finding.

#### Scenario: List on a scheduled intention
- **WHEN** an intention with a window carries `retired: {kind: superseded, superseded_by: [int_U, int_V]}`
- **THEN** `validate` reports an error with code `superseded_by` naming the intention, and the file still loads

#### Scenario: One-element list
- **WHEN** a terminus carries `superseded_by: [int_U]`
- **THEN** `validate` reports an error with code `superseded_by` saying a single successor is written as an id

#### Scenario: Repeated entry
- **WHEN** a terminus carries `superseded_by: [int_U, int_U]`
- **THEN** `validate` reports an error with code `superseded_by`

#### Scenario: Entry of another subject
- **WHEN** Ada's terminus is superseded by `[int_U, int_P]` and int_P is Priya's terminus
- **THEN** `validate` reports `terminus_successor` naming int_P

#### Scenario: Dangling entry
- **WHEN** a terminus is superseded by `[int_U, int_X]` and int_X has no file
- **THEN** `validate` reports a dangling reference naming int_X

#### Scenario: Unsorted list
- **WHEN** a terminus is superseded by `[int_V, int_U]`, both termini of its subject
- **THEN** `validate` reports nothing about the order

### Requirement: Split terminus dependents
Validation SHALL report at info level, with code `split_terminus`, every unretired intention with a `serves` entry whose supersession chain from its target passes through an intention retired as `superseded` by a list. The chain SHALL be followed through single successors until it reaches an intention not retired as `superseded`, an intention already visited, or a split, and SHALL stop at the first split. The finding SHALL name the intention, the split terminus and its successors, with re-pointing the `serves` entry to the successor or successors it is for as the fix. It SHALL be reported once per intention and split terminus. A one-to-one supersession, a retired dependent and a desire SHALL raise no such finding. The finding SHALL NOT make `validate` exit non-zero.

#### Scenario: Dependent of a split
- **WHEN** unretired int_A serves int_T `for-the-sake-of` and int_T is superseded by `[int_U, int_V]`
- **THEN** `validate` reports `split_terminus` at info level naming int_A, int_T, int_U and int_V, and re-pointing as the fix

#### Scenario: Through a single supersession first
- **WHEN** int_A serves int_S, int_S is superseded by int_T, and int_T is superseded by `[int_U, int_V]`
- **THEN** `validate` reports `split_terminus` for int_A naming int_T

#### Scenario: Re-pointed
- **WHEN** int_A's `serves` entry is edited from int_T to int_U
- **THEN** `validate` reports no `split_terminus` for int_A

#### Scenario: Desire serving a split terminus
- **WHEN** a desire serves int_T and int_T is superseded by a list
- **THEN** `validate` reports no `split_terminus` for the desire

### Requirement: Layout and occurrence findings
In an `intentions/0.3` workspace validation SHALL report at error level: `misplaced_file` for a file not at its derived path, naming that path and `migrate`; `duplicate_file` for a second file of an id that also has one at its derived path, naming both; `id_no_month` for a file whose id is not a UUIDv7; and `cadence_open_start` for an unretired recurring intention whose calendar anchor has no start, which writes SHALL refuse as well. It SHALL report at info level `occurrence_not_yielded` for an unretired instance whose unretired recurring intention no longer yields its `occurrence`.

#### Scenario: File at the old path
- **WHEN** a 0.3 workspace holds `intentions/<id>.yaml`
- **THEN** `validate` exits 4 naming the file, its month path and `migrate`

#### Scenario: The rule moved
- **WHEN** a placed instance has `occurrence: 2026-09-22`, a Tuesday, and the cadence is edited to `BYDAY=WE`
- **THEN** `validate` reports `occurrence_not_yielded` at info level and exits 0


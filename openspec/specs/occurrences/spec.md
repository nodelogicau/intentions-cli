# occurrences Specification

## Purpose
What a recurring intention yields under `intentions/0.3`: occurrences computed when read, the addresses that name them, the acts that write one as an instance, and the verb that lists them.
## Requirements
### Requirement: Occurrences are computed and have addresses
In an `intentions/0.3` workspace the occurrences of an unretired recurring intention that is not held as habit SHALL be computed from its `cadence` and `window` on every read and SHALL NOT be written by one. An occurrence SHALL be named by its address, `<recurring id>@<YYYY-MM-DD>`, and every verb and tool that takes an intention to act on, resolve, show, bound, check or refer to SHALL accept one. An address SHALL never be written to a file. It SHALL name the instance carrying that `occurrence` where one exists, the unretired one where there is one, and otherwise the computed occurrence.

The occurrences in view SHALL be those whose window ends after now and starts before now plus `resolver.horizon`, with none for a day that has an instance, retired or not. `unresolved` and `check` SHALL include them by address. A shown occurrence SHALL carry `derived: true` and no `path`.

#### Scenario: Reads write nothing
- **WHEN** `unresolved`, `check`, `resolve`, `occurrences`, `intention show`, `bounds` and `validate` run over a horizon holding four Tuesdays of a weekly recurring intention
- **THEN** each considers them and no file is created or changed

#### Scenario: A window past midnight
- **WHEN** a daily recurring intention has `clock: 23:00/00:30` and now is 00:10 local time on 2026-10-10
- **THEN** the occurrence 2026-10-09 is in view, and at 00:40 it is not

#### Scenario: A fortnight keeps its start
- **WHEN** `FREQ=WEEKLY;INTERVAL=2;BYDAY=SA` from 2026-09-19 is listed on 2026-09-20 and again on 2026-09-28
- **THEN** both give 2026-10-03, 2026-10-17 and 2026-10-31

### Requirement: The first act on an occurrence writes its instance
`select`, `commitment adopt`, `intention edit`, `intention firm`, `intention retire`, `acknowledge` on either side of a flag, and a reference written from another object (`serves`, a relational target, `superseded_by`) SHALL write a computed occurrence as an instance with a new id and the act's `source` and `timestamp`, and SHALL use that id wherever the act stores one. The result SHALL carry `materialised` with the address when the act's own object was one. An act that is refused SHALL write nothing. An act SHALL be refused, with the reason, on a day the cadence does not yield and on an occurrence of a habit or of a retired recurring intention. An act MAY name an occurrence that is past or beyond the horizon.

#### Scenario: Placing
- **WHEN** `select int_R@2026-09-22 --candidate 1` runs
- **THEN** an instance with `occurrence: 2026-09-22` and the placement is written and the RESOLUTION record names its id

#### Scenario: Moving one day
- **WHEN** `intention edit int_R@2026-09-29 --calendar 2026-09-30` runs
- **THEN** the instance keeps `occurrence: 2026-09-29` and no occurrence is computed for that day

#### Scenario: Refused act
- **WHEN** a harness firms an address without `--policy`, or names a day the cadence does not yield
- **THEN** the command exits with code 2 and no file changes

#### Scenario: Referring to one
- **WHEN** an intention is added with `--relative int_R@2026-10-13:FINISHTOSTART`
- **THEN** the instance is written and the file's `target` is its id

### Requirement: Occurrences verb
`intentions occurrences [--from <when>] [--to <when>] [--recurring <id>]... [--now <RFC 3339>]` SHALL list what recurring intentions yield over the range, by default now to now plus `resolver.horizon`, soonest first, and SHALL write nothing. `--from` and `--to` SHALL take an RFC 3339 time or a calendar expression, whose start and end they use. Each entry SHALL carry `recurring`, `occurrence`, `address`, `title`, the computed `window`, `start` and `end`, and where an instance exists its id as `instance`, with `retired` and `placement` when it has them. A recurring intention named with `--recurring` that has none SHALL be listed under `skipped` with the reason. `intention list` SHALL list only intentions that have files.

#### Scenario: Mixed listing
- **WHEN** September and October are listed, with one Tuesday placed and one skipped
- **THEN** every Tuesday is listed once and those two carry the id of their instance

#### Scenario: A named habit
- **WHEN** `occurrences --recurring int_R` runs and int_R is a habit
- **THEN** none is listed and `skipped` says it is held as habit


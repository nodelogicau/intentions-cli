## ADDED Requirements

### Requirement: Layout and occurrence findings
In an `intentions/0.3` workspace validation SHALL report at error level: `misplaced_file` for a file not at its derived path, naming that path and `migrate`; `duplicate_file` for a second file of an id that also has one at its derived path, naming both; `id_no_month` for a file whose id is not a UUIDv7; and `cadence_open_start` for an unretired recurring intention whose calendar anchor has no start, which writes SHALL refuse as well. It SHALL report at info level `occurrence_not_yielded` for an unretired instance whose unretired recurring intention no longer yields its `occurrence`.

#### Scenario: File at the old path
- **WHEN** a 0.3 workspace holds `intentions/<id>.yaml`
- **THEN** `validate` exits 4 naming the file, its month path and `migrate`

#### Scenario: The rule moved
- **WHEN** a placed instance has `occurrence: 2026-09-22`, a Tuesday, and the cadence is edited to `BYDAY=WE`
- **THEN** `validate` reports `occurrence_not_yielded` at info level and exits 0

## MODIFIED Requirements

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

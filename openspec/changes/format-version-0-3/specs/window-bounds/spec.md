## MODIFIED Requirements

### Requirement: Cadence expansion
Expansion SHALL produce the calendar days a cadence generates within a window's calendar bounds, seeded from the first local day of that anchor's lower bound, or from the start of a caller-supplied horizon when the lower bound is open. A horizon SHALL NOT move the seed of a rule whose anchor has a start: it only limits the days returned, so `INTERVAL` and `COUNT` count from the anchor whenever they are asked. `FREQ=WEEKLY` without `BYDAY` SHALL take the seed's weekday. `WKST` SHALL default to `MO` unless the rule states otherwise. The result SHALL be EDTF day granules in order.

#### Scenario: Tuesdays in a range
- **WHEN** `FREQ=WEEKLY;BYDAY=TU` is expanded over `2026-09/2026-10`
- **THEN** the result is every Tuesday from 2026-09-01 to 2026-10-27 inclusive

#### Scenario: Seed from the anchor
- **WHEN** `FREQ=WEEKLY` is expanded over `2026-09-16/2026-12`
- **THEN** every occurrence is a Wednesday and the first is 2026-09-16

#### Scenario: Seed from the horizon
- **WHEN** `FREQ=MONTHLY` is expanded over `../2026-12` with a horizon starting 2026-09-10
- **THEN** occurrences fall on the tenth of each month from September

#### Scenario: A horizon does not restart an interval
- **WHEN** `FREQ=WEEKLY;INTERVAL=2;BYDAY=SA` is expanded over `2026-09-19/..` with a horizon starting 2026-09-28
- **THEN** the first day is 2026-10-03 and the next 2026-10-17

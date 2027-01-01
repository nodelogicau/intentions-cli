## ADDED Requirements

### Requirement: The skill acts on occurrences by address
The embedded skill SHALL say that a recurring intention's occasions are computed and listed by `occurrences` and `unresolved`; that one is acted on by its address; that the skill never writes instances ahead of an act; that an occasion nobody acted on leaves no record and is never reported as done or missed; and that `generate` is for workspaces older than `intentions/0.3`.

#### Scenario: Skill read
- **WHEN** the embedded skill is read
- **THEN** it gives the address form, `occurrences`, and how to skip, move and mark done one occasion

## MODIFIED Requirements

### Requirement: The skill names the 0.2 format and migration
The embedded skill SHALL use the 0.2 names (`--capacity`, `--activities`), SHALL state that a person's own act is the absence of `firmed_under` on an object and `selector: person` on a record, and SHALL say how a workspace moves to 0.3: run `migrate --check`, walk up any unserved intention, then `migrate` on a clean checkout and review the diff; the harness reports and never runs the migration, or asks for `--prune`, unasked.

#### Scenario: Skill states migration
- **WHEN** the embedded skill is read
- **THEN** it names `migrate --check`, says the person runs the migration, and uses `--capacity` and `--activities`

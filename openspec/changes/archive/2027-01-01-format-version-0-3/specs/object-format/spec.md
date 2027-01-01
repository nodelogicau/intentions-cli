## ADDED Requirements

### Requirement: Misplaced files
In an `intentions/0.3` workspace a file under a type directory but not at its derived path SHALL still be read, and a write to its object SHALL move it there. Where an id has files at two paths the one at the derived path SHALL be read and no write SHALL remove the other; where neither is at it, verbs other than `validate` and `index` SHALL refuse the workspace, naming both. An id that is not a UUIDv7 derives no month; its file SHALL be read where it is.

#### Scenario: File at the old path
- **WHEN** a merge leaves a placed intention at `intentions/<id>.yaml` in a 0.3 workspace
- **THEN** its placement still occupies time, and the next edit leaves one file, in its month

#### Scenario: Two copies that differ
- **WHEN** an id has files at both `intentions/<id>.yaml` and its month path
- **THEN** the one at the month path is read, and an edit leaves the other alone

### Requirement: Migration from intentions/0.2
`intentions migrate [--check] [--prune]` SHALL move a 0.2 workspace to `intentions/0.3`: each file to its derived path with its content unchanged, then `format`, then the index. No version SHALL change. It SHALL refuse, writing nothing, while an unretired recurring intention's window has no start, an id yields no month, or an object has two files with different content, naming each. On a 0.3 workspace it SHALL move misplaced files and do nothing where there are none. An interrupted run SHALL be finished by the next one.

With `--prune`, and only then, it SHALL first delete each instance that says nothing beyond its rule: unretired, with no `placement`, `external` or acknowledgement, referred to by nothing, whose unretired recurring intention yields its `occurrence`, and equal to the computed occurrence in every field but `id`, `version`, `source` and `timestamp`. An instance sharing its occurrence with a retired one SHALL be kept, since deleting it would leave the day skipped. The instances SHALL be listed on stderr before any is deleted, with a statement when the workspace is not in a git work tree, and the result SHALL carry `pruned`, `instances_kept`, `moved` and `version_controlled`. `--prune` on a 0.3 workspace SHALL be refused.

#### Scenario: Default migration
- **WHEN** a 0.2 workspace holding untouched instances is migrated
- **THEN** every file is at its month path with identical bytes and every instance remains

#### Scenario: Pruning
- **WHEN** it is migrated with `--prune`
- **THEN** untouched instances are listed and deleted, every placed, retired, edited, acknowledged or referenced one remains, and the same days are computed afterwards

#### Scenario: No start
- **WHEN** a recurring intention has `window.calendar: ../2026-12`
- **THEN** the command exits with code 2 naming it and a start date as the fix, and nothing is written

#### Scenario: Late branch
- **WHEN** a branch cut before migration adds `intentions/<id>.yaml` to a 0.3 workspace and `migrate` runs
- **THEN** the file is moved unchanged and the index regenerated

## MODIFIED Requirements

### Requirement: File name and directory match the object
Each object SHALL be stored as `<id>.yaml` in `desires/`, `intentions/`, `availability/`, `commitments/`, or `resolutions/` according to its prefix, and, in an `intentions/0.3` workspace, in a subdirectory `<YYYY-MM>` named for the UTC month of the instant in its id's UUIDv7. The path SHALL come from the id and the workspace's `format` alone, never from what directories exist, so no edit moves a file. The `id` inside SHALL equal the file name.

#### Scenario: Mismatch detected
- **WHEN** `intentions/int_A.yaml` contains `id: int_B`
- **THEN** `validate` reports an error for that file

#### Scenario: Month is UTC
- **WHEN** an intention is minted at 08:00 on 2027-01-01 in Melbourne
- **THEN** its file is under `intentions/2026-12/`

### Requirement: Format versions read and written
This binary SHALL write `intentions/0.3` and SHALL read `intentions/0.1`, `intentions/0.2` and `intentions/0.3`. An object SHALL be read, projected and written under the format of its workspace: a `intentions/0.1` workspace keeps the 0.1 names, the 0.1 `origin` shape and the 0.1 rules until migrated, a `intentions/0.2` workspace keeps flat type directories and generated instances until migrated, and loading and re-saving any of its files SHALL produce identical bytes and an unchanged version. The decoder SHALL accept either spelling of `capacity`/`duration` and `activities`/`conditional` and either `origin` shape in any workspace, the cached-version warning being what reports a file in the other spelling. A workspace whose `format` names a version this binary does not implement SHALL be refused for read and write, naming both versions.

#### Scenario: 0.1 workspace byte-stable
- **WHEN** a 0.1 workspace holding an availability with `conditional` and a commitment with `origin: {resolution: res_A}` is loaded and every object re-saved
- **THEN** every file is byte-identical and every version unchanged

#### Scenario: Write into a 0.1 workspace
- **WHEN** `availability add --capacity PT2H …` is run in a 0.1 workspace
- **THEN** the file carries `duration: PT2H`

#### Scenario: Newer format refused
- **WHEN** a workspace's `format` is `intentions/0.4`
- **THEN** every verb refuses, naming `intentions/0.4` and the versions this binary reads

### Requirement: Migration from intentions/0.1
`intentions migrate [--check]` SHALL move a workspace from `intentions/0.1` through `intentions/0.2` to `intentions/0.3` in one act, and SHALL be the only way `format` changes. It SHALL refuse while any intention is unserved under the 0.2 rule, naming them, or while Migration from intentions/0.2 would refuse, and every refusal SHALL come before the first write. Otherwise it SHALL, in order: rewrite each commitment's `origin` to the 0.2 shape; rename `duration` to `capacity` and `conditional` to `activities` on every availability; recompute every version under 0.2; rewrite `counterpart_version` on every acknowledgement whose stored value equalled its counterpart's version before migration, to the counterpart's new version, leaving an already-lapsed acknowledgement alone; regenerate the index; and rewrite `format`. It SHALL then do what Migration from intentions/0.2 says. Nothing else SHALL change: no id, no field a person wrote, no `source`, no `timestamp`, no `retired` record. `--check` SHALL report what would change and write nothing. The result SHALL list the objects and acknowledgements rewritten and the format before and after.

#### Scenario: Migration refused while unserved
- **WHEN** a 0.1 workspace holding an unserved intention is migrated
- **THEN** the command exits with code 2 naming the intention and `format` is unchanged

#### Scenario: Acknowledgement carried across
- **WHEN** an intention carries an acknowledgement whose counterpart is a resolution-born commitment and the workspace is migrated
- **THEN** the acknowledgement's `counterpart_version` is the commitment's new version and `check` still treats the flag as acknowledged

#### Scenario: Lapsed acknowledgement left alone
- **WHEN** an acknowledgement's `counterpart_version` already disagreed with its counterpart before migration
- **THEN** it is unchanged after migration

#### Scenario: Nothing else moves
- **WHEN** a 0.1 workspace with no commitments, no availability and no acknowledgements is migrated
- **THEN** only `format`, the index, the recomputed `version` lines and the files' directories change

#### Scenario: Check writes nothing
- **WHEN** `migrate --check` is run
- **THEN** the report lists the ids that would change and no file is modified

# Workspace

## Purpose

Creating, configuring and discovering an Intentions workspace: `init`, the `intentions.yaml` marker, the directory layout, the `.intentions` pointer, the `workspace` verb and the pointer-writing verb.
## Requirements
### Requirement: Workspace initialisation
`intentions init [dir] [--pointer]` SHALL create `intentions.yaml` carrying `format: intentions/0.3`, the directories `desires/`, `intentions/`, `availability/`, `commitments/`, `resolutions/`, an empty `index.yaml`, and an `intentions.md` stub. It SHALL require an author (`--author` or `INTENTIONS_AUTHOR`) and SHALL accept `--subject`, `--timezone`, `--hemisphere`, `--availability-horizon`, `--horizon` (`resolver.horizon`, the one planning horizon). There SHALL be no `--generation-horizon`. There SHALL be no `--week-start`. With `--pointer` and an explicit `dir` other than the current directory, it SHALL also write `./.intentions` containing the relative path to `dir`; `--pointer` without such a `dir` SHALL be a usage error. It SHALL refuse with exit code 1 when `intentions.yaml` already exists. A workspace created before `desires/` existed SHALL gain the directory on its first desire write.

#### Scenario: Minimal configuration written
- **WHEN** `intentions init ./planning --author https://example.com/people/ada --subject https://example.com/people/ada --timezone Australia/Melbourne --hemisphere south` is run
- **THEN** `planning/intentions.yaml` carries `format: intentions/0.3`, `hash: sha256`, `resolver.timezone: Australia/Melbourne`, `resolver.hemisphere: south`, `availability.default_horizon: P13W`, `resolver.horizon: P4W`, and no `generation` section, `defaults.subject`, and `defaults.source.author`, and no `resolver.week_start`

#### Scenario: Five type directories
- **WHEN** `init` runs
- **THEN** `desires/`, `intentions/`, `availability/`, `commitments/` and `resolutions/` exist

#### Scenario: Organisation workspace without default subject
- **WHEN** `init` is run without `--subject`
- **THEN** `intentions.yaml` carries no `defaults.subject`

#### Scenario: Existing workspace refused
- **WHEN** `init` targets a directory that already contains `intentions.yaml`
- **THEN** the command exits with code 1 and no file is modified

#### Scenario: Unknown timezone refused
- **WHEN** `init --timezone Mars/Olympus` is run
- **THEN** the command exits with code 2 naming the timezone

#### Scenario: Week start flag gone
- **WHEN** `init ./x --author a --week-start sunday` is run
- **THEN** the command exits with code 2 naming an unknown flag

#### Scenario: Init with pointer
- **WHEN** `intentions init ./planning --pointer --author a` is run at a repository root
- **THEN** `./.intentions` contains `planning` and `intentions workspace` run from the root resolves to `./planning` through the pointer

#### Scenario: Pointer without a directory
- **WHEN** `intentions init --pointer --author a` is run with no `dir`
- **THEN** the command exits with code 2

#### Scenario: Generation horizon flag gone
- **WHEN** `init ./x --author a --generation-horizon P2W` is run
- **THEN** the command exits with code 2 naming an unknown flag

### Requirement: Configuration file contents
`intentions.yaml` SHALL declare `format` (one of `intentions/0.1`, `intentions/0.2`, `intentions/0.3`; any other value SHALL be refused by every verb naming the file's version and the versions this binary implements), `hash`, `resolver.timezone`, `resolver.horizon` (the one planning horizon, shared by resolution and the occurrences of recurring intentions, absent means `P4W`), `availability.default_horizon`, and `defaults.source.author`. It MAY declare `resolver.hemisphere` (`north` or `south`, absent means `north`), `resolver.step` (an ISO 8601 duration, the candidate grid, absent means `PT15M`), `resolver.scope` (`personal`, `organisation` or `public`, absent means `personal`), `defaults.subject`, and `calendar.addresses` (a map from a subject URI to a list of calendar addresses, each an absolute URI such as `mailto:ben@example.org`, identifying that particular in imported events; no address SHALL appear under two subjects, and the key is outside every projection). It SHALL NOT declare `resolver.week_start` or `generation.horizon`. Keys this implementation does not know SHALL be preserved when the file is rewritten; an unknown key under `resolver` or `generation` SHALL be ignored and reported by `validate` at info level. Every command SHALL fail with a usage error if `format` is none of those or `hash` is not `sha256`.

#### Scenario: Newer format refused
- **WHEN** `intentions.yaml` carries `format: intentions/0.4`
- **THEN** every workspace verb exits with code 2 naming `intentions/0.4` and the versions this binary reads

#### Scenario: Older format accepted
- **WHEN** `intentions.yaml` carries `format: intentions/0.1`
- **THEN** every verb runs under the 0.1 rules and shapes

#### Scenario: Unsupported hash
- **WHEN** `intentions.yaml` carries `hash: sha512`
- **THEN** every workspace verb exits with code 2 naming the admitted algorithm

#### Scenario: Unknown key preserved
- **WHEN** `intentions.yaml` carries a key `custom: 1` and a command rewrites the file
- **THEN** `custom: 1` is still present

#### Scenario: Stale week_start key
- **WHEN** an existing `intentions.yaml` still carries `resolver.week_start: sunday`
- **THEN** every verb runs, weeks are ISO weeks, and `validate` reports the key at info level

#### Scenario: Resolver keys written by init
- **WHEN** `init` runs
- **THEN** `intentions.yaml` carries `resolver.step: PT15M` and `resolver.horizon: P4W`, and no `generation` section

#### Scenario: Stale generation horizon
- **WHEN** an existing `intentions.yaml` still carries `generation.horizon: P2W`
- **THEN** every verb runs, the planning horizon is `resolver.horizon`, and `validate` reports the key at info level

#### Scenario: Invalid step refused
- **WHEN** `intentions.yaml` carries `resolver.step: 15m`
- **THEN** every workspace verb exits with code 2 naming the key

#### Scenario: Calendar addresses
- **WHEN** `intentions.yaml` declares `calendar.addresses` mapping `https://example.org/people/ben` to `[mailto:ben@example.org, mailto:ben@work.example]`
- **THEN** every verb loads it, an import maps either address to that URI, and `config` rewrites keep the key

#### Scenario: Address under two subjects
- **WHEN** `calendar.addresses` lists `mailto:x@example.org` under two subjects
- **THEN** every workspace verb exits with code 2 naming the address

### Requirement: Workspace discovery
Discovery SHALL locate the workspace by, in order: `--workspace`; `INTENTIONS_WORKSPACE`; the nearest ancestor of the current directory (including itself) containing `intentions.yaml` or a `.intentions` file whose trimmed content is a path to a directory containing `intentions.yaml`, relative paths resolved against the pointer's own directory. An `INTENTIONS_WORKSPACE` naming a directory without `intentions.yaml` SHALL be the no-workspace error, never a fallback to search.

#### Scenario: Nearest ancestor wins
- **WHEN** a command runs in `/w/a/b` and both `/w` and `/w/a` contain `intentions.yaml`
- **THEN** `/w/a` is used

#### Scenario: Pointer file
- **WHEN** a command runs in a directory whose ancestor holds `.intentions` containing `/home/ada/planning`
- **THEN** the workspace at `/home/ada/planning` is used

#### Scenario: Bad environment variable
- **WHEN** `INTENTIONS_WORKSPACE` names a directory with no `intentions.yaml` and an ancestor of the current directory does hold one
- **THEN** the command exits with code 5

### Requirement: Workspace verb
`intentions workspace` SHALL print the resolved workspace root, how it was found (`flag`, `env`, `marker`, `pointer`), and the loaded configuration; in JSON mode as one object.

#### Scenario: Report discovery
- **WHEN** `intentions workspace --json` runs inside a workspace found by walking up
- **THEN** stdout carries `root`, `found_by: "marker"`, and `config`

### Requirement: Write a pointer to an existing workspace
`intentions workspace pointer [workspace-dir] [--at <dir>] [--force]` SHALL write a `.intentions` pointer in `--at` (default: the current directory) naming a workspace that already exists, so that the workspace resolves from that directory and below. With no argument it SHALL name the workspace that would be used now, by the ordinary precedence. The target SHALL be written relative when the workspace lies at or below the pointer's directory and absolute otherwise, and the result SHALL report which; with `--json` as `{"pointer", "root", "target", "relative"}`.

It SHALL be a usage error when the pointer directory is the workspace itself, when that directory already contains `intentions.yaml`, or when `--at` is not a directory. Writing a pointer that already names the same target SHALL succeed unchanged; one naming a different target SHALL fail with exit code 1 and leave the file untouched unless `--force` is given.

#### Scenario: Pointer at a repository root
- **WHEN** `intentions workspace pointer ./planning` is run at a repository root
- **THEN** `./.intentions` contains `planning`, the result reports `relative: true`, and a verb run from a subdirectory resolves through the pointer

#### Scenario: Workspace outside the tree
- **WHEN** the workspace lies outside the pointer's directory
- **THEN** the target is absolute, the result reports `relative: false`, and the text output says the pointer is machine-specific

#### Scenario: Existing pointer to a different workspace
- **WHEN** `.intentions` already names another workspace
- **THEN** the command exits with code 1, the file is unchanged, and the message mentions `--force`

#### Scenario: Pointer beside a marker
- **WHEN** the pointer directory already contains `intentions.yaml`
- **THEN** the command exits with code 2 saying the marker wins over a pointer at the same level

### Requirement: Conventions file is not read by tools
`intentions.md` SHALL be created by `init` as a short stub and SHALL NOT be read by any verb.

#### Scenario: Conventions edited freely
- **WHEN** `intentions.md` is replaced with arbitrary text
- **THEN** `validate` behaviour is unchanged

### Requirement: A workspace never writes availability to make a resolution succeed
An availability is an assertion about a particular's capacity, so a workspace SHALL NOT write one for a party in order that a resolution succeed. A party the workspace holds no availability for is untracked rather than unavailable, and resolution treats them as unconstrained; the answer to an intention that will not resolve is to report what stands in the way, never to record a fact nobody asserted.

#### Scenario: No manufactured supply
- **WHEN** an intention naming an external party will not resolve
- **THEN** what stands in the way is reported and no availability whose subject is that party is written

#### Scenario: Declaring capacity narrows it
- **WHEN** a party who was untracked declares one availability
- **THEN** they become tracked, and an intention naming them resolves only within that availability, which is stricter than before they declared it


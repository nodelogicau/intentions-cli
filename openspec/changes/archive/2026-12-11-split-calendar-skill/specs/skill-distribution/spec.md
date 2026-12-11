## ADDED Requirements

### Requirement: The skill set
The binary SHALL embed an ordered set of agent skills, `intentions` first and then `intentions-calendar`, each from `skills/<name>/SKILL.md`. Each file's frontmatter SHALL carry `name` equal to its directory name, a non-empty `description`, and `metadata.version`.

The `intentions` skill SHALL teach the loop, setup, desires, intentions, termini, availability, resolution and selection, retirement, working with git, and formats and migration. The `intentions-calendar` skill SHALL teach importing calendar events as commitments, reading import outcomes, calendar addresses, adopting an event as an intention's occasion, zones across the calendar boundary, calendar holds, and answering, cancelling, declining and listing commitments. Its description SHALL name, as triggers, a calendar event (iCalendar or JSCalendar), an invitation or attendee reply, writing a calendar hold, and answering, cancelling or listing commitments.

A content requirement of this capability that says "the embedded skill" without naming a skill SHALL be read as describing the `intentions` skill.

#### Scenario: Two skills embedded
- **WHEN** the set is listed
- **THEN** it names `intentions` then `intentions-calendar`, and each renders with frontmatter whose `name` equals its directory name

#### Scenario: Calendar rules live in the calendar skill
- **WHEN** the two bodies are searched for `## Rules for commitments`, `commitment import --event` and `--external <`
- **THEN** only the `intentions-calendar` body contains them

### Requirement: The core skill points to the calendar skill and keeps its safety rules
The `intentions` body SHALL carry a `## Commitments and the calendar` section stating that:
- `select` on an intention with parties writes a commitment with every party at `tentative`, and that commitments also come from the person's calendar;
- a party's status is theirs: a harness accepts, declines or cancels a commitment only on the person's word, and no policy authorises it;
- importing calendar events, writing calendar holds, adopting an event, and answering, cancelling or listing commitments are taught by the `intentions-calendar` skill, which is to be read before doing any of them.

The pointer SHALL NOT name a harness-specific loading mechanism. The `intentions` verbs table SHALL NOT carry the commitment or calendar-hold rows.

The `intentions-calendar` body SHALL state that it extends the `intentions` skill and assumes its loop and setup, and SHALL direct its reader to read the `intentions` skill first when it is not already loaded.

#### Scenario: Pointer and safety rule present
- **WHEN** the `intentions` body is read
- **THEN** it names `intentions-calendar`, says to read it before importing an event or writing a hold, and says a commitment is accepted, declined or cancelled only on the person's word

#### Scenario: Calendar defers to core
- **WHEN** the `intentions-calendar` body is read
- **THEN** its opening paragraph names the `intentions` skill as the one it extends, and says to read it first when it is not already loaded

## MODIFIED Requirements

### Requirement: The skill is embedded in the binary
The binary SHALL embed every skill in the set at build time. Each embedded text, rendered for output, SHALL have its frontmatter `metadata.version` set to the binary version (without a leading `v`) and SHALL carry, immediately after the frontmatter's closing `---`, a marker line of the form `<!-- installed by intentions <version>; regenerate with: intentions skill install -->`. Each rendered body SHALL otherwise be byte-identical to its repository file. Every skill in the set SHALL carry the same version.

#### Scenario: Version stamped
- **WHEN** a binary built as version `0.2.1` renders each skill
- **THEN** each frontmatter contains `version: "0.2.1"` and the line after each frontmatter is `<!-- installed by intentions 0.2.1; regenerate with: intentions skill install -->`

#### Scenario: Body unchanged
- **WHEN** each rendered skill is compared with `skills/<name>/SKILL.md` after removing the marker and masking the version line
- **THEN** the two are identical

### Requirement: Show the skill
`intentions skill show [--skill <name>]` SHALL print the rendered skill to stdout: the named skill, or `intentions` when `--skill` is absent. With `--json` it SHALL emit `{"version": <string>, "skill": <string>, "content": <string>}`. An unknown `--skill` SHALL be a usage error (exit 2). It SHALL NOT require a workspace.

#### Scenario: Plain show
- **WHEN** `intentions skill show` is run outside any workspace
- **THEN** stdout begins with `---` and contains `name: intentions`, and the exit code is 0

#### Scenario: Show the calendar skill
- **WHEN** `intentions skill show --skill intentions-calendar` is run
- **THEN** stdout begins with `---` and contains `name: intentions-calendar`

#### Scenario: JSON show
- **WHEN** `intentions skill show --json` is run
- **THEN** the object's `content` equals the plain output, `skill` is `intentions`, and `version` equals the binary version

#### Scenario: Unknown skill
- **WHEN** `intentions skill show --skill nope` is run
- **THEN** the command exits with code 2

### Requirement: Install the skill
`intentions skill install [--harness <preset>]... [--skill <name>]... [--user | --dir <path>] [--file <path>] [--force] [--check]` SHALL write every skill in the set, or only those named by `--skill`, for each selected preset (default `claude`). It SHALL create directories as needed and write atomically.

For skill `<s>`, the preset targets are:
- `claude` → `./.claude/skills/<s>/SKILL.md` (`--user`: `$HOME/.claude/skills/<s>/SKILL.md`);
- `copilot` → `./.github/skills/<s>/SKILL.md` (`--user`: `$HOME/.copilot/skills/<s>/SKILL.md`);
- `agents` → `./.agents/skills/<s>/SKILL.md` (`--user`: `$HOME/.agents/skills/<s>/SKILL.md`);
- `cursor` → `./.cursor/rules/<s>.mdc`.

The `agents-md` preset SHALL write one bounded section, in `./AGENTS.md` or the file named by `--file`, holding the whole set. `--dir` SHALL write one skill to `<path>/SKILL.md`: `intentions`, or the single skill named by `--skill`.

These SHALL be usage errors:
- `--dir` combined with `--harness` or `--user`;
- `--dir` with more than one `--skill`;
- `--user` with `cursor` or `agents-md`;
- `--skill` with `agents-md`;
- `--file` with any preset other than `agents-md`;
- an unknown `--skill`.

The result SHALL list in `targets`, per target, the absolute `path`, the `harness`, the `skill`, the `version`, and exactly one of `created`, `updated` or `unchanged` set to true. When exactly one target results, those fields SHALL also appear at the top level. It SHALL NOT require a workspace.

#### Scenario: Fresh project install
- **WHEN** `skill install --json` is run in a directory with no `.claude/skills/`
- **THEN** `.claude/skills/intentions/SKILL.md` and `.claude/skills/intentions-calendar/SKILL.md` are created, each equal to `skill show --skill <name>`, and `targets` lists two entries with `created: true`

#### Scenario: User install
- **WHEN** `skill install --user` is run
- **THEN** `$HOME/.claude/skills/intentions/SKILL.md` and `$HOME/.claude/skills/intentions-calendar/SKILL.md` are written

#### Scenario: Copilot preset
- **WHEN** `skill install --harness copilot` is run
- **THEN** `./.github/skills/intentions/SKILL.md` and `./.github/skills/intentions-calendar/SKILL.md` are written with content identical to the `claude` preset's

#### Scenario: Neutral skills location, user scope
- **WHEN** `skill install --harness agents --user` is run
- **THEN** `$HOME/.agents/skills/intentions/SKILL.md` and `$HOME/.agents/skills/intentions-calendar/SKILL.md` are written

#### Scenario: Several presets at once
- **WHEN** `skill install --harness claude --harness cursor --json` is run
- **THEN** four targets are written (two skill files and two `.mdc` rules) and the result lists four entries

#### Scenario: One skill selected
- **WHEN** `skill install --skill intentions-calendar --json` is run
- **THEN** only `.claude/skills/intentions-calendar/SKILL.md` is written and the result carries its `path` at the top level

#### Scenario: Explicit directory
- **WHEN** `skill install --dir ./tmp/skills` is run
- **THEN** `./tmp/skills/SKILL.md` is written with the `intentions` skill

#### Scenario: Conflicting flags
- **WHEN** any of these is run:
  - `skill install --user --dir x`
  - `skill install --harness cursor --user`
  - `skill install --file AGENTS.md` without `--harness agents-md`
  - `skill install --harness agents-md --skill intentions`
  - `skill install --dir x --skill intentions --skill intentions-calendar`
- **THEN** the command exits with code 2 and writes nothing

#### Scenario: Reinstall is idempotent
- **WHEN** `skill install` is run twice with the same binary
- **THEN** the second run reports `unchanged: true` for every target and modifies no file

#### Scenario: Upgrade from a single-skill installation
- **WHEN** `.claude/skills/intentions/SKILL.md` was written by an earlier binary and `skill install` is run
- **THEN** that file is `updated` and `.claude/skills/intentions-calendar/SKILL.md` is `created`

### Requirement: Check mode for CI
With `--check`, `skill install` SHALL NOT write. It SHALL check each selected target: every skill in the set, per preset, unless narrowed by `--skill`. For each one it SHALL compare what it owns with the rendered variant, ignoring the stamped version. It owns the whole file for SKILL.md and `.mdc` targets, and the marker-bounded section for `agents-md`.

It SHALL exit 0 when every target matches. It SHALL exit 4 when any target is missing, differs, or (for file targets) lacks the marker. With `--json` the result SHALL list per target `{"path", "harness", "skill", "status": "ok" | "missing" | "differs" | "foreign"}`. For `agents-md`, a file without the section SHALL report `missing`, not `foreign`.

#### Scenario: Up to date
- **WHEN** every target was written by `skill install` from a binary whose bodies match and `skill install --check` is run
- **THEN** the command exits 0 with `status: ok` for each, even if the stamped versions differ

#### Scenario: Drift
- **WHEN** one target's body differs from its embedded skill and `skill install --check` is run
- **THEN** the command exits with code 4, that target has `status: differs`, and no file is changed

#### Scenario: Missing
- **WHEN** no target exists and `skill install --check` is run
- **THEN** the command exits with code 4 and every target has `status: missing`

#### Scenario: Installed before the split
- **WHEN** only `.claude/skills/intentions/SKILL.md` exists and its body matches the current core skill, and `skill install --check` is run
- **THEN** the command exits with code 4 and `intentions-calendar` has `status: missing`

#### Scenario: AGENTS.md without a section
- **WHEN** `AGENTS.md` exists with user content but no intentions section and `skill install --harness agents-md --check` is run
- **THEN** the result has `status: missing` and the exit code is 4

### Requirement: Cursor rule rendering
For the `cursor` preset the CLI SHALL render each skill as its own Cursor rule: frontmatter containing `description` (that skill's description, verbatim) and `alwaysApply: false`, then the ownership marker line naming the preset, then that skill's body unchanged. The file extension SHALL be `.mdc`.

#### Scenario: Cursor rule shape
- **WHEN** `skill show --harness cursor` is run
- **THEN** the output starts with a frontmatter block whose keys are exactly `description` and `alwaysApply`, followed by a line matching `<!-- installed by intentions …; regenerate with: intentions skill install --harness cursor -->`, followed by the body that begins `You are drafting a person's plans`

#### Scenario: Calendar rule
- **WHEN** `skill show --harness cursor --skill intentions-calendar` is run
- **THEN** the frontmatter `description` equals the calendar skill's description and the body is the calendar body

### Requirement: AGENTS.md section
For the `agents-md` preset the CLI SHALL own only a region bounded by `<!-- intentions:skill:start … -->` and `<!-- intentions:skill:end -->`. The region SHALL contain, in order:
- a `## intentions — planning with intentions` heading;
- the `intentions` body, with every Markdown heading outside fenced code demoted one level;
- a `### intentions-calendar — commitments and the calendar` heading;
- the `intentions-calendar` body, with every heading outside fenced code demoted two levels.

Install SHALL create the file with only the section when absent, append the section when the file exists without markers, and replace exactly the bounded region when markers exist. Content outside the markers SHALL be byte-identical before and after. A start marker without an end marker SHALL be refused with exit code 1.

#### Scenario: Fresh AGENTS.md
- **WHEN** `skill install --harness agents-md` is run with no `AGENTS.md`
- **THEN** `AGENTS.md` is created containing only the bounded section, which holds both skills' bodies, core first

#### Scenario: Existing content preserved
- **WHEN** `AGENTS.md` has user text above and below a previously installed section and `skill install --harness agents-md` is run with a newer binary
- **THEN** only the bounded region changes and the text above and below is byte-identical

#### Scenario: Appended to a file without markers
- **WHEN** `AGENTS.md` exists with user content and no markers
- **THEN** the section is appended after a blank line and the existing content is unchanged

#### Scenario: Broken markers refused
- **WHEN** `AGENTS.md` contains a start marker but no end marker
- **THEN** the command exits with code 1 and the file is unchanged

#### Scenario: Retarget with --file
- **WHEN** `skill install --harness agents-md --file GEMINI.md` is run
- **THEN** the section is written to `GEMINI.md`

### Requirement: Copilot duplicate-location warning
The CLI SHALL emit a warning when it installs a skill to the `copilot`, `agents` or `claude` preset and another Copilot-readable location already holds that skill. The locations are `.claude/skills/<s>/SKILL.md`, `.github/skills/<s>/SKILL.md` and `.agents/skills/<s>/SKILL.md`, because GitHub Copilot loads all three and would load the skill more than once. The CLI SHALL still install, and the warning SHALL name the skill and the other location or locations.

#### Scenario: Second Copilot-readable location
- **WHEN** `.claude/skills/intentions/SKILL.md` and `.claude/skills/intentions-calendar/SKILL.md` exist and `skill install --harness copilot --json` is run
- **THEN** both skills are written under `.github/skills/` and the result's `warnings` names `.claude/skills/intentions/SKILL.md` and `.claude/skills/intentions-calendar/SKILL.md`

### Requirement: Show a harness variant
`intentions skill show --harness <preset> [--skill <name>]` SHALL print exactly what `install` would write for that preset and skill. For `agents-md` that is the section holding the whole set, and `--skill` with `agents-md` is a usage error. With `--json` it SHALL emit `{"version", "harness", "skill", "content"}`, where `skill` is omitted for `agents-md`.

#### Scenario: Show the AGENTS.md section
- **WHEN** `skill show --harness agents-md` is run
- **THEN** stdout begins with the start marker, ends with the end marker, and contains both `## intentions — planning with intentions` and `### intentions-calendar — commitments and the calendar`

### Requirement: The skill gives the calendar hold workflow
The `intentions-calendar` skill SHALL tell the harness:
- a busy hold for a placed intention with no `parties` is recorded with `intention edit --external <system>:<uid>`; for an intention with `parties` the hold belongs on its commitment;
- the hold carries only:
  - the placement's start and duration (in all-day form for an all-day placement);
  - `placement.location` where it is a URI;
  - the title;
  - `TRANSP:OPAQUE` / `freeBusyStatus: busy`;
  - `STATUS:TENTATIVE` or `CONFIRMED` from stability;
- before importing an event, look its UID up with `intention list --external <uid>`, and import nothing that matches;
- after a replacing selection, move the same event;
- after an `abandoned` or `superseded` retirement, release the hold without writing to the workspace; after `fulfilled`, leave it;
- a `hold_imported` warning means a commitment carries the intention's hold link:
  - when the commitment is the hold, imported before it was recognised, cancel the commitment;
  - when the event is someone else's, clear the intention's link;
  - when it is unclear which, ask the person.

#### Scenario: Skill states the hold workflow
- **WHEN** `intentions skill show --skill intentions-calendar` is run
- **THEN** the output names `--external`, the hold's fixed shape, the `list --external` lookup before import, what to do with the hold on each retirement kind, and both fixes for `hold_imported`

### Requirement: The skill gives the import and adopt workflow
The `intentions-calendar` skill SHALL tell the harness to import every calendar occurrence through `commitment import`, and never to write a commitment file itself. It SHALL say how to reduce an iCalendar or JSCalendar event to the event JSON:
- the `sendTo` address, `imip` first;
- `non_participant` for `ROLE=NON-PARTICIPANT` or only-`informational` roles;
- free-text locations dropped;
- one call per occurrence.

It SHALL also tell the harness:
- `recognised` means the event is its own hold, and `retired` means a cancellation stands;
- suggest `calendar.addresses` when `calendar_addresses_missing` appears;
- `commitment adopt` is the person's selection. It is offered when a `directed_at_no_one` commitment is the occasion of one of their intentions, and made only on their word.

#### Scenario: Skill states the import workflow
- **WHEN** `intentions skill show --skill intentions-calendar` is run
- **THEN** the output names `commitment import`, the event JSON's attendee fields, `calendar.addresses`, `commitment adopt`, and that adopting is the person's act

### Requirement: The skill carries zones across the calendar boundary
The `intentions-calendar` skill SHALL tell the harness:
- on import, pass an event's IANA `TZID` or `timeZone` as `time_zone`;
- on export, write a start carrying a zone suffix as a local time in that zone (iCalendar `DTSTART;TZID=<zone>:<local>`, JSCalendar `start` with `timeZone`), an unzoned start as an instant, and an all-day start as a date;
- `zone_offset_mismatch` is fixed by a replacing selection on the person's word.

#### Scenario: Skill states the zone rules
- **WHEN** `intentions skill show --skill intentions-calendar` is run
- **THEN** the output names `time_zone`, `DTSTART;TZID=`, and `zone_offset_mismatch`

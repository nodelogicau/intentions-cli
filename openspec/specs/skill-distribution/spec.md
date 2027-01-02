# Skill Distribution

## Purpose

The agent-facing skill embedded in the binary: `skill show` and `skill install` with per-harness presets (Claude Code, GitHub Copilot, the neutral `.agents/skills` location, Cursor rules, and an `AGENTS.md` section), version stamping and ownership markers, the never-overwrite-a-foreign-file rule, and the `--check` drift mode for CI.
## Requirements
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

### Requirement: Never overwrite a foreign skill file
If the target exists and does not contain the marker line, `skill install` SHALL refuse with exit code 1 and an error naming the path, unless `--force` is given, in which case it SHALL overwrite and report `updated: true`. A target that contains the marker SHALL be overwritten without `--force` when its content differs.

#### Scenario: Hand-written file protected
- **WHEN** `.claude/skills/intentions/SKILL.md` exists with content that lacks the marker and `skill install` is run
- **THEN** the command exits with code 1, the file is unchanged, and the message mentions `--force`

#### Scenario: Force overwrite
- **WHEN** the same situation occurs and `skill install --force` is run
- **THEN** the file is replaced and the result has `updated: true`

#### Scenario: Own file updated
- **WHEN** the target carries the marker from an older version and `skill install` is run with a newer binary
- **THEN** the file is replaced and the result has `updated: true`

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

### Requirement: The skill walks a workspace up to its termini by asking
The embedded skill SHALL state that every intention that is not a terminus reaches a firm terminus of the person's own, that a harness's first question in a workspace with no firm terminus is what the person means to keep doing, for its own sake, and that an `unserved` finding from `validate` or from a write is answered one intention at a time by asking what it is for and linking it, never by inventing a terminus. It SHALL state that a terminus the harness drafts is tentative and grounds nothing, that only the person firms a terminus with an author and no harness, and SHALL give the person that one command rather than run it. It SHALL state that a terminus is titled as a practice the person chooses to keep doing, not as who they are and not as a task, and that it is tested by whether the title could ever be done and by what it is for. The `init` conventions stub's Termini section SHALL say the same. Both SHALL say that an intention reaching no firm terminus is refused; the skill SHALL add that a 0.1 workspace warns instead.

#### Scenario: Skill states the walk-up
- **WHEN** the embedded skill is read
- **THEN** it contains a section on reaching a terminus that names the `unserved` code, says to ask rather than invent, and says a harness does not firm a terminus

#### Scenario: Conventions stub names firming
- **WHEN** `intentions init` writes `intentions.md`
- **THEN** its Termini section says a terminus grounds nothing until the person firms it

#### Scenario: Skill states the titling test
- **WHEN** the embedded skill is read
- **THEN** it says a terminus is titled as a practice, gives *following through* rather than *being someone who follows through*, and says the test is whether the title could ever be done

#### Scenario: Conventions stub states the practice convention
- **WHEN** `intentions init` writes `intentions.md`
- **THEN** its Termini section says a terminus is titled as a practice the person chooses to keep doing, and asks both whether it could ever be done and what it is for

### Requirement: The skill states that a policy authorises nothing until firm
The embedded skill SHALL state, where it describes firming and selecting under a policy, that a policy the harness drafts is tentative and authorises nothing until the person firms it by their own act, that the refusal names the draft and the command the person runs, and that setting a firm policy tentative suspends it while retiring it ends it, either withdrawing what rested on it.

#### Scenario: Skill states the policy rule
- **WHEN** the embedded skill is read
- **THEN** its rules on firming and on selecting under a policy say a drafted policy authorises nothing until the person firms it, and name suspend and end

### Requirement: The skill keeps an inbox of desires
The embedded skill SHALL state that a passing remark is recorded with `desire add`, not `intention add`; that the inbox is read each session; that a desire is adopted when it has a why or a when, with `desire adopt`; that a bare adoption is refused; and that a desire is something the person said they wanted, never something the harness inferred. It SHALL state that when the person says what a want is for the harness links it then, with `desire edit --serves`, to a firm terminus or to a draft, without waiting for the draft to be firm. It SHALL state that what calls for adoption is the person taking the want on, by deciding or promising to do it; that where the want then serves a firm terminus it is adopted at once, without asking for a duration or a window first; and that a reason alone is not a commitment, so the desire is linked and left. The description of `desire_adopt` SHALL say the same, for a client that reads no skill. The verbs table SHALL carry the desire verbs.

#### Scenario: Skill states the inbox
- **WHEN** the embedded skill is read
- **THEN** it names `desire add`, `desire adopt`, and says a desire is the person's word and not an inference

#### Scenario: Skill links a want to a draft
- **WHEN** the embedded skill is read
- **THEN** its rules on desires say to link a desire as soon as the person says what it is for, and that the terminus may be a draft

#### Scenario: Skill adopts on a commitment without a time
- **WHEN** the embedded skill is read
- **THEN** its adoption rule says a want the person has taken on, serving a firm terminus, is adopted without a duration or a window, and that a reason alone does not adopt it

#### Scenario: desire_adopt says so too
- **WHEN** a client lists the tools
- **THEN** the description of `desire_adopt` says that a firm terminus is enough without a time once the person has taken the want on

### Requirement: The skill names the 0.2 format and migration
The embedded skill SHALL use the 0.2 names (`--capacity`, `--activities`), SHALL state that a person's own act is the absence of `firmed_under` on an object and `selector: person` on a record, and SHALL say how a workspace moves to 0.3: run `migrate --check`, walk up any unserved intention, then `migrate` on a clean checkout and review the diff; the harness reports and never runs the migration, or asks for `--prune`, unasked.

#### Scenario: Skill states migration
- **WHEN** the embedded skill is read
- **THEN** it names `migrate --check`, says the person runs the migration, and uses `--capacity` and `--activities`

### Requirement: The skill says how a terminus changes
The embedded skill SHALL state that when a reason has changed the harness prefers superseding the terminus with a new one over rewording it in place, because the change stays visible and its dependents stay grounded; that a reason is withdrawn by setting its terminus tentative; that a terminus admits `abandoned` and `superseded` only; that retiring a terminus anything still rests on is refused; and that a harness retires only a tentative terminus it drafted itself. It SHALL state that a practice found to be several is recorded by superseding the terminus with each of them, `--superseded-by` repeated; that what rested on it stays grounded and `validate` reports each dependent as `split_terminus`; and that the harness asks the person which successor each dependent is for and never re-points one on its own. The verbs table's retire row SHALL note the terminus kinds and that `--superseded-by` repeats on a terminus.

#### Scenario: Skill states how a terminus changes
- **WHEN** the embedded skill is read
- **THEN** it says to supersede a changed reason, to set a terminus tentative to withdraw it, and never to retire one out from under what rests on it

#### Scenario: Skill states the split case
- **WHEN** the embedded skill is read
- **THEN** it says to record a split with a repeated `--superseded-by`, and to ask the person which successor each dependent is for instead of re-pointing

### Requirement: The skill says habit is the person's
The embedded skill SHALL state that a recurring intention the person no longer plans may be held as habit; that the harness may suggest habituation, for example after a run of fulfilled instances, and never sets it; that the harness may clear it when a habit has lapsed and the person wants the plan back; that a habit's unplaced instances are dormant and not to be resolved; and that habit needs a `intentions/0.2` workspace. The verbs table SHALL carry `--habit` and `--clear-habit`.

#### Scenario: Skill states the habit rule
- **WHEN** the embedded skill is read
- **THEN** it says the harness suggests habituation and the person sets it, and that clearing is the harness's to do when asked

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

### Requirement: The skill acts on occurrences by address
The embedded skill SHALL say that a recurring intention's occasions are computed and listed by `occurrences` and `unresolved`; that one is acted on by its address; that the skill never writes instances ahead of an act; that an occasion nobody acted on leaves no record and is never reported as done or missed; and that `generate` is for workspaces older than `intentions/0.3`.

#### Scenario: Skill read
- **WHEN** the embedded skill is read
- **THEN** it gives the address form, `occurrences`, and how to skip, move and mark done one occasion

### Requirement: The skill asks what upkeep is for
The embedded skill SHALL state that something the person wants to keep up, such as keeping a garden alive, is recorded as a desire, and that the harness then asks what it is for unless they have said, and never drafts it as a terminus before they answer. It SHALL state that the person's answer decides, so that upkeep kept up for its own sake is a terminus; that where they cannot say the desire is left as it is; and that other wants need no such question. It SHALL state that once the person has taken the upkeep on and its terminus is firm it is an intention, which what is done for it serves `in-order-to`. It SHALL state that what is done for an intention already held is added as an intention of its own, and that its duration, window and cadence are never written onto the one it serves. The descriptions of `desire_add` and `desire_edit` SHALL say to ask and to link, and those of `intention_add` and `intention_edit` to add what is done for an intention rather than write it over that intention, for a client that reads no skill.

#### Scenario: Skill states the upkeep rule
- **WHEN** the embedded skill is read
- **THEN** it says upkeep is recorded as a desire, to ask what it is for, and that the person's answer decides whether it is a terminus

#### Scenario: Tool descriptions carry it
- **WHEN** a client lists the tools
- **THEN** `desire_add` says to ask what upkeep is for, and `desire_edit` says the terminus may be a draft

#### Scenario: What is done for upkeep is its own intention
- **WHEN** the embedded skill or the descriptions of `intention_add` and `intention_edit` are read
- **THEN** each says that what is done for an intention already held is added serving it, and not written over it


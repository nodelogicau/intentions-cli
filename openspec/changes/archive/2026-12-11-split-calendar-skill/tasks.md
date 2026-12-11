## 1. Split the skill text

- [x] 1.1 Create `skills/intentions-calendar/SKILL.md`:
  - frontmatter: `name: intentions-calendar`, plus a trigger `description` covering calendar events (iCalendar or JSCalendar), invitations and attendee replies, calendar holds, and answering, cancelling or listing commitments;
  - `license`, `compatibility` and `metadata` (`author`, `version: "dev"`, `format`) matching core;
  - an opening paragraph saying it extends the `intentions` skill, assumes its loop and setup, and is to be read after `intentions` when that is not already loaded (design D6);
  - text moved from core without rewording:
    - the seven verb rows (design Context table), under a short verbs table that refers to core for exit codes;
    - the calendar-hold bullet from Rules for resolution, under its own heading;
    - Rules for commitments in full.
- [x] 1.2 In `skills/intentions/SKILL.md`:
  - remove the moved text;
  - add the `## Commitments and the calendar` section where Rules for commitments stood (design D6): the `select`-with-parties fact, the party-status safety rule, and the pointer;
  - check that every phrase existing tests assert on is still in core, for example "List before you add".
- [x] 1.3 Diff the union of the two bodies against the old body. Every removed line must reappear in the calendar skill, apart from the new core section and the calendar skill's opening.
- [x] 1.4 Grep core for `commitment import`, `--external <`, `hold_imported`, `zone_offset_mismatch`, `calendar_addresses_missing` and `directed_at_no_one`, and expect no matches. Check that anything still referring to them points to `intentions-calendar`.

## 2. Embed the set

- [x] 2.1 Add a `skills` package at `skills/` that embeds `intentions/SKILL.md` and `intentions-calendar/SKILL.md` and exposes the ordered set (`Set()`, `Names()`, `ByName(name)`, `Core()`). Each skill has `Name`, `Raw`, `Body`, `Description`, `Render` and `RenderCursorRule`. Move the shared helpers there: marker, mask, splice, `NormaliseVersion`, `BodyEqual`, `HasMarker`, and section find and splice.
- [x] 2.2 `RenderAgentsSection` for the whole set (design D4): the core body demoted one level, then the `### intentions-calendar — commitments and the calendar` heading and the calendar body demoted two levels.
- [x] 2.3 Remove `skills/intentions/skill.go` and move its tests. Update the imports in `internal/cli` and `internal/mcp`.
- [x] 2.4 Unit tests:
  - each skill's frontmatter `name` equals its directory;
  - version stamping and the marker on both skills;
  - `BodyEqual` across versions;
  - the AGENTS.md section holds both bodies in order, with the expected heading levels;
  - the calendar-only phrases appear only in the calendar body (spec scenario "Calendar rules live in the calendar skill").

## 3. CLI: show and install

- [x] 3.1 `skill show`:
  - add `--skill <name>` (default `intentions`) and the `skill` field in JSON;
  - make an unknown skill, or `--skill` with `--harness agents-md`, a usage error.
- [x] 3.2 `skill install`: resolve (preset, skill) targets per design D2, with repeatable `--skill`.
  - `--dir` writes one skill; reject `--dir` with more than one `--skill`.
  - Reject `--skill` with `agents-md`.
  - Give `cursor` one `.mdc` per skill.
- [x] 3.3 Results: add `skill` to every target, and flatten to the top level only when there is exactly one target (design D3). Name the skill in the plain-text lines.
- [x] 3.4 `--check` across the set, with `skill` in each JSON entry. A missing calendar file reports `missing` and exits 4.
- [x] 3.5 Copilot duplicate warning per skill (design D8).
- [x] 3.6 Update the `skill --help` and `install --help` text to describe the set and `--skill`.
- [x] 3.7 CLI tests for each scenario in the `skill-distribution` delta:
  - install: fresh install of both skills, user scope, copilot, agents, several presets (four targets), one skill selected, `--dir`, conflicting flags, idempotent reinstall, and upgrade from a single-skill installation;
  - check: ok, drift, missing and pre-split;
  - rendering: the Cursor shape with the corrected body opening, the Cursor calendar rule, the AGENTS.md section with both bodies, and the per-skill warning.

## 4. MCP instructions

- [x] 4.1 `instructions()` writes every body in set order after the tool-set line and before the conventions (design D7).
- [x] 4.2 Extend the MCP tests:
  - the instructions contain the core body followed by the calendar body, both before the conventions heading;
  - the prompt still equals the instructions;
  - the existing phrase tests still pass.

  Check `http_test.go` for byte-equality assumptions about the instructions.

## 5. CI and build

- [x] 5.1 `.github/workflows/ci.yml`: confirm the `skill install --check` step now covers both skills. No new step is needed.
- [x] 5.2 `Makefile`: confirm `make skill` (`skill install --force`) regenerates both installed copies.
- [x] 5.3 Regenerate `.claude/skills/intentions/SKILL.md`, and create `.claude/skills/intentions-calendar/SKILL.md`, from a binary built from HEAD (`make skill`; never `cp`, never the release binary). Then run `skill install --check`.
- [x] 5.4 `scripts/build-bundle.sh`: confirm it doesn't read the skill file, since the bundle gets the set through the instructions.

## 6. Docs

- [x] 6.1 README "Agent skill" section: the set, the install paths per preset, `--skill`, and a note that upgrading means re-running `skill install`.
- [x] 6.2 `docs/mcp.md`:
  - re-measure the token-cost table: idle (two descriptions), triggered (core alone, and core plus calendar), and the MCP instructions;
  - note that the instructions carry both bodies.
- [x] 6.3 CHANGELOG `[Unreleased]`:
  - the split;
  - `--skill`;
  - the **BREAKING** JSON shape of a default `skill install --json`;
  - the upgrade step for `--check` users.

## 7. Verify

- [x] 7.1 In a scratch directory, run install for each preset and check the paths. Then re-run for idempotence.
- [x] 7.2 In Claude Code, on a scratch intentions workspace with both skills installed, run three tasks:
  - a capture-only task ("I want ninety minutes on the budget this week"): only `intentions` loads;
  - a calendar task (hand it an iCalendar `VEVENT` with attendees and ask to bring it in): `intentions-calendar` loads, the event is imported through `commitment import`, and nothing is accepted for the person;
  - a hold task on a placed intention: `intentions` is read first, and the hold is linked with `--external`.

  Record which skills loaded in each.

  Results, 2026-12-11 (headless `claude -p`, Claude Code 2.1.341, MCP disabled, project skills only):
  - capture: Skill `intentions` only. It ran the loop's reads, added a tentative intention serving the firm terminus, resolved it and put the candidates to the person. Pass.
  - calendar: Skill `intentions-calendar`, then the core read by `cat .claude/skills/intentions/SKILL.md`, all of it. It looked up the UID with `list --external`, imported with `commitment import --event -` passing `time_zone` and dropping the free-text location, accepted nothing and asked about `calendar.addresses`. Pass. It skipped the loop's plain `intention list` and `availability list`, so its summary wrongly said the person had no intentions or availability.
  - hold: Skill `intentions-calendar` only; **core not read**. It still ran `intention list`, then `list --external <uid>` (no match), then `intention edit <id> --external icalendar:<uid>`, with no warnings. The outcome is correct, but "`intentions` is read first" failed.

  The calendar skill's opening was made firmer: before the first `intentions` command, load `intentions` unless it is already in context, then run its loop's reads, even for a small task. Re-run the same day on fresh copies:
  - calendar: Skill `intentions-calendar` then Skill `intentions`, then the full loop reads plus `commitment list` and `list --external <uid> --retired`, then `commitment import`. It accepted nothing, asked about `calendar.addresses`, and described the person's real availability and placed review correctly. Pass.
  - hold: Skill `intentions-calendar` then Skill `intentions`, then the loop reads and `list --external <uid>`, then `intention edit <id> --external icalendar:<uid>`; `validate` clean. Pass.
- [x] 7.3 Run `go test ./...`, `golangci-lint run ./...`, `gofmt -l .` and `openspec validate split-calendar-skill`.
- [x] 7.4 After release, re-run `intentions skill install` wherever the skill is installed (this repo is covered by 5.3).

  Done 2026-12-11 after v0.21.0: Homebrew cask upgraded to 0.21.0, and `skill install --user` updated `~/.claude/skills/intentions` and created `~/.claude/skills/intentions-calendar`. `--check` is ok there and in this repo.

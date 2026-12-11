## Context

`skills/intentions/SKILL.md` is the only agent skill, 527 lines and about 35,600 characters. The package `skills/intentions` (Go package `intentionsskill`) embeds it and renders four shapes:
- SKILL.md with a version stamp and a marker;
- a Cursor `.mdc` rule;
- an `AGENTS.md` section headed `## intentions — planning with intentions`;
- the raw body for MCP instructions.

`skill install` maps each harness preset to exactly one path. `--check` compares one file per preset, and CI runs `skill install --check` against the installed copy at `.claude/skills/intentions/SKILL.md`. There is no plugin package. The `.mcpb` bundle carries the binary, so it receives whatever the instructions carry.

particulars-cli made the same change in `split-reconcile-skill` (archived 2026-12-10): a `skills` package embedding an ordered set, per-skill preset targets, `--skill`, the multi-target JSON shape, per-skill Copilot warnings, an AGENTS.md section holding the whole set, and MCP instructions that concatenate the bodies. The `cmd_skill.go` files are close to twins, so this change ports that design rather than inventing a new one. Headless verification of that change produced one lesson: a session loaded only the secondary skill and broke a core rule. The fix was a "read core first" line in the secondary skill.

The calendar material sits in three places:

| Text (current lines) | Goes to |
|---|---|
| Intro, The loop (22–63), Setup (65–99) | core, unchanged |
| Verbs (101–141): every row except the seven below | core |
| Verb rows `Record a calendar hold`, `Is this event my hold?` (127–128) | calendar |
| Verb rows `Answer a commitment`, `Cancel a commitment`, `What is outstanding`, `Import a calendar event`, `An event is an intention's occasion` (131–135) | calendar |
| Exit codes and error shape (137–139) | core. The calendar skill refers to them instead of repeating them |
| Rules for intentions, The inbox, Every intention reaches a terminus (143–281) | core |
| Rules for resolution (283–370), except the hold bullet | core |
| The "A calendar hold is a mirror of a placement" bullet (323–347), including the zone export rules | calendar |
| Rules for availability (372–389) | core |
| Rules for commitments (391–460) | calendar. Two rules are also kept in core (see D6) |
| Retirement, Working with git, Formats and migration, Example session (462–527) | core |

About 7,400 characters move, leaving a core of about 28,000.

## Goals / Non-Goals

**Goals:**
- Two embedded skills, `intentions` and `intentions-calendar`, rendered and installed as a set for every preset.
- Every channel still receives the full discipline:
  - harnesses that disclose progressively load the calendar skill on demand;
  - AGENTS.md and the MCP instructions carry both bodies.
- A session that loads only core can't do calendar harm: it won't answer for the person or write a commitment by hand.
- The same layout and CLI surface as particulars-cli, so the two tools behave alike for someone who runs both.

**Non-Goals:**
- The MCP Skills extension (`skills/list`, `skills/get`, `skill://`). Serving the set that way is a separate port of particulars-cli's `serve-skills-over-mcp`.
- An `intentions-schedule` skill, or any third skill.
- A shared Go module across particulars-cli, intentions-cli and episodes-cli.
- Changing the substance of any rule. Text moves without rewording, except for core's pointer section and the calendar skill's opening paragraph. No calendar example session is added.

## Decisions

### D1. One embedding package for the set

Replace `skills/intentions/skill.go` with a package at `skills/` that holds `//go:embed intentions/SKILL.md intentions-calendar/SKILL.md` and an ordered set (`intentions` first). The render, marker, mask and splice helpers become methods of a skill (`Render(version)`, `Body()`, `Description()`, `RenderCursorRule(version)`), and the package keeps functions for the whole set (`RenderAgentsSection`, `NormaliseVersion`, the marker helpers). Callers in `internal/cli` and `internal/mcp` move to the set.

*Alternative:* embed the calendar file from the existing package. Rejected: `go:embed` cannot reach a sibling directory. *Alternative:* one package per skill directory. Rejected: it would duplicate the helpers, and a hyphenated directory needs a package name different from it.

### D2. Install the set by default; `--skill` narrows

Each preset target becomes a (preset, skill) pair:

| Preset | Path for skill `<s>` |
|---|---|
| `claude` | `.claude/skills/<s>/SKILL.md` (`--user`: `~/.claude/skills/<s>/SKILL.md`) |
| `copilot` | `.github/skills/<s>/SKILL.md` (`--user`: `~/.copilot/skills/<s>/SKILL.md`) |
| `agents` | `.agents/skills/<s>/SKILL.md` (`--user`: the same under `~`) |
| `cursor` | `.cursor/rules/<s>.mdc` |
| `agents-md` | one section for the whole set (see D4) |

`--skill <name>` is repeatable and restricts install, check and show to the named skills. These are usage errors (exit 2): an unknown name, `--skill` with `agents-md`, and `--dir` with more than one `--skill`. `skill show` without `--skill` shows `intentions`. `--dir <path>` writes one skill to `<path>/SKILL.md`: core, unless `--skill` names exactly one other.

*Why the whole set by default:* re-running the documented command must give the full discipline. A core that points to a skill that was never installed is worse than one extra directory.

### D3. Result shape

Every target result gains `"skill"`. A single target's fields are flattened to the top level only when exactly one target results. This is the one breaking JSON change, and the CHANGELOG calls it out.

### D4. AGENTS.md carries both bodies in one section

The section keeps its single start and end markers and its `## intentions — planning with intentions` heading, followed by the core body demoted one level. Then comes `### intentions-calendar — commitments and the calendar` and the calendar body, with its headings demoted two levels so they nest under that sub-heading. The restated requirement uses the heading the code already writes. The current spec's `## intentions — capturing knowledge` was copied from particulars and never matched the code.

### D5. Cursor gets one rule per skill

`alwaysApply: false` rules are chosen by description, which is the same progressive disclosure, so each skill is its own `.mdc` with its own description. The restated scenario names the real opening of the intentions body ("You are drafting a person's plans") in place of the particulars text it copied.

### D6. What stays in core, and the pointer

Core keeps a short `## Commitments and the calendar` section where `## Rules for commitments` stood. It holds:
- the opening fact that `select` on an intention with parties writes a commitment with everyone at `tentative`, and that commitments also come from the person's calendar;
- the rule that a party's status is theirs: accept, decline and cancel only on the person's word, and no policy authorises them;
- the pointer:

> Importing calendar events, writing calendar holds, adopting an event as an intention's occasion, and answering, cancelling or listing commitments are taught by the `intentions-calendar` skill. Read it before you do any of these. Where this text reaches you as one document (AGENTS.md, MCP instructions), it follows below.

The calendar skill keeps its full rule on a party's status, so the safety rule appears in both. That duplication is deliberate: it is the one rule whose breach acts for the person.

The calendar body opens by saying it extends `intentions` and assumes its loop and setup. It tells its reader to read `intentions` first when it is not already loaded, because a hold mirrors a placement only `resolve` and `select` produce, and an adopted event must be the occasion of an intention that reaches a terminus.

*Name:* `intentions-calendar` rather than `intentions-commitments`. The trigger the skill serves is "an event is in hand, or the calendar is being written". Answering and cancelling commitments made by `select` with parties sit with it because the same commitment objects and party rules apply, and the description names them.

### D7. MCP instructions concatenate the set

`instructions()` writes the header and the tool-set line, then each body in set order, then the conventions as now. The `intentions-discipline` prompt keeps returning the same text. The existing scenario phrase "List before you add" stays in core.

### D8. Copilot warning per skill

The Copilot locations are derived per skill from the three skill-file presets. A warning is emitted for each skill whose directory already exists in another Copilot-readable location, and each message names the skill.

### D9. Check covers the set

`--check` evaluates every (preset, skill) target. An installation from before the split reports `missing` for `intentions-calendar` and exits 4. That is intended: it is how CI and users learn they need to reinstall.

## Risks / Trade-offs

- [A core-only session imports an event by writing a file, or answers an invitation] → Core keeps the safety rule and the pointer. The calendar description names events, invitations and holds, and the core verbs table no longer offers the calendar rows, so there is nothing to misuse without loading the skill.
- [A calendar-only session writes a hold for an unplaced intention, or adopts for an unserved one] → The "read `intentions` first" line, as particulars learned in 7.2. The verification task checks it headlessly.
- [Copilot loads each skill from more than one location] → The warning is per skill, and the docs already say to install to exactly one location.
- [Downstream CI breaks on upgrade with `--check` exit 4] → The CHANGELOG and release notes say to re-run `intentions skill install`.
- [JSON consumers read the top-level `path` of a default install] → The breaking-change note. The repo's own CI uses `--check` without `--json`.
- [Token figures in `docs/mcp.md` are already stale] → Re-measure all of them: idle (two descriptions), triggered core, triggered core plus calendar, and the MCP instructions.

## Migration Plan

1. Release with both skills. A user re-runs `intentions skill install` with the same flags as before: the core file updates in place because it carries the marker, and the calendar file is created alongside it.
2. In this repo, regenerate both installed copies from a binary built from HEAD (`make skill`, or `go build` then `skill install --force`). Never copy them, and never use the release binary.
3. Rollback: an older binary's `skill install` rewrites core with the full text. The leftover `intentions-calendar` directory then duplicates rules but does no harm, and deleting it is enough.

## Open Questions

- Should the calendar skill carry a short worked example (one import and one hold)? It would be new text rather than moved text. The leaning is to leave it for a follow-up, once real calendar sessions show what goes wrong.
- Should the calendar description mention ical4j or a calendar MCP by name? The leaning is no: the skill is about events, whatever tool fetched them.

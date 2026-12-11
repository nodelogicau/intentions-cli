## Why

The agent skill is one 527-line body (about 35,600 characters). A harness that loads it to record a desire, an intention or a terminus also loads everything about the person's calendar: reducing iCalendar and JSCalendar events to import JSON, attendee roles and statuses, import outcomes, calendar holds, zones across the calendar boundary, and the rules for answering, cancelling and adopting commitments. That material is needed only when the agent has an event in hand or is writing to the calendar, and it is the most specialised text in the skill. Agent Skills harnesses load a body only when its description matches the task, and a single skill can't benefit from that. particulars-cli has just split `particulars-reconcile` out of `particulars` the same way, so the mechanics are proven and can be ported.

## What Changes

- The skill becomes a **set** of two skills, both embedded in the binary:
  - `intentions` (core): the loop, setup, the verbs for desires, intentions, availability, resolution and selection, the rules for intentions, the inbox, termini, resolution and availability, retirement, git, formats and migration, and the example session.
  - `intentions-calendar` (new): the rules for commitments (import, reading outcomes, calendar addresses, adopting an event as an intention's occasion, zone warnings, answering, cancelling and declining), the calendar-hold workflow, and the matching verb rows (`Record a calendar hold`, `Is this event my hold?`, `Answer a commitment`, `Cancel a commitment`, `What is outstanding`, `Import a calendar event`, `An event is an intention's occasion`).
- **Two rules stay in core** because breaking them does harm even in a session that never loads the calendar skill:
  - `select` on an intention with parties writes a commitment with everyone at `tentative`.
  - A party's status is theirs: never accept, decline or cancel a commitment unless the person said so.

  Core also gains a short, harness-neutral pointer to `intentions-calendar`, to read before importing an event, writing a hold, or answering or cancelling a commitment.
- The `intentions-calendar` body opens by saying it extends `intentions`, assumes its loop and setup, and that its reader should read `intentions` first when it is not already loaded. (particulars learned this: a session that loaded only `particulars-reconcile` broke a core rule.) Its description triggers on calendar events (iCalendar or JSCalendar), invitations and attendee replies, calendar holds, and answering, cancelling or listing commitments.
- Both skills share the binary's version stamp and ownership marker.
- `skill install` installs **the whole set** for every preset by default:
  - the SKILL.md presets (`claude`, `copilot`, `agents`) write one directory per skill;
  - `cursor` writes one `.mdc` per skill;
  - `agents-md` writes both bodies inside the one marker-bounded section.
- `skill show` and `skill install` gain `--skill <name>`. `skill show` still prints the core skill by default. `--dir` installs a single skill: core, unless `--skill` names another.
- `--check` covers every skill in the set. An installation made before this change reports `intentions-calendar` as `missing` (exit 4) until `skill install` is run again.
- **BREAKING** (JSON shape): a default `skill install --json` now produces two targets, so the result no longer flattens a single target's `path`, `created` and so on to the top level. Each entry in `targets` gains a `skill` field. The flattened shape remains whenever exactly one target results.
- The Copilot duplicate-location warning covers every skill in the set.
- MCP `instructions` and the `intentions-discipline` prompt carry the core body followed by the calendar body. MCP clients receive the same discipline as before; only the order and the pointer differ.
- The repository's installed copies, `.claude/skills/intentions/SKILL.md` and the new `.claude/skills/intentions-calendar/SKILL.md`, are regenerated from a binary built from HEAD, and the CI check covers both.
- Two spec defects are corrected while these requirements are restated:
  - the Cursor scenario's body opening was copied from particulars;
  - the AGENTS.md heading differs from what the code writes.

Out of scope, recorded as future work:
- Serving the set over the MCP Skills extension (`io.modelcontextprotocol/skills`), as particulars-cli now does. No host is known to load skills through it yet.
- An `intentions-schedule` skill for resolution, selection and availability. Capture and placement often happen in the same breath ("ninety minutes this week, when?"), and "place early, firm late" is core discipline, so that split waits for evidence from real sessions.
- A shared Go module for the skill-set machinery that particulars-cli, intentions-cli and episodes-cli all carry.

## Capabilities

### New Capabilities
None. The new skill is distributed by the existing `skill-distribution` capability.

### Modified Capabilities
- `skill-distribution`:
  - the embedded skill becomes a set of two skills, and show, install, check, Cursor and AGENTS.md rendering and the Copilot warning all operate on the set, with `--skill` selecting one;
  - the hold, import-and-adopt and zone content requirements move to `intentions-calendar`;
  - the other content requirements continue to describe the core skill, which must point to the calendar skill and keep the two safety rules.
- `mcp-server`: instructions and the prompt carry every skill body in the set, core first, instead of the single skill body.

## Impact

- `skills/`:
  - a new `skills/intentions-calendar/SKILL.md`;
  - the core SKILL.md loses the moved text, about 7,400 characters;
  - the embedding package changes from one file (`skills/intentions/skill.go`, package `intentionsskill`) to a set at `skills/`.
- `internal/cli/cmd_skill.go`: presets resolve per skill; adds `--skill`, multi-target results, check and per-skill warnings.
- `internal/mcp/server.go`: `instructions()` concatenates the set.
- `.github/workflows/ci.yml`: the installed-copy check covers both skills. `Makefile` (`skill install --force`) regenerates both.
- `.claude/skills/intentions-calendar/SKILL.md`: a new installed copy.
- Docs:
  - the README "Agent skill" section;
  - the `docs/mcp.md` token-cost table, whose "~3,500 tokens" triggered figure is already stale for a 35,600-character body;
  - the CHANGELOG.
- Users who installed the skill must re-run `intentions skill install` after upgrading, and their CI `--check` fails until they do.
- The Claude Desktop `.mcpb` bundle is unaffected: it carries the binary and receives the set through the MCP instructions.

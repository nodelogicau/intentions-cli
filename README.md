# intentions

A command-line tool for the [Intentions Format](https://github.com/nodelogicau/intentions):
an open format for what a person means to do with their time. Intentions carry
a **duration** and a **window** rather than a slot; **availability** is the
supply those intentions draw on; **commitments** appear only where another
party is involved. Everything is a YAML file in a git repository.

`intentions` is the reference implementation, and a sibling of
[`particulars`](https://github.com/nodelogicau/particulars-cli), the reference
implementation of the Dialectical Knowledge Format that this format borrows its
conventions from. It is built to be driven by an LLM harness and reviewed by
people through git:

- every verb is non-interactive and supports `--json`
- exit codes are documented and stable
- files are written in canonical field order so two implementations produce
  byte-identical output for identical state, and a pull-request diff shows
  exactly what changed
- every object says who wrote it, and a harness may draft but may not make an
  intention firm without a policy the person holds
- the binary ranks and flags but never chooses: resolution produces candidates,
  selection is the person's act or a policy they hold, and a clash is a flag
  the person acknowledges or does not

The specification is an early draft and this is its first reader.
[SPEC-FEEDBACK.md](SPEC-FEEDBACK.md) records what implementing it forced this
tool to decide, for raising upstream.

## Status

| Implemented | Deferred to follow-on changes |
|---|---|
| Workspace: `init`, discovery, `intentions.yaml`, `workspace pointer` | Parsing iCalendar and JSCalendar, and export (the harness's: `commitment import` takes the parsed occurrence, and holds use the link and lookup below); iTIP |
| Intentions: add, edit, firm, retire, show, list | Presence, federation |
| Availability: add, edit, renew, supersede, retire, show, list | |
| Commitments: import, adopt, accept, decline, cancel, show, list | |
| The temporal engine: durations, EDTF, clock anchors, cadence, bounds | |
| Projection versioning (`sha256:` of RFC 8785 canonical JSON) | |
| `occurrences`, `resolve`, `select`: what recurring intentions yield, ranked candidates, the recorded act, commitments for parties | |
| `check` and `acknowledge`: the seven flag kinds, suppression, lapse | |
| `validate` over every object type, `index`, `show`, `bounds` | |
| `unresolved`: what still awaits a placement, and why | |
| MCP server (`serve --mcp`, over stdio or Streamable HTTP) and Claude Desktop bundle | OAuth or scoped tokens over HTTP |
| Agent skill, installer, Homebrew cask | |

## Install

```sh
# macOS — Homebrew cask, from the same tap as particulars
brew install nodelogicau/tap/intentions

# Linux or macOS, including CI and agent sandboxes — verifies the release checksum
curl -sSL https://raw.githubusercontent.com/nodelogicau/intentions-cli/main/install.sh | sh
```

The script never prompts. It installs to `/usr/local/bin` when it can (directly,
or via passwordless `sudo`), otherwise to `~/.local/bin`, and says where. Knobs:
`INTENTIONS_VERSION=v0.2.1` pins a release, `INTENTIONS_INSTALL_DIR=…` picks the
directory. Windows: download the `.zip` from the
[releases page](https://github.com/nodelogicau/intentions-cli/releases).

From source (Go 1.26+):

```sh
git clone https://github.com/nodelogicau/intentions-cli && cd intentions-cli
make build    # → dist/intentions
```

## Quick start

```sh
# 1. Create a workspace (anywhere; commit it to git)
intentions init ./planning \
    --author https://example.com/people/ada \
    --subject https://example.com/people/ada \
    --timezone Australia/Melbourne
cd planning

# 2. Say what you mean to do: a duration and a window, not a slot
intentions intention add --title "Draft the Q4 budget narrative" \
    --duration PT90M --calendar this-week --clock 09:00/12:00 \
    --activity deep-work --location https://example.com/places/home
#   → int_01a0…  intentions/2026-09/int_01a0….yaml

# 3. Say what capacity you have
intentions availability add --subject https://example.com/people/ada \
    --title "Tuesday mornings for deep work" --capacity PT3H \
    --calendar 2026-09/2026-12 --clock 09:00/12:00 \
    --activities deep-work --cadence "FREQ=WEEKLY;BYDAY=TU"

# 4. Rank candidate placements; nothing is chosen
intentions resolve int_01a0…
#     1  rank 1  2026-09-15T09:00:00+10:00 / 2026-09-15T10:30:00+10:00
#     2  rank 1  2026-09-15T09:15:00+10:00 / 2026-09-15T10:45:00+10:00

# 5. Select one, on the person's word: the RESOLUTION record and the placement are written
intentions select int_01a0… --candidate 1

# 6. See what fails to hang together, and keep the index honest
intentions check
intentions validate
intentions index --check
```

Every verb takes `--json` and emits one JSON object:

```sh
intentions intention add --title "Read the board pack" --json
```

## Verbs

| Verb | What it does |
|---|---|
| `init [dir] [--pointer]` | Create `intentions.yaml`, the five type directories, `index.yaml`, `intentions.md`; `--pointer` also writes `./.intentions` naming it |
| `workspace` | Print the resolved workspace root, how it was found, and its configuration |
| `workspace pointer [dir] [--at D] [--force]` | Write a `.intentions` pointer so a directory and everything below it resolves to the workspace |
| `desire add` | Record a want the person expressed: the inbox, the rung below intention. `--title` is required; no why or when |
| `desire edit <id>` | Edit a desire in place; only a change of terminus (`--serves <id>:for-the-sake-of`) moves the version |
| `desire adopt <id> [--duration] [window flags]` | Write a tentative intention from the desire, then retire it as `adopted` naming the intention. Refused when the desire is retired, and when the result would be a terminus (no terminus served and no duration or window) |
| `desire retire <id>` | Append a retirement record: `--kind abandoned\|superseded [--superseded-by <des id>]`; `adopted` is written only by `adopt` |
| `desire show <id>`, `desire list` | Show one with the terminus it serves; list active (or `--retired`) with filters |
| `intention add` | Create an intention. `--title` is required; `subject` defaults from `intentions.yaml`. An intention that is not a terminus should reach one through `--serves`; an unserved write is refused, except in a 0.1 workspace, where it is accepted with a warning under `findings` |
| `intention edit <id>` | Edit fields in place. Prose edits leave the version unchanged; `--clear-<field>` removes one; `--external <system>:<uid>` records a calendar hold |
| `intention firm <id>` | Set stability to firm. A harness must pass `--policy <int_id>` naming a firm terminus of the subject carrying `auto_firm`; the id is written to `firmed_under`, and a tentative policy is refused by name. On a terminus, refuses any policy and any harness: only the person firms one |
| `intention retire <id>` | Append a retirement record: `--kind fulfilled\|abandoned\|superseded [--superseded-by id]...`. A terminus admits `abandoned` and `superseded` (by a terminus of its subject, or by several: repeat `--superseded-by`, and the result names each dependent left resting on the split) only; retiring one is refused when it would leave a served intention with no firm terminus, and refused for a harness unless the terminus is a tentative draft the harness wrote |
| `intention show <id>`, `intention list` | Show one with its version and resolved serves targets; list active (or `--retired`, `--recurring`) with filters; `--external <uid>` finds a calendar hold's intention, retired or not |
| `availability add` | Create an availability. `--subject`, `--capacity` and a window are required; `--activities` names the terms it is good for (`--duration` and `--conditional` still work as aliases) |
| `availability edit <id>` | Edit prose or widen `--scope`. A change of terms is refused: use `supersede` |
| `availability renew <id>` | Advance `--valid-until` on the same object |
| `availability supersede <id>` | Create a new availability with changed terms and retire this one as superseded |
| `availability retire <id>` | `--kind retracted\|superseded [--superseded-by id]` |
| `availability show <id>`, `availability list` | Show with `effective_valid_until`; list with filters |
| `occurrences [--from] [--to] [--recurring <id>]` | What recurring intentions yield over a range, with the instance's id where there is one; writes nothing |
| `generate [--horizon] [--recurring <id>]` | Before `intentions/0.3` only: materialise instances of recurring intentions; idempotent on `(recurring, occurrence)` |
| `resolve <id> [--limit] [--step] [--scope]` | Ranked candidate placements for an intention; takes an id or an occurrence address; writes nothing |
| `select <id> (--candidate N \| --policy <id>) [--replace]` | The recorded act: RESOLUTION record, placement, and a commitment when there are parties |
| `unresolved [--subject <uri>]` | Every active intention without a placement and what stands in its way: `ready`, `blocked`, `no_candidates`, `incomplete`, `unresolvable`; soonest deadline first. Leaves out one that only holds others together: neither duration nor window, while an unretired intention serves it `in-order-to` |
| `commitment import --event <file\|-> [--subject] [--commitment]` | Import one calendar occurrence the harness parsed: parties mapped by rule, own holds recognised, re-imports updating in place |
| `commitment adopt <cmt> <int> [--replace]` | The person's selection that an imported event is their intention's occasion: a RESOLUTION record, the intention placed at the event |
| `commitment accept\|decline <id> [--party <uri>]` | Record that a party has accepted or declined; only ever on the person's word |
| `commitment cancel <id> [--reason]` | Cancel it and clear the placement of the intention it was for, so that intention may be resolved again |
| `commitment show <id>`, `commitment list` | Show one with its intention and flags; list active (or `--cancelled`) by party, status or intention |
| `check [<id>]... [--fail-on-flags]` | The consistency check: seven flag kinds, suppressed by acknowledgement; writes nothing |
| `acknowledge <id> --kind <k> [--counterpart <id>] [--reason]` | Record that the person has seen a flag against the counterpart's current version |
| `show <id>` | Show any object, including commitments and resolutions written by other tools |
| `version-of <id> [--projection]` | The computed version, and the canonical JSON it hashes |
| `bounds [<id>] [--calendar] [--clock]` | Clock-time bounds of a window in the resolver context, with overrides |
| `validate` | Check the whole workspace; exits 4 on any error. An intention reaching no firm terminus of its subject is an error (`unserved`) naming the fix, or a warning in a 0.1 workspace; a record selected under a policy since withdrawn is a warning (`selector_withdrawn`); a means whose end was abandoned is a warning (`abandoned_end`); an intention whose hold link an unretired commitment also carries is a warning (`hold_imported`) naming both fixes; an adopted import whose event moved is a warning (`adopted_moved`); an import adopted for an intention whose subject isn't a party, that has parties or a hold link (`adopted_subject_not_party`, `adopted_with_parties`, `adopted_with_hold`), and an intention two commitments name (`intention_two_commitments`), are errors; a placement start whose zone this binary doesn't know (`zone_unknown`), or whose offset isn't that zone's at that instant (`zone_offset_mismatch`, fixed by `select <int> --replace`), is a warning; an import directed at no one (`directed_at_no_one`) and imports without `calendar.addresses` (`calendar_addresses_missing`) are info; a terminus retired as `fulfilled` (`terminus_fulfilled`) or superseded by anything but a terminus of its subject (`terminus_successor`) is an error; a `superseded_by` list on anything but a terminus, of fewer than two, or with a repeated entry is an error (`superseded_by`); a tentative terminus is info (`draft_terminus`); an intention whose `serves` reaches a split terminus is info (`split_terminus`), naming the successors to re-point to |
| `index [--check]` | Rebuild `index.yaml`, or verify it and exit 4 on drift |
| `migrate [--check] [--prune]` | Move a workspace to `intentions/0.3`, or move misplaced files on one that is there: the person's act; `--prune` also deletes instances that say nothing beyond their rule; `--check` reports and writes nothing |
| `skill show\|install` | Print or install the embedded agent skills for a harness (`--skill` to pick one); `install --check` for CI |
| `serve [--mcp] [--api] [--workspace D] [--http ADDR [--http-token-file F]] [--no-ask]` | Serve the workspace to an MCP client over stdio, or over Streamable HTTP with a bearer token (see [docs/mcp.md](docs/mcp.md#over-http)); with `--api`, also read-only REST views under `/api/v1/` for clients that need no model (see [docs/rest.md](docs/rest.md)). A client that can ask the person lets them firm a terminus in its own form; `--no-ask` turns that off (see [Firming a terminus from a client](#firming-a-terminus-from-a-client)) |
| `version` | Binary version, the format version it writes (`intentions/0.3`) and the ones it reads |

### Windows

A window is stored as the person expressed it and never as computed bounds:

- `--calendar` takes an EDTF expression from the admitted subset (`2026`,
  `2026-09`, `2026-W36`, `2026-09-04`, a neutral season `2026-21..24` resolved
  by `resolver.hemisphere`, an explicit Northern `2026-25..28` or Southern
  `2026-29..32` season, a quarter `2026-33..36`, an interval
  `2026-W36/2026-W38`, `../2026-09`, `2026-09/..`), or a deictic term resolved
  at write time: `today`, `tomorrow`, `this-week`, `next-week`, `this-month`,
  `next-month`, `this-quarter`, `next-quarter`, `this-year`. Weeks are ISO
  weeks, Monday to Sunday, in every context.
- `--clock HH:MM/HH:MM` is a time-of-day interval, read in the resolver's
  timezone, which may cross midnight.
- `--relative target:RELATION[:min[:max]]` anchors to another intention or
  commitment with an RFC 9253 relation (`FINISHTOSTART`, `FINISHTOFINISH`,
  `STARTTOFINISH`, `STARTTOSTART`) and an optional gap.

`--duration` is an ISO 8601 duration (`PT90M`) or a range `nominal:min:max`
(`PT1H:PT30M:PT2H`). `--cadence` is an RRULE using date-level parts only; it
makes the intention recurring and needs a `--calendar` anchor to expand within.
`--habit` holds a recurring intention as **habit**: its context cues it and it
needs no plan. A habit has no occurrences; its unplaced, unretired
instances are dormant, refused by `resolve` and `select`, left out of
`unresolved` and of `intention-inconsistency`, and nothing is written to them,
so `--clear-habit` brings them straight back. Placed instances behave as
before. A habit stays active and must still reach a firm terminus, so a
withdrawn reason reports it unserved. Setting `habit` is the person's act:
a source carrying a harness is refused whatever `--policy` it names, while
clearing it is anyone's. `habit` is in the projection from 0.2 on and is
refused in a 0.1 workspace, naming `migrate`.

### Occurrences

A recurring intention is one file. Its occurrences are computed from the
cadence whenever something reads them, and each has an address,
`<recurring id>@<date>`, which every verb that takes an intention accepts:

```sh
intentions occurrences --to 2026-10-31
intentions intention retire int_01a0…@2026-10-06 --kind abandoned    # skip one
intentions intention edit int_01a0…@2026-10-13 --calendar 2026-10-14  # move one
intentions select int_01a0…@2026-10-20 --candidate 1                  # place one
```

The first act on an occurrence writes it as an *instance*, an ordinary
intention with its own id, which the result carries beside `materialised`, the
address it came from. The acts are `select`, `commitment adopt`, `intention
edit`, `firm` and `retire`, `acknowledge` on either side of a flag, and a
reference to it from another object. A refused act writes nothing. The
instance stands for that day from then on, retired or not, and keeps its
fields when the recurring intention is edited; every other day follows the
edit.

`unresolved` and `check` cover the occurrences whose window ends after now and
starts within `resolver.horizon`. One nobody acted on drops out when its
window passes, and nothing records whether it was done.

A **desire** is a want the person has expressed and not yet committed to,
stored in `desires/` with a `des_` id: title, optional description, activity
and location as hints, an optional `for-the-sake-of` link to a terminus that
may still be a draft, and nothing an intention is made of. Nothing resolves,
checks or grounds it, and two desires may conflict freely. Adopting one
writes a tentative intention from it and retires it as `adopted` naming the
intention; adoption is refused bare, since a want with no terminus and no
duration or window would become a terminus, a terminus titled as an errand.

A **terminus** is an intention with no window, no duration and no `serves`
entries: a held practice, or a **policy** when it carries
`--auto-select` or `--auto-firm`. Conditions are admitted on termini only.
Every other intention reaches a firm terminus of its own subject through
`serves`, by any path of the three roles; one that does not is `unserved`: an
error in `validate`, and the write that would leave it so is refused. In a 0.1
workspace both are warnings. Upkeep, such as keeping a garden alive, is usually
for something further, and that is the terminus; the skill has a harness ask. A
terminus is the person's word: it
inert until it is firm, grounding nothing and authorising nothing; no
policy applies to it, and `firm` on one is refused for any source carrying a
harness. A harness may draft a terminus tentative, a policy included; only
the person firms it. Setting a firm policy tentative suspends it and
retiring it ends it, and either withdraws what rested on it: every intention
firmed under it is in error until the person re-firms it by their own act
or sets it tentative, while a resolution record selected under it is
history and only warns.

The walk to a terminus passes through retired intentions. At one retired as
`superseded` it continues at `superseded_by`; at one retired as anything else
it continues through that intention's own `serves`. A retired terminus
grounds nothing, but a superseded one grounds through its successor, so a
reason replaced by a firm terminus keeps everything that rested on it
grounded, with no edits to the dependents. A terminus admits `abandoned` and
`superseded` only, superseded by a terminus of its subject; it is never
`fulfilled`. Retiring one is refused when an intention served now would be
left with no firm terminus, naming those intentions and the two ways out:
set the terminus tentative to withdraw it, or supersede it with one or more
termini, at least one firm.
A firm terminus is the person's to retire, and a harness may retire only a
tentative terminus it drafted. An intention whose `in-order-to` or
`instance-of` end was abandoned is warned (`abandoned_end`), so pending
instances of an ended arrangement prompt the person to retire them.

One practice is often found to be two: *looking after my health* becomes
*staying strong into old age* and *keeping a calm mind*. Retire the terminus superseded by both, with
`--superseded-by` repeated; the file carries a block-sequence list sorted by
id, and one successor is always written as an id. The walk tries every
successor and grounds if any does. What rested on the old terminus stays
grounded, but nothing yet says which successor each dependent is for, so the
retire result and `validate` report each one at info level
(`split_terminus`), with re-pointing its `serves` entry as the fix. Which self
an intention is for is the person's to say, and a dependent may serve both.
Only a terminus is split; anything else names one successor.

### Resolution

`resolve` takes an intention's duration and window, intersects the eligible
availability of the subject and every party (unretired, unexpired, activities
admitting the activity, location sharing a URI, scope visible), enumerates
candidates on a `resolver.step` grid within each occasion's remaining
capacity, and ranks them: rank 1 displaces nothing, rank 2 only tentative
things, rank 3 something firm or accepted; then by preference, then earliest.
Overlap with a transparent commitment is free. The range runs from now to the
earlier of the window's end and `resolver.horizon`.

`select` never chooses for a person: `--candidate N` records their choice,
`--policy` lets a harness take the top rank-1 candidate under a firm
`auto_select` policy the person holds; a tentative one is refused by name.
Anything displaced is listed on the record and left
alone; `check` shows it as a `window-clash` on both until the person
acknowledges it or re-resolves.

**Zones.** A placement's start is an RFC 3339 datetime with its offset, and
may end in one RFC 9557 suffix naming the IANA zone it is local to:
`2026-09-15T09:00:00+10:00[Australia/Melbourne]`. `select` writes the
`resolver.timezone` zone on the intention, the record and any commitment (UTC
gets no suffix); `resolve` candidates stay plain instants. Only that one form
is admitted: an offset suffix, a tag, the `!` flag, more than one suffix, a
suffix on a calendar day, or a suffix on any other datetime is an error. The
instant always comes from the offset, and versions hash the instant in UTC, so
adding or changing a zone moves no version. Nothing back-fills existing
placements.

### Calendar holds

A harness that writes to the person's calendar may write a busy **hold** for
a placed intention with no parties, and records it with `intention edit <id>
--external <system>:<uid>` (`icalendar` or `jscalendar`; the value splits on
its first colon, so a UID may carry colons). `--clear-external` drops it. The
link is outside the projection: setting, moving or clearing it leaves the
version unchanged and lapses no acknowledgement, and it needs no policy, so a
harness may record a hold on an intention the person firmed. It is refused,
and an error on `validate`, on an intention with no placement and on one with
parties, whose hold belongs on its commitment; an edit that adds parties to a
held intention must clear the link in the same write; and no two intentions,
retired or not, may carry the same `system` and `uid`. A replacing `select`
and retirement both keep it. `intention list --external <uid>` finds the
holder, retired ones included, which is how an importer recognises its own
hold and skips it. A hold imported as a commitment before that check existed
(or arriving by merge) leaves an intention and an unretired commitment
sharing one link: `validate` warns (`hold_imported`) on the intention, once
per commitment, with both fixes, cancelling the commitment if it is the
intention's own hold or clearing the intention's link if it is a real event
sharing the UID, and a write that sets such a link is accepted with the same
warning under `findings`. The CLI writes no events: the hold's shape (start and
duration, a URI location, the title, always opaque, `STATUS` from stability)
and releasing it after `abandoned` or `superseded` are the harness's, set out
in the `intentions-calendar` skill.

### Calendar import

The harness parses the calendar; the CLI decides what crosses. `commitment
import --event <file|->` takes one occurrence as JSON: `system`, `uid`,
`start` (a calendar day for an all-day event), `duration`, and optionally
`recurrence_id` (the original start, for every occurrence of a recurring
event), `title`, a URI `location`, `transparent`, `organizer` and
`attendees`, each `{address, status, non_participant}`, and `time_zone`, the
zone the start names. Nothing else crosses.

**Zones on import.** A `time_zone` this binary's tz database knows is kept as
the start's suffix, with the offset left as given. UTC (`UTC`, `Etc/UTC`, or a
start ending in `Z`) gets none. Any other name, such as a Windows zone, is
dropped and reported as `zone_dropped`, so the CLI never records a zone it
can't check. A `start` that already carries a suffix must name the same zone.
A re-import that only gains or changes the zone is `updated`, with the version
unchanged.

**Parties on import.** Non-participants and entries with no address are
dropped. An address listed under `calendar.addresses` in `intentions.yaml`
becomes that subject's URI; any other `mailto:` is lowercased. `ACCEPTED` is
`accepted`; `TENTATIVE`, `NEEDS-ACTION` or none is `tentative`; `DECLINED` and
`DELEGATED` are `declined`, in either format's spelling. An organizer with no
attendee entry is `accepted`. The subject (`defaults.subject`, or
`--subject`) is always a party: as mapped when the event names them,
`accepted` when it names no one (a ticket, a block they made), `tentative`
when it names only others.

```yaml
calendar:
  addresses:
    https://example.org/people/ben:
      - mailto:ben@example.org
      - mailto:ben@work.example
```

**Re-import.** An event that is an intention's own hold creates nothing
(`recognised`). Otherwise the commitment carrying the same `system` and
`uid` is updated in place, keeping its id, its acknowledgements and the
intention it was adopted for: for a recurring occurrence, the one at the same
start or still at `recurrence_id`; for a single event, the one there is. One
the person cancelled stays cancelled (`retired`). Several single-event
matches with none at the start are refused; `--commitment <id>` names the
one meant.

**Adopting.** A person who meant to see the quartet and has the ticket in
their calendar says so with `commitment adopt <cmt> <int>`. It is a selection
by the person: a RESOLUTION record with `selector: person` and
`candidates_considered: 1`, the intention placed at the event, and the
commitment naming the intention while staying an import. The intention must be
the subject's own, with no parties and no hold link, and no other commitment
may name it; a placed intention needs `--replace`. The two are then one
occupation: they never clash, and where their times agree the person's
capacity is spent once. If the venue moves the event, the re-import keeps the
link and `validate` warns `adopted_moved` until it is adopted again.
Cancelling the commitment clears the intention's placement; a replacing
`select` releases the import without cancelling the venue's event.

## Agent skill

The binary carries a set of two agent-facing skills, stamped with the binary's
version so skills and verbs cannot drift. This is the recommended setup for
any harness that will drive `intentions`.

| Skill | Teaches |
|---|---|
| `intentions` | the list-before-add loop, a verb table, and the rules that keep a harness on its side of the line (draft tentative, never invent a slot, never firm without a policy) |
| `intentions-calendar` | importing calendar events as commitments, calendar holds, zones across the calendar boundary, and answering, cancelling and listing commitments |

A harness that loads skills by description reads `intentions-calendar` only
when an event, a hold or a commitment is in hand. The core keeps the rule that
matters even without it: a commitment is accepted, declined or cancelled only
on the person's word.

`install` writes the whole set unless `--skill` narrows it. For each skill `<s>`:

| Preset | Writes | Read by |
|---|---|---|
| `claude` (default) | `.claude/skills/<s>/SKILL.md` | Claude Code, GitHub Copilot |
| `copilot` | `.github/skills/<s>/SKILL.md` | GitHub Copilot |
| `agents` | `.agents/skills/<s>/SKILL.md` | GitHub Copilot; the vendor-neutral Agent Skills location |
| `cursor` | `.cursor/rules/<s>.mdc` | Cursor |
| `agents-md` | one bounded section in `AGENTS.md` holding both skills | Codex, Jules, Gemini CLI, Cursor, Copilot, and others |

```sh
intentions skill install                      # both skills for Claude Code (and Copilot)
intentions skill install --harness cursor     # one Cursor rule per skill
intentions skill install --harness agents-md  # section in AGENTS.md; the rest of the file is untouched
intentions skill install --user               # personal location (claude/copilot/agents presets)
intentions skill install --skill intentions   # one skill only (repeatable)
intentions skill install --dir ./out          # one skill's SKILL.md (the core, unless --skill names another)
intentions skill show --skill intentions-calendar --harness cursor  # print any variant to pipe elsewhere
```

GitHub Copilot reads all three skills directories, so install to exactly one;
`install` warns, per skill, if it sees a second. `install` never overwrites a
skill file it did not write (pass `--force` once if you are replacing a
hand-written one), and for `agents-md` it owns only the text between its
markers. `skill install --check` verifies every skill without writing and exits
4 on drift or a missing file, which is how CI keeps the committed copies under
[`.claude/skills/`](.claude/skills/) honest. The sources are
[`skills/intentions/SKILL.md`](skills/intentions/SKILL.md) and
[`skills/intentions-calendar/SKILL.md`](skills/intentions-calendar/SKILL.md).

**Upgrading:** after installing a new binary, re-run `intentions skill install`
with the same flags as before. A skill installed before the split into two
fails `--check` (the calendar skill is `missing`) until you do.

## Use from Claude Desktop or any MCP client

`intentions serve --mcp` serves one workspace over stdio (or, with `--http`,
over Streamable HTTP for hosted clients, behind a bearer token) with one tool per
verb; every result equals the verb's `--json` output, and every refusal the
verbs make, the tools make. Claude Desktop users install the `.mcpb` bundle
from the releases page and pick a workspace folder; other clients run the
binary with `serve --mcp`. The server sends both agent skills as its
instructions, so a client that never reads the repository still gets the
discipline, plus the workspace's own `intentions.md`.

Use the skill and CLI where the harness has a shell, and the server where it
does not; the reasoning and the client configurations are in
[`docs/mcp.md`](docs/mcp.md).

### Firming a terminus from a client

A terminus is the person's word, and no call from a model firms it. When the
client can ask the person directly (it declares MCP elicitation),
`intention_firm` on a tentative terminus puts the question to them in the
client's own form, built by the server from the file. If they confirm, it is
firmed as their act: `source.author` from the server's configuration, no
harness, exactly as `intentions intention firm` writes it. Otherwise nothing
is written.

A client that cannot ask by elicitation but can show an MCP App view, as Claude
Desktop can, gets a refusal naming `terminus_ask` instead. That tool shows the
person a small view in the conversation, with the same message and **Firm** /
**Not now** buttons. The buttons call tools only the view can reach, never the
model, and a click on **Firm** writes the same record, with
`confirmed_by: view` in the result. This works over stdio only, which is how
the Desktop bundle runs; over HTTP the refusal names the CLI command.

`serve --mcp --no-ask` turns both off. See
[docs/mcp.md](docs/mcp.md#firming-a-terminus).

Clients checked (December 2026):

| Client | Can ask the person | What happens |
|---|---|---|
| Claude Code 2.1.337 | Yes: declares form and URL elicitation, on protocol `2026-07-28` | The form appears in the terminal; a confirmation firms the terminus as the person's act |
| Claude Desktop (local agent mode) | Through the view: declares MCP Apps but no elicitation, on protocol `2025-11-25` | `terminus_ask` shows the view; a click on **Firm** firms the terminus as the person's act. **Not now** leaves it tentative. The model is not offered the view's tools and cannot call them, through the App view tool list either; the view's calls come over a second connection Desktop opens for it |
| Claude on the web, over a remote connector | Yes: declares elicitation, and MCP Apps too, on protocol `2025-11-25` | `intention_firm` shows the form, and accepting it firms the terminus as the person's act. `terminus_ask` refuses, as for any client that can be asked with a form |
| Claude Desktop and Claude on a phone, over a remote connector | Declare the same as the web | Whether the form appears isn't checked |

## Attribution

Every writing verb resolves its `source` from `--author`, `--harness`,
`--model`, then `INTENTIONS_AUTHOR`, `INTENTIONS_HARNESS`, `INTENTIONS_MODEL`,
then `defaults.source.author` in `intentions.yaml`. An intention or an
availability with no author is refused: a speech act with no speaker is not
one. A harness may draft a tentative intention; setting `firm` with a harness
in the source needs `--policy`, and the policy's id is written to the
intention's `firmed_under` so the file itself shows what authorised it. A
person's own firming leaves `firmed_under` absent.

For deterministic tests, `--now` (or `INTENTIONS_NOW`) fixes the clock that
deictic terms and default timestamps use.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | success |
| 1 | runtime error |
| 2 | usage error, including every write the format rules refuse |
| 3 | not found |
| 4 | check failed (`validate` with errors, `index --check` with drift) |
| 5 | no workspace |

In `--json` mode a failure writes `{"error": {"code", "message"}}` to stderr
and nothing to stdout, except `validate` and `index --check`, whose report on
stdout is the result and whose exit code is the verdict.

## Workspace discovery

`--workspace`, then `INTENTIONS_WORKSPACE` (a directory without
`intentions.yaml` is an error, never a fallback), then the nearest ancestor of
the current directory holding `intentions.yaml` or a `.intentions` pointer file
whose content is a path.

Keep the workspace in a subdirectory of a repository and write a pointer at the
root, so every verb finds it from anywhere in the tree:

```sh
intentions init ./planning --pointer --author <uri>   # at creation
intentions workspace pointer ./planning               # for a workspace that exists
```

The path is written relative when the workspace lies inside the pointer's
directory, so the file survives being cloned elsewhere, and absolute when it
does not, in which case the verb says it is machine-specific and should not be
committed. A pointer naming a different workspace is never replaced without
`--force`.

## Versions

Every object has a version: the sha256 of the RFC 8785 canonical JSON of its
scheduling projection, the fields that bear on consistency. It is written to
the file under `version`, immediately after `id`, so a diff shows whether an
edit changed the projection, and the computed value is always authoritative.
`firmed_under`, like `source`, is outside the projection. Prose, `source`,
`timestamp` and acknowledgements are never in the projection; editing them
leaves the version unchanged. The golden vectors in
`internal/projection/testdata` pin the canonical bytes for the spec's examples.

### Formats

This binary writes `intentions/0.3` and reads `intentions/0.1`, `0.2` and
`0.3`. Each
object is read, projected and written under the format its workspace names,
so a 0.1 workspace keeps its spellings (`duration` and `conditional` on
availability, `origin: {resolution: …}` on a commitment), its versions and
its rules until migrated; loading and re-saving a 0.1 file changes nothing.
From 0.2 on those fields are `capacity` and `activities`, `origin` is
`resolution` or `import` with a sibling `resolution` field, and an intention
that reaches no firm terminus is refused on write and an error on `validate`.
A workspace naming a format this binary does not read is refused, naming both.

Under 0.3 the occurrences of a recurring intention are computed rather than
written, so `generate` is refused and a recurring intention needs a start date.
Each file is at `<type>/<YYYY-MM>/<id>.yaml`, the UTC month its id was minted
in, so no edit moves one. A file elsewhere under its type directory, which a
late merge can leave, is still read; `validate` reports it as `misplaced_file`
and `migrate` moves it. No projection changed, so 0.2 and 0.3 versions are the
same. A 0.2 workspace keeps flat directories and generated instances until it is
migrated. A binary older than 0.3 support (v0.21.0 and earlier) refuses a 0.3
workspace by name, so upgrade every binary that shares one before migrating it.

`habit` joined the 0.2 intention projection after files carried
`intentions/0.2`: the format's one named exception to the freeze rule,
admitted because it is omitted at its default, so no existing version moved.
A binary older than `habit` (v0.15.0 and earlier) keeps the field but neither
hashes nor applies it, so it reports a habit as `stale_version`, fails
`index --check`, and keeps generating its instances. Upgrade every binary
that shares a workspace before anyone sets `habit`. Under 0.1 it is a
validation error naming `migrate`, hashed as if absent and given no effect.

An intention's `external`, the calendar hold link, is admitted under 0.1 and
0.2 and outside both projections, so no version moves. A binary older than it
(v0.16.0 and earlier) keeps the field verbatim but neither validates it nor
knows it marks a hold. Upgrade every binary that shares a workspace before a
harness records holds.

Adopting is new in this release. A binary older than it (v0.17.0 and
earlier) reports a `window-clash` between an adopted commitment and its
intention, and doesn't know the import findings. Upgrade every binary that
shares a workspace before anyone adopts. An imported commitment written by
hand before `commitment import` existed may get different `parties`, and so
a new version, on its first re-import; acknowledgements on it lapse as for
any re-import change.

A zone suffix on a placement start is new in this release, under 0.1 and 0.2,
and outside both projections. A binary older than it (v0.17.0 and earlier)
reports a zoned start as `unparseable`. Upgrade every binary that shares a
workspace before selecting or importing with this release.

A terminus superseded by several is new in this release, under 0.1 and 0.2,
and outside both projections. A binary older than it (v0.17.0 and earlier)
fails to read a list-valued `superseded_by`. Upgrade every binary that
shares a workspace before anyone splits a terminus.

`intentions migrate` moves a workspace to 0.3. From 0.2 it moves each file to
its month with its bytes unchanged and rewrites `format` and the index. It
refuses, writing nothing, while a recurring intention has no start date, an id
yields no month, or an object has two files that differ. From 0.1 it first
rewrites the shapes and names, recomputes every version, and carries across
every acknowledgement whose counterpart changed only by the migration, so
nothing lapses; it refuses while any intention is unserved. Nothing a person
wrote changes.

A 0.2 workspace may hold many generated instances nobody touched. `--prune`
deletes those that are unplaced, unretired, unacknowledged, referred to by
nothing, and the same as the occurrence the cadence still yields. They are
listed on stderr before any is deleted, with a warning when the workspace is
not in a git work tree.

Merge or close open branches first. Run `migrate --check --prune` to see both
what would move and what could go, then migrate on a clean checkout and review
the diff.

## Review workflow

The CLI performs no git operations. See
[docs/review-workflow.md](docs/review-workflow.md) for the branch-to-PR loop
and a CI job that runs `validate` and `index --check`.

## Relationship to the specification

Format knowledge lives in `internal/model` (types, canonical order, codec,
rules), `internal/projection` (the frozen field sets and normalisation) and
`internal/temporal` (the pure temporal engine). The upstream specification's
scenarios are this implementation's acceptance suite. Where the text
underdetermines a behaviour, the decision is recorded in
[SPEC-FEEDBACK.md](SPEC-FEEDBACK.md).

## License

MIT. See [LICENSE](LICENSE).

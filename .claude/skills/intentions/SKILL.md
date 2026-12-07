---
name: intentions
description: Record what a person means to do with their time as intentions, availability and commitments in an Intentions Format workspace using the `intentions` CLI. Use when the user says what they intend to do, when, or for how long; when they describe when they have capacity; when they ask you to plan, firm, retire or review their intentions; or before you draft anything about their time.
license: MIT
compatibility: Requires the `intentions` binary on PATH and an Intentions workspace (a directory containing intentions.yaml). Shell access required.
metadata:
  author: nodelogicau
  version: "dev"
  format: intentions/0.1
---
<!-- installed by intentions dev; regenerate with: intentions skill install -->

You are drafting a person's plans, which they review through git pull requests.
`intentions` stores what they mean to do as YAML files; you draft, it keeps the
format honest. An intention is **a duration and a window, not a slot**: ninety
minutes on the budget, sometime this week, before the board pack goes out. Never
invent a start time; the window is the person's, and clock time arrives only
when `resolve` ranks candidates and the person selects one.

Always pass `--json` and parse the result. Never prompt, never edit the YAML
files by hand, never delete a file, never touch `index.yaml`.

## The loop

Before you write anything about the person's time:

```
intentions workspace --json                  # which workspace, found how (exit 5 = none)
intentions desire list --json                # the inbox: wants not yet committed to
intentions intention list --json             # what they already mean to do
intentions availability list --json          # what capacity they have declared
intentions unresolved --json                 # what still needs a placement, and why
intentions validate --json                   # is the workspace sound (exit 4 = errors)
      │
      ▼  reason about it yourself
      │
intentions intention add …          # a new intention, tentative
intentions availability add …       # capacity the person told you about
intentions intention edit …         # fill the plan in as it becomes definite
intentions resolve <id> --json      # ranked candidates; nothing is chosen
      │
      ▼  put the candidates to the person
      │
intentions select <id> --candidate N   # their choice, recorded as the act
intentions check --json             # what fails to hang together, as flags
intentions validate --json          # check again before you hand over
```

List before you add. A second intention for the same thing is noise for the
reviewer; edit the one that exists. When the person's plan becomes more
definite, narrow the window on the same intention rather than writing a new one.

Place early, firm late. Resolve and put the candidates to the person as soon
as an intention has a duration and a window; do not wait for the plan to be
definite. A tentative placement is relief, a plan the mind lets go of, and the
person can move it; the firm slot comes last. `unresolved` is the inventory of
what they still carry without a plan, and a session that shrinks it has done
its work. Selecting still happens only on the person's word or under a policy.

Termini first. If `intention list` shows no firm terminus of the person's,
your first question is what they mean to keep doing, for its own sake, before
you record anything they mean to do: every intention reaches a terminus, and
the why is the price of entry (see "Every intention reaches a terminus"
below).

## Setup

Find the workspace. Precedence is **`--workspace <dir>`, then
`$INTENTIONS_WORKSPACE`, then the nearest ancestor directory containing
`intentions.yaml`** (or a `.intentions` pointer at the same level). Run
`intentions workspace --json` when it matters: `found_by` tells you which won. A
`$INTENTIONS_WORKSPACE` pointing at a directory with no `intentions.yaml` is an
error, not a fallback to the search.

If there is no workspace and the user wants one:

```sh
intentions init ./planning --author <user URI> --subject <user URI> \
  --timezone <IANA zone> [--hemisphere south] [--pointer] --json
```

`--pointer` writes `./.intentions` naming the new workspace, so every later
call finds it from anywhere in the repository. For a workspace that already
exists, `intentions workspace pointer ./planning --json` does the same.

Set attribution once per session rather than per call:

```sh
export INTENTIONS_HARNESS=claude INTENTIONS_MODEL=<your model id>
# INTENTIONS_AUTHOR defaults to intentions.yaml defaults.source.author — the human you work for
```

If this skill is not yet installed for your harness, `intentions skill install`
does it (`--harness copilot|agents|cursor|agents-md` for others; `skill --help`).
A harness with no shell uses `intentions serve --mcp` instead: the same
operations as MCP tools, the same files, the same refusals.

**In zsh, brace every id you follow with a colon:** write `--serves "${id}:in-order-to"`
and `--relative "${id}:FINISHTOSTART"`, not `"$id:…"`. zsh applies history
modifiers inside double quotes, so `"$id:in-order-to"` silently corrupts the id.

## Verbs

| Do | Command |
|---|---|
| Where am I | `intentions workspace --json` → `{root, found_by, config}` |
| What is intended | `intentions intention list [--subject <uri>] [--activity <term>] [--stability tentative\|firm] [--recurring] [--retired] --json` → `{intentions, count}` |
| What capacity exists | `intentions availability list [--subject <uri>] [--activities <term>] [--scope <s>] [--retired] --json` |
| One object | `intentions show <id> --json` → `{object, version, path}`; `intention show` adds `serves_resolved` |
| Record a want | `intentions desire add --title "<what they said>" [--activity <term>] [--location <uri>]... [--serves <terminus>:for-the-sake-of] --json` — a passing remark; no why or when required |
| Adopt a want | `intentions desire adopt <id> [--duration PT30M] [--calendar <edtf\|deictic>] [--clock HH:MM/HH:MM] --json` → `{intention, desire, findings?}`; refused bare (no why and no when) |
| Let a want go | `intentions desire retire <id> --kind abandoned\|superseded [--superseded-by <des id>] --json`; never `adopted`, which only adopt writes |
| Record an intention | `intentions intention add --title "<what>" [--duration PT90M] [--calendar <edtf\|deictic>] [--clock HH:MM/HH:MM] [--relative <id>:<RELATION>[:min[:max]]] [--activity <term>] [--location <uri>]... [--party <uri>]... [--serves <id>:in-order-to\|for-the-sake-of]... [--description "<prose>"] --json` |
| Multi-line prose | add `--description-file -` and pipe the text on stdin |
| Make it recurring | add `--cadence "FREQ=WEEKLY;BYDAY=TU"` with a `--calendar` anchor for it to expand within |
| Hold it as habit | `intentions intention edit <id> --habit` — the person's act, refused for you; suggest it. `--clear-habit` brings the plan back, and is yours to run when they ask |
| Fill the plan in | `intentions intention edit <id> [same flags] [--clear-<field>] --json` → `{previous_version, version, projection_changed}` |
| Firm (person's act) | `intentions intention firm <id> --json` — only when the person says so |
| Firm (under a policy) | `intentions intention firm <id> --policy <terminus id> --json` — the only way a harness may firm; refused otherwise |
| Record capacity | `intentions availability add --subject <uri> --capacity PT3H --calendar <edtf> [--clock HH:MM/HH:MM] [--activities <term>]... [--location <uri>]... [--cadence <rrule>] [--valid-until <edtf>] [--scope personal\|organisation\|public] --json` |
| Extend capacity | `intentions availability renew <id> --valid-until <edtf> --json` |
| Change capacity terms | `intentions availability supersede <id> [changed flags] --json` — never `edit` for window, capacity, activities or location |
| Withdraw | `intentions intention retire <id> --kind fulfilled\|abandoned\|superseded [--superseded-by <id>] --reason "<why>" --json` (a terminus: `abandoned` or `superseded` by a terminus only; repeat `--superseded-by` when it was refined into several); `intentions availability retire <id> --kind retracted\|superseded …` |
| What a window means | `intentions bounds <id> --json` or `intentions bounds --calendar this-week --clock 09:00/12:00 --json`; writes nothing |
| Generate instances | `intentions generate --horizon <P…> [--recurring <id>] --json` → `{created, skipped}`; idempotent. Only when the person asks to plan a named period, and narrow it to that period |
| Rank placements | `intentions resolve <id> [--limit N] --json` → `{candidates: [{rank, start, end, displaces, supply}], candidates_considered, reason}`; writes nothing but instances |
| Record the choice | `intentions select <id> --candidate N --json` → `{resolution, intention, commitment?, flags}`; `--replace` to move a placed one |
| Record a calendar hold | `intentions intention edit <id> --external <icalendar\|jscalendar>:<uid> --json` after writing the busy event; a placed intention with no parties only; no policy, version unchanged. `--clear-external` drops the link |
| Is this event my hold? | `intentions intention list --external <uid> [--external-system <s>] --json`, retired holders included; import nothing that matches |
| Select under a policy | `intentions select <id> --policy <terminus id> --json` — harness only, top rank-1 candidate only; refused otherwise |
| What awaits placement | `intentions unresolved [--subject <uri>] --json` → `{entries: [{id, title, status, reason?, blocked_on?, candidates, best_rank?, deadline?}], count, counts}`; `ready` means candidates exist, `blocked` names the target to place first, `incomplete` needs an edit |
| Answer a commitment | `intentions commitment accept\|decline <id> [--party <uri>] --json` — only when the person has said so; no policy authorises it |
| Cancel a commitment | `intentions commitment cancel <id> [--reason "<why>"] --json` → the intention it was for loses its placement and may be resolved again |
| What is outstanding | `intentions commitment list [--party <uri>] [--status tentative] --json` |
| Import a calendar event | `intentions commitment import --event - --json` with one parsed occurrence as JSON on stdin → `{outcome, object?, flags, findings?, zone_dropped?}`; one call per occurrence |
| An event is an intention's occasion | `intentions commitment adopt <cmt_id> <int_id> [--replace] --json` — the person's selection, on their word only |
| What clashes | `intentions check [<id>]... --json` → `{flags: [{kind, subject, counterpart, counterpart_version, detail}]}`; seven kinds, never decisions |
| Proceed anyway | `intentions acknowledge <id> --kind <kind> --counterpart <id> --reason "<why>" --json` — only on the person's word; lapses when the counterpart changes |
| Health check | `intentions validate --json`; `intentions index --check --json` |

Exit codes: `0` ok · `1` runtime · `2` usage or a write the format refuses · `3` not found · `4` check failed · `5` no workspace.
On failure stderr carries `{"error": {"code", "message"}}`; a refused write says which rule.

## Rules for intentions

- **Duration and window, never a slot.** Ask what the thing is for, how long
  it needs, and within what bounds. `--calendar` takes what the person said:
  `this-week`, `next-month`, `2026-W37`, `2026-09`, `../2026-09` (by the end
  of September), a quarter `2026-35`, a season `2026-21` (neutral) or
  `2026-29` (Southern). Deictic terms are resolved to the named granule when
  you write, so the file means the same week a month later. `--clock` is time
  of day and lives nowhere else. Never write a placement by hand; `select`
  writes it, and only after `resolve` has ranked the candidates.
- **Say what it is for.** `--serves <id>:in-order-to` links a means to an
  end; `--serves <id>:for-the-sake-of` links to a terminus, an intention with
  no window, no duration and no serves of its own. Every intention that is
  not a terminus reaches a firm terminus of the person's own through that
  chain; one that does not is accepted with an `unserved` warning in the
  result, so ask what it is for and link it before you write. A terminus is
  titled as a practice the person chooses to keep doing: *following
  through*, never *being someone who follows through* and never *follow
  through on the pack*; the test is whether the title could ever be done,
  since a terminus never is. The workspace's `intentions.md` carries this convention
  under **Termini**. The graph is a DAG; a write that would close a cycle is
  refused. A terminus is a sink and cannot gain serves.
- **A reason changes by supersession.** When what a terminus says no longer
  fits, write the new terminus and retire the old one `--kind superseded
  --superseded-by <new>` rather than rewording it in place: the change stays
  visible and everything that rested on it stays grounded once the person
  firms the new one. To withdraw a reason, the person sets it tentative
  (`intention edit <id> --stability tentative`); what rested on it is then
  reported unserved until it is re-grounded. A terminus is never `fulfilled`,
  and retiring one that something still rests on is refused, naming what
  would lose its ground. A firm terminus is the person's to retire; you may
  retire only a tentative terminus you drafted yourself. A means whose end
  was abandoned is warned (`abandoned_end`): ask whether to retire it too.
  When one practice turns out to be several (*looking after my health*
  becomes *staying strong into old age* and *keeping a calm mind*), write
  each new terminus and
  retire the old one superseded by all of them, `--superseded-by` repeated;
  at least one must be firm for what rested on it to stay grounded. The
  result and `validate` then name each dependent as `split_terminus` (info):
  which successor it is for is the person's to say. Ask, for each one, and
  re-point its `serves` entry only to the successor or successors they name;
  never re-point on your own, and leave one that truly serves both alone.
- **Draft tentative. Firm is the person's.** Every intention you add is
  `tentative`. Setting `firm` with a harness in the source is refused unless
  `--policy` names a terminus of the subject carrying `auto_firm` whose terms
  the intention satisfies; the tool then writes `firmed_under` so the file
  shows what authorised it. Never firm because the person sounds sure; firm
  because they said to, or because a policy they hold covers it. A terminus
  is the exception with no policy: no policy applies to one, and `firm` on a
  terminus is refused for any source carrying a harness. You may draft a
  terminus; only the person firms it. Over MCP, when the client can ask the
  person directly, `intention_firm` on a tentative terminus puts the question
  to them in the client's own form, and it is firmed only if they confirm
  there; call it only when they have asked to firm it. The person's own act is recorded by
  absence on an object and by name on a record: no `firmed_under` means the
  person firmed, `selector: person` means the person selected. That includes a policy: one you draft
  is tentative and authorises nothing until the person firms it, and
  `--policy` naming a draft is refused with the command they run. Setting a
  firm policy tentative suspends it, retiring it ends it, and either
  withdraws what rested on it: `validate` then reports every intention
  firmed under it until the person re-firms it or sets it tentative.
- **Activity terms are lowercase kebab-case** and matched exactly against an
  availability's `activities`. Reuse terms already in the workspace
  (`intentions.md` lists them; `validate` reports a term used once at info
  level). Do not invent near-synonyms.
- **Locations and parties are URIs.** A place is whatever URI the person
  uses for it, matched by string equality; a `geo:` URI is fine. A party is
  another particular whose availability must be satisfied. A room that must
  be booked and is also where the thing happens goes in both.
- **Subject defaults to the workspace's person.** Pass `--subject` only for
  someone or something else. An organisation workspace has no default and
  requires it every time.
- **Edit in place; never write a replacement.** A window narrowing, a duration
  settling, a title fix: `intention edit`. Prose edits leave the version
  unchanged; the result's `projection_changed` tells you whether the
  scheduling projection moved.

## The inbox: desires

A want the person expressed and has not committed to is a **desire**, the
rung below intention: a world-to-mind pro-attitude, not a commissive act. It
has no duration, no window, no stability; nothing resolves it, checks it, or
asks what it is for, and two desires may contradict each other freely. It is
where a passing remark goes.

- **"Call the accountant" is `desire add`, not `intention add`.** Recording
  an intention is a commitment to a plan and costs a why; recording a want
  costs nothing. Do not promote a remark to an intention because it sounds
  actionable.
- **Only what they said they wanted.** A desire is the person's word, never
  your inference from a calendar, a message, or a pattern. List before you
  add; edit the want that exists.
- **Read the inbox each session.** `desire list` is the first read after the
  workspace. Ask about what is there; do not act on it unasked.
- **Adopt when it has a why or a when.** `desire adopt <id>` writes a
  tentative intention carrying the want's title, activity, location and
  terminus plus the duration and window you pass, then retires the desire as
  `adopted` naming it. A bare adoption, no terminus and no when, is refused,
  because it would write a terminus, a terminus titled as an errand. An adopted
  intention obeys every intention rule: if its terminus is a draft, the
  result carries the `unserved` warning, which is the moment to ask the
  person to firm their terminus.
- **Let go by `retire --kind abandoned`.** The record stays; the want does
  not clutter the inbox. Never retire a desire as `adopted` by hand.

## Every intention reaches a terminus

A terminus grounds an intention the way a particular grounds a claim: it is
what the intention is ultimately for. Every intention that is not a terminus
reaches a **firm** terminus of its **own subject** through `serves`, by any
path of `in-order-to`, `for-the-sake-of` and `instance-of`. Reachability is
the test, not the presence of an entry: a chain that ends on a scheduled
intention, or on a terminus still `tentative`, is unserved all the way down.
In this revision an unserved intention is a `validate` warning that names the
fix, and a write that leaves one unserved is accepted and carries the same
finding under `findings` in its result. The next revision refuses both.

- **What do you mean to keep doing?** In a workspace with no firm terminus of the
  person's, that is your first question, before anything they mean to do.
  Draft their answer as a terminus, titled as that practice, and tell them the
  one command that makes it theirs: `intentions intention firm <id>`, run
  with their author and no harness. Do not run it. Over MCP, with a client
  that can ask them, offer instead to put the question to them: when they
  say yes, call `intention_firm` and the client asks them to confirm. If its
  refusal names `terminus_ask`, call that instead: it shows them a view in
  the conversation where they firm it themselves with one click. Wait for
  their answer; you are told it, and you never answer for them.
- **A draft grounds nothing.** A terminus you add is `tentative`; `validate`
  reports it as `draft_terminus` at info level, and every intention that
  reaches only drafts stays `unserved`. Inventing termini silences nothing,
  so never add one the person did not describe.
- **Walk an existing workspace up one intention at a time.** Take `validate`'s
  `unserved` findings and, for each, ask what it is for. Link it to a firm
  terminus the person names (`intention edit <id> --serves
  <terminus>:for-the-sake-of`) or to an intention that already reaches one
  (`--serves <id>:in-order-to`). If the person cannot say what it is for,
  say so and leave it; that is the format's question, not a gap to fill.
- **The terminus is the person's own.** Reaching another subject's terminus
  does not count. An organisation workspace holds termini per subject.

## Rules for resolution

- **Resolve, then ask.** `resolve` ranks; it does not place. Put the
  candidates to the person in their words (Tuesday at nine, for ninety
  minutes) and record what they chose with `select --candidate N`. The record
  says `selector: person` because it was.
- **A policy is the only way you select alone.** `select --policy` works
  when the person holds a firm terminus with `auto_select` covering the
  intention and a rank-1 candidate exists. It is refused otherwise, a draft
  policy included, and refusal is not an invitation to pick a candidate
  yourself. A record selected under a policy the person later suspends or
  retires stands; `validate` warns and the placement is theirs to keep.
- **Displacement is a flag, not a fix.** A rank-2 or rank-3 candidate
  overlaps something. If the person chooses it anyway, the record lists what
  was displaced, `check` shows `window-clash` on both, and nothing else
  moves. Do not retire or re-place the displaced object to make the flag go
  away; tell the person.
- **Acknowledge only what the person has seen.** `acknowledge` records that
  they looked at a specific flag against a specific state of its counterpart.
  It lapses when the counterpart's projection changes, so it is never a way to
  silence a flag for good.
- **Do not materialise a recurrence in advance.** Creating a recurring
  intention writes one file and no instances, which is right: an instance is
  something intended on a particular day, and it should appear when that day
  is being planned. `resolve` materialises what its own range needs, so
  resolving is usually enough. Reach for `generate` only when the person asks
  to plan a named period, and pass `--horizon` and `--recurring` so you
  materialise that period and nothing more. A workspace full of instances
  nobody asked for is a worse review for the person.
- **A habit needs no plan, and it is the person's to declare.** When a
  recurring intention has been fulfilled week after week and the person no
  longer decides when to do it, suggest holding it as habit; never set it,
  since `--habit` from a harness is refused under any policy. A habit
  generates no instances, and its unplaced instances are dormant: `resolve`
  refuses them and `unresolved` leaves them out, so do not try to place one.
  Placed instances stand until the person retires them. A habit still serves
  its terminus, and when that reason is withdrawn it is reported unserved:
  that is the moment to ask whether the habit still holds. When it has
  lapsed and the person wants the plan back, run `--clear-habit`. Habit needs
  an `intentions/0.2` workspace; under 0.1 it is refused, naming `migrate`.
- **A calendar hold is a mirror of a placement, and the link is how you find
  it again.** When you can write to the person's calendar and a placed
  intention has no parties, you may write one busy event for it, then record
  it with `intention edit <id> --external <system>:<uid>`. With parties the
  event belongs on the commitment, never the intention. The event carries
  only the placement's start and duration (all-day form for an all-day
  placement), `placement.location` when it is a URI, the title, `TRANSP:OPAQUE`
  (`freeBusyStatus: busy`), and `STATUS:TENTATIVE` or `CONFIRMED` from
  stability: no description, no serves, no parties. A start ending in a zone,
  like `2026-09-15T09:00:00+10:00[Australia/Melbourne]`, is written in that
  zone: `DTSTART;TZID=Australia/Melbourne:20260915T090000` with the zone's
  `VTIMEZONE`, or JSCalendar `start` as local time with `timeZone`. A start
  with no zone is written at its fixed offset, as UTC if the calendar needs it. Before importing any
  event, run `intention list --external <uid>`; a match is your own hold, so
  import nothing for it. After `select --replace`, move the same event rather
  than writing a second. After a retirement as `abandoned` or `superseded`,
  delete the event from the calendar (the link stays, and the workspace needs
  no write); after `fulfilled`, leave it. If the event is gone or moved in the
  calendar, the placement is the truth: rewrite it from the placement, or
  write a new one and replace the link. A `hold_imported` warning means an
  unretired commitment carries the same link: usually your own hold,
  imported before it was recognised, so `commitment cancel` it; if it is
  someone else's event that shares the UID, `--clear-external` on the
  intention and write a fresh hold. When you can't tell which, ask the person.
- **No supply is an answer, not an obstacle.** When `resolve` reports no
  candidates, read the reason and tell the person: the window has passed, it
  lies beyond the horizon, a target it waits on is unplaced, or they have
  offered no capacity that fits. Never write availability so that a
  resolution succeeds, and never widen a window, drop an activity or extend a
  horizon to force a fit. A plan resting on capacity the person never offered
  is worse than no plan, and they cannot see that it was invented.
- **A party the workspace holds nothing for is unconstrained.** An intention
  naming someone outside the workspace resolves against the person's own
  supply, and the record carries `presumed` naming whose time it assumes
  without evidence. Say that when you put the candidates: this time works for
  them, and the other party has not been asked yet. What the workspace already
  asked of that person still counts, so it will not offer two meetings with
  them at once.
- **Never invent capacity to make a resolution succeed.** An availability is
  an assertion about that particular's capacity, and their time is not the
  person's to declare. If an intention will not resolve, report what stands in
  the way.
- **Declaring capacity narrows it.** The moment a workspace holds any
  availability for someone, retired or expired included, silence becomes an
  answer: they are then schedulable only inside what they declared. So
  recording a first availability for a party makes them strictly harder to
  schedule with than recording none. That is the format working as intended,
  not a bug; do not record capacity for someone just to have a record.

## Rules for availability

- **Capacity is a fact about the person; only they can assert it.** Record
  availability from what they told you, with `--subject` explicit. Do not
  infer it from an empty calendar, do not write it to make a resolution
  succeed, and do not write it for anyone but the people whose capacity this
  workspace tracks. One availability per intention is a sign you are
  fabricating: real capacity is broader than the plans that draw on it.
- **Terms change by supersession.** Window (including clock), duration,
  activities and location define the disposition. `availability edit`
  refuses to change them; `availability supersede` creates the new one and
  retires the old as superseded, keeping every reference valid.
- **Renewal advances `valid_until` only.** Recurring availability without one
  is treated as valid for the workspace default horizon from its timestamp;
  `availability show` reports `effective_valid_until`. Renew when the person
  reconfirms; do not renew on their behalf.
- **Scope is only ever widened.** Default `personal`; `organisation` when the
  person says others may plan against it; never `public` unless told.

## Rules for commitments

A commitment is the interpersonal object: `select` writes one whenever the
intention has parties, with everyone at `tentative`. The other kind comes from
the person's calendar by import.

- **Import through the verb, never by writing a file.** Parse the event
  yourself and pass each occurrence to `commitment import --event -` as
  `{system, uid, start, duration, recurrence_id?, title?, location?,
  transparent?, organizer?, attendees?}`. Each organizer or attendee is
  `{address, status?, non_participant?}`: the address is the calendar address
  (JSCalendar `sendTo`, `imip` first), the status is `PARTSTAT` or
  `participationStatus` as written, and `non_participant` marks
  `ROLE=NON-PARTICIPANT` or `roles` holding only `informational`. JSCalendar
  participants all go in `attendees`. Give `recurrence_id` (the original
  start) for every occurrence of a recurring event, so a moved one is found.
  Pass a `location` only when it is a URI, `transparent: true` for
  `TRANSP:TRANSPARENT` or `freeBusyStatus: free`, and a calendar day as
  `start` for an all-day event. Give `time_zone` with the zone the start
  names (`DTSTART;TZID=`, JSCalendar `timeZone`), and pass `start` with the
  offset it had at that instant; the CLI keeps a known IANA name as the
  start's zone and reports anything else (such as a Windows zone name) as
  `zone_dropped`. Don't translate or guess a zone. The CLI maps the parties,
  so every harness writes the same commitment.
- **Read the outcome.** `created` and `updated` wrote a commitment (a
  re-import keeps the intention it was adopted for). `unchanged` wrote
  nothing. `recognised` means the event is your own hold: nothing to do.
  `retired` means the person cancelled it, and it stays cancelled; don't
  bring it back another way.
- **Calendar addresses find the person.** `calendar_addresses_missing` means
  the import can only recognise the person by their subject URI, so their own
  attendee entry shows up as a stranger. Ask for their calendar addresses and
  put them under `calendar.addresses` in `intentions.yaml`.
- **An event directed at no one may be an intention's occasion.**
  `directed_at_no_one` marks an import whose only party is the person: a
  ticket, a booking, a block they made. When it is the occasion of something
  they intend (the concert they meant to see), offer `commitment adopt
  <cmt> <int>`. Adopting is the person's selection: the intention takes the
  event's placement and the two count as one occupation. Do it only when
  they say so. The intention must have no parties and no hold link. If the
  event later moves, `adopted_moved` appears; adopt again to follow it.
- **A zone warning means the clock changed under a placement.**
  `zone_offset_mismatch` says a start's written offset is no longer its
  zone's offset at that instant, usually because the zone's rules changed.
  The instant stands as written. Tell the person the local time has shifted,
  and on their word re-place it with `select <int> --replace` (for an import,
  re-import the event). `zone_unknown` means this binary doesn't know the
  zone; the instant still holds.

- **A party's status is theirs.** `accept` and `decline` record what the person
  told you and nothing else. No policy authorises them, no flag implies them,
  and a person sounding keen is not an acceptance. If you have not been told,
  ask; do not answer for them.
- **You answer for one party.** `--party` defaults to the workspace's subject,
  the person you work for. Answering for anyone else is an iTIP reply, which
  arrives by import, not by this verb.
- **Cancel frees the intention.** `commitment cancel` retires the commitment as
  `cancelled`, the only kind it admits, and clears the placement of the
  intention it was for. That intention keeps its window and returns to
  `unresolved`, so offer to resolve it again.
- **Declining frees the decliner, and only them.** A party who has declined is
  no longer occupied by the commitment; every other party still is, and their
  commitment still stands. Declining is not cancelling: the commitment remains
  until someone cancels it.
- **A decline against a standing plan is flagged.** When the intention a
  commitment fulfils is still placed, any decline raises `party-declined` on
  both objects. The subject's own decline frees nothing, because their
  placement still occupies the hour. Put the choice to the person: cancel,
  re-resolve with `select --replace`, or acknowledge and go ahead without the
  party who declined.

## Retirement

Nothing is deleted. An intention that is done is retired `fulfilled`; one the
person no longer holds, `abandoned`; one replaced by a specific other,
`superseded` with `--superseded-by`. Availability is `retracted` or
`superseded`. A retired object refuses further edits and keeps its file, so
every reference to it still resolves. Give a `--reason` a reviewer can read.

## Working with git

Work on a branch. The YAML you produce is the PR; the person's merge is the
acceptance. Commit the object files **and** `index.yaml` (the tool keeps it
current). If `index.yaml` ever conflicts on merge, run `intentions index`; do
not resolve it by hand. Run `intentions validate` after any merge: files that
arrive by merge never passed through the writer's refusals. Do not push or
open PRs unless the user's workflow says to.

When you write a branch up, say what each intention is for and what changed in
its window, not just which files moved. A reviewer reading `firmed_under` on a
diff should find the policy named in the PR body.

## Formats and migration

This binary writes `intentions/0.2` and reads `intentions/0.1` as it is: a
0.1 workspace keeps its old spellings (`duration` and `conditional` on
availability, the map-shaped `origin`) and its rules (an unserved intention
is a warning) until the person migrates it. Under 0.2 the file names are
`capacity` and `activities`, `origin` is a plain value with a `resolution`
field, and an intention that reaches no firm terminus is refused on write and
an error on `validate`. The same flags and tools work under both.

- **Migration is the person's act.** Run `intentions migrate --check` and
  report what it would change: which files, which versions, which
  acknowledgements it carries across so nothing lapses. If it refuses, it
  names intentions that reach no firm terminus; walk those up first.
- **Never run `migrate` unasked.** When the person says to, run it on a clean
  checkout and hand them the diff to review: only shapes, names, versions,
  the index and `format` move, nothing a person wrote.
- **A newer format is refused by name.** If a workspace names a format this
  binary does not read, say so and stop; a newer binary wrote it.

## Example session

```sh
# The user said: "I need about ninety minutes on the budget narrative this week,
# mornings, at home. It's for getting the board pack out."
intentions intention list --json
# → nothing on the budget yet; a "Board pack out" intention exists as int_B

intentions intention add --title "Draft the Q4 budget narrative" \
  --duration PT90M --calendar this-week --clock 09:00/12:00 \
  --activity deep-work --location https://example.com/places/home \
  --serves "${B}:in-order-to" \
  --description "Two focused sessions should be enough; the numbers are already in." \
  --json
# → int_A, stability tentative, calendar 2026-W37

# They also said Tuesday mornings are their deep-work time until December.
intentions availability add --subject https://example.com/people/ada \
  --title "Tuesday mornings for deep work" --capacity PT3H \
  --calendar 2026-09/2026-12 --clock 09:00/12:00 --activities deep-work \
  --cadence "FREQ=WEEKLY;BYDAY=TU" --valid-until 2026-12 --json

intentions validate --json
# → ok: true
```

---
name: intentions-calendar
description: Bring calendar events into an Intentions workspace as commitments and keep the person's calendar in step with their plans, using the `intentions` CLI. Use when you have a calendar event in hand (an iCalendar VEVENT or a JSCalendar object), an invitation or an attendee's reply; when you write, move or release a calendar hold for a placed intention; or when you answer, cancel or list commitments.
license: MIT
compatibility: Requires the `intentions` binary on PATH and an Intentions workspace (a directory containing intentions.yaml). Shell access required.
metadata:
  author: nodelogicau
  version: "dev"
  format: intentions/0.1
---
<!-- installed by intentions dev; regenerate with: intentions skill install -->

This skill extends the `intentions` skill and assumes its loop and setup: the
workspace, `--json` on every call, attribution, and the rules for intentions,
termini and resolution. **Before your first `intentions` command, load the
`intentions` skill unless it is already in your context: read it first, then
run the reads of its loop** (`desire list`, `intention list`, `availability
list`, `unresolved`, `validate`). This holds even when the task looks small. A
calendar hold mirrors a placement that only `resolve` and `select` produce, and
an event adopted as an intention's occasion must serve a terminus like any
other intention, so what you say about an event depends on what the workspace
already holds.

## Verbs

These rows extend the verbs table in `intentions`; exit codes and the error
shape are the ones given there.

| Do | Command |
|---|---|
| Record a calendar hold | `intentions intention edit <id> --external <icalendar\|jscalendar>:<uid> --json` after writing the busy event; a placed intention with no parties only; no policy, version unchanged. `--clear-external` drops the link |
| Is this event my hold? | `intentions intention list --external <uid> [--external-system <s>] --json`, retired holders included; import nothing that matches |
| Answer a commitment | `intentions commitment accept\|decline <id> [--party <uri>] --json` — only when the person has said so; no policy authorises it |
| Cancel a commitment | `intentions commitment cancel <id> [--reason "<why>"] --json` → the intention it was for loses its placement and may be resolved again |
| What is outstanding | `intentions commitment list [--party <uri>] [--status tentative] --json` |
| Import a calendar event | `intentions commitment import --event - --json` with one parsed occurrence as JSON on stdin → `{outcome, object?, flags, findings?, zone_dropped?}`; one call per occurrence |
| An event is an intention's occasion | `intentions commitment adopt <cmt_id> <int_id> [--replace] --json` — the person's selection, on their word only |

## Calendar holds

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

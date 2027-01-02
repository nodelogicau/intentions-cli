# Changelog

All notable changes to `intentions` are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

## [0.23.1] - 2027-01-02

Re-run `intentions skill install` after upgrading.

### Changed

- **The skill adopts a want once the person takes it on.** With a firm terminus
  no duration or window is needed first, and a reason alone is not a commitment
  ([#40](https://github.com/nodelogicau/intentions-cli/issues/40)).
- **What is done for an intention is added, serving it**, and not written over
  it. For an intention with neither duration nor window that nothing serves,
  the `reason` in `unresolved` now says so; its status is still `incomplete`
  ([#41](https://github.com/nodelogicau/intentions-cli/issues/41)).

## [0.23.0] - 2027-01-02

`unresolved` returns fewer entries, and no file format changes. Re-run
`intentions skill install` after upgrading.

### Changed

- **`unresolved` leaves out an intention that only holds others together**: one
  with neither duration nor window while an unretired intention serves it
  `in-order-to`. It is listed as `incomplete` again when nothing serves it
  ([#37](https://github.com/nodelogicau/intentions-cli/issues/37)).
- **The skill asks what upkeep is for.** "Keep the garden alive" is recorded as
  a desire and not drafted as a terminus before the person answers
  ([#37](https://github.com/nodelogicau/intentions-cli/issues/37)). When they
  say what a want is for, it is linked then, to a draft terminus too
  ([#32](https://github.com/nodelogicau/intentions-cli/issues/32)). The
  **Termini** section `init` writes gives the second question.

### Fixed

- The skill and the `init` stub said that an intention reaching no firm terminus
  is accepted with a warning. That holds only in a 0.1 workspace; from 0.2 it is
  refused.

## [0.22.0] - 2027-01-01

This release writes `intentions/0.3`
([#33](https://github.com/nodelogicau/intentions-cli/issues/33)). A 0.1 or 0.2
workspace works as before until you run `intentions migrate`. Older binaries
refuse a 0.3 workspace, so upgrade every binary that shares one, hosted MCP
servers included, before migrating it. Re-run `intentions skill install` after
upgrading.

### Added

- **Occurrences are computed, not written.** In a 0.3 workspace a recurring
  intention is one file, and its occurrences are worked out when something reads
  them. Each has an address, `<recurring id>@<date>`, that every verb and tool
  taking an intention accepts. The first act on one writes it as an instance and
  returns its id, with `materialised` naming the address.
- **`occurrences`**, as a verb, an MCP tool and `/api/v1/occurrences`: what
  recurring intentions yield over a range, with the instance where there is one.
- **`migrate --prune`** deletes generated instances that say nothing beyond
  their rule. They are listed first. Over MCP it takes an earlier call with
  `check`.
- **Findings:** `misplaced_file`, `duplicate_file`, `id_no_month` and
  `cadence_open_start` are errors, and `occurrence_not_yielded` is info.

### Changed

- **`init` writes `intentions/0.3`, and files are kept by month** at
  `<type>/<YYYY-MM>/<id>.yaml`, the UTC month the id was minted in.
- **`migrate` moves a workspace to 0.3**, from 0.1 in one act, and moves
  misplaced files on a 0.3 workspace. Its result gains `moved`, `pruned`,
  `instances_kept` and `version_controlled`. The MCP tool is now annotated as
  destructive, since it can delete.
- **`generate` is refused in a 0.3 workspace**, and `resolve` and `select` write
  no instances there.
- A recurring intention needs a start date in a 0.3 workspace.

### Fixed

- **A cadence with an interval keeps its rhythm.** `FREQ=WEEKLY;INTERVAL=2` was
  restarted at the day it was asked about, so `generate` could write instances
  in the off weeks as well, and a fortnightly availability could offer the wrong
  week. It now counts from the start of the window, in every format. Instances
  already written in an off week stay; after migrating, `validate` lists them as
  `occurrence_not_yielded`.

### Documentation

- **Claude on the web can firm a terminus over HTTP.** Over a remote connector,
  `intention_firm` shows the form there, and accepting it firms the terminus.
  Desktop and a phone declare the same capability over a remote connector, but
  whether they show the form isn't checked.

## [0.21.0] - 2026-12-11

The agent skill is split in two. A harness that loads skills by description
now reads the calendar material only when an event, a hold or a commitment is
in hand ([#28](https://github.com/nodelogicau/intentions-cli/pull/28)). After
upgrading, re-run `intentions skill install`. A default `skill install --json`
now reports two targets. The workspace format is unchanged, so binaries that
share a workspace need not be upgraded together.

### Added

- **`skill show --skill <name>` and `skill install --skill <name>`** (repeatable
  on install) select one skill of the set. `--dir` writes one skill: the core,
  unless `--skill` names another.

### Changed

- **The agent skill is now a set of two.** `intentions` keeps the loop, setup,
  desires, intentions, termini, availability, resolution and selection.
  The new `intentions-calendar` holds the calendar material: importing
  events as commitments, reading import outcomes, calendar addresses, adopting
  an event as an intention's occasion, zones across the calendar boundary,
  calendar holds, and answering, cancelling and listing commitments. A harness
  that loads skills by description now reads that text only when an event, a
  hold or a commitment is in hand. The core keeps two rules even so: `select`
  with parties writes a commitment with everyone `tentative`, and a commitment
  is accepted, declined or cancelled only on the person's word. It also points
  to `intentions-calendar`. No rule was reworded.
  - `skill install` writes both skills for every preset: one directory per
    skill for `claude`, `copilot` and `agents`, one `.mdc` per skill for
    `cursor`, and both bodies in the one `AGENTS.md` section for `agents-md`.
  - `--check` covers both skills, and the Copilot duplicate-location warning
    names each skill.
  - MCP `instructions` and the `intentions-discipline` prompt carry both
    bodies, core first, so MCP clients get the same discipline as before.
- **BREAKING (JSON):** a default `skill install --json` now produces two
  targets, so `path`, `created` and the other per-target fields are no longer
  repeated at the top level. Read them from `targets`, where each entry gains a
  `skill` field. The top-level copy remains whenever exactly one target
  results (one `--skill` for one preset, or `--dir`).
- **Upgrading:** re-run `intentions skill install` with the same flags as
  before. Until you do, `skill install --check` exits 4 with
  `intentions-calendar` reported `missing`.
- MCP Go SDK v1.7.0 → v1.9.1. No change to tools or results.
  - **`serve --http`:** this stateful server doesn't serve protocol `2026-07-28`. A client that asks for it now gets a JSON-RPC `-32022` error listing the versions the server does support, so it can retry with one. Previously it got a plain-text 400.
  - **Hardening:** caps on JSON nesting, stdio frames and HTTP bodies; fixes for session leaks and deadlocks; idle-stream keep-alive for proxies.

## [0.20.0] - 2026-12-08

A person can firm a terminus without leaving their MCP client: in the
client's own form where it can ask them by elicitation
([#25](https://github.com/nodelogicau/intentions-cli/pull/25)), and in a view
in the conversation in Claude Desktop
([#26](https://github.com/nodelogicau/intentions-cli/pull/26)). Either way
only the person's answer firms it, and the record is the CLI's. The workspace
format is unchanged, so binaries that share a workspace need not be upgraded
together.

### Added

- **A person can firm a terminus from an MCP client that can ask them.** When
  the client declares the elicitation capability, `intention_firm` on a
  tentative terminus puts the question to the person in the client's own
  form, and writes the firm as their act only if they confirm. Until now a
  terminus could be firmed only in the CLI, which left a person with only
  Claude Desktop or claude.ai unable to ground anything.
  - **The model can't answer for them.** The server builds the message from
    the terminus's file (title, description, subject, id, and any `auto_firm`
    or `auto_select` terms), not from the call. The author comes from the
    server's configuration (`--author`, `INTENTIONS_AUTHOR`, `intentions.yaml`),
    never the call's, and with none configured the call is refused before
    asking.
  - **The record is the CLI's.** `stability: firm` with `source: {author}` and
    no harness, model or `firmed_under`, so `validate`, grounding and
    `migrate` need no change. The result adds `confirmed_by: elicitation`.
  - **Nothing is written** when the person declines or cancels, when the
    terminus changed while they were asked, or for a confirmation the server
    never asked for: the request state is signed.
  - **Both protocol generations.** On `2026-07-28` and later the question is an
    input request (multi round-trip requests); older clients get
    `elicitation/create` during the call.
  - **`serve --mcp --no-ask`** turns it off. A client without the
    capability gets the usual refusal, now saying it cannot ask the person and
    naming the CLI command. The format is unchanged.
  - **Clients checked:** Claude Code 2.1.337 shows the form. Claude Desktop
    (local agent mode) declares no elicitation; its users firm termini in a
    view instead (below). claude.ai over HTTP is unchecked.
- **Claude Desktop users can firm a terminus in a view.** Desktop declares no
  elicitation, but it does declare MCP Apps. For such a client over stdio,
  `intention_firm`'s refusal now names `terminus_ask{id}`, which shows the
  person a view in the conversation with the same server-built message and
  **Firm** / **Not now** buttons.
  - **The model can't press them.** The buttons call `terminus_ask_open` and
    `terminus_ask_answer`, which are app-only: the host keeps them from the
    model, and the server lists them only to sessions that can show the view.
  - **The same record and checks** as elicitation: the server's author, no
    harness, a signed state the view alone receives, and nothing written if
    the terminus changed after the view opened. The result adds
    `confirmed_by: view`.
  - **Stdio only.** Over HTTP the tools refuse, because Desktop lets a model
    reach a view's tools on remote connectors. `--no-ask` turns it off.

## [0.19.0] - 2026-12-06

Serves the workspace over HTTP: MCP over Streamable HTTP for hosted clients
that cannot start a local process
([#21](https://github.com/nodelogicau/intentions-cli/pull/21)), and read-only
REST views under `/api/v1/` for clients that need no model
([#24](https://github.com/nodelogicau/intentions-cli/pull/24)). Both are
intentions-cli extensions; the workspace format is unchanged, so binaries that
share a workspace need not be upgraded together. `install.sh` now works with
BusyBox `wget`
([#23](https://github.com/nodelogicau/intentions-cli/pull/23)).

### Added

- **`serve --mcp --http <addr>` serves the workspace over MCP Streamable
  HTTP**, so hosted clients that cannot start a local process (a Cloudflare
  Agent, for one) can reach it. Without `--http`, `serve --mcp` speaks stdio
  as before.
  - **`/mcp`** has the same tools, results and instructions as stdio. Every
    session shares the one workspace and its write lock.
  - **A bearer token** comes from `--http-token-file` or
    `INTENTIONS_HTTP_TOKEN`, never a flag value. A wrong or missing token gets
    401. Without a token the server listens only on loopback, and refuses
    `:port` or any other address with a usage error.
  - **`GET /healthz`** answers without the token, for readiness probes, and
    reveals only the version.
  - **A nameless remote session** gets `source.harness: http`, so a remote
    caller passing an author-only `source` cannot firm a terminus as the
    person. Explicit, `INTENTIONS_HARNESS` and `intentions.yaml` harnesses
    still win, and stdio is unchanged.
  - **SIGTERM or SIGINT** lets calls in flight finish for up to 30 s, then
    exits 0.
- **`serve --api` serves read-only REST views** under `/api/v1/` on the
  `--http` listener, beside `/mcp` or alone, for a client that needs no model
  (an app backend). See [docs/rest.md](docs/rest.md).
  - **Twelve views**: intentions, desires and commitments (list and one by
    id), availability, unresolved, flags, bounds, validation and status. Each
    calls the matching read-only MCP tool in-process, so its body is that
    tool's result.
  - **Shared conventions** with the other memory stores' servers: `GET` and
    `HEAD` only, strict query parameters, `{"error": {"code", "message"}}`
    with the CLI's codes mapped to statuses, a body-hashed `ETag` with 304 on
    `If-None-Match`, and `GET /api/v1/openapi.json`.
  - **The same token** guards `/api/` as `/mcp`, with a JSON 401. Without a
    token, `/api/` answers only a loopback `Host`, against DNS rebinding.
  - `serve` now needs `--mcp` or `--api`, and `--api` needs `--http`. An
    intentions-cli extension, not part of the Intentions Format.

### Changed

- `--reference` and the MCP `reference` parameter on intentions and desires
  are described as an informal pointer to any record outside the workspace,
  as a URI or other string, rather than to a DKF claim, following
  nodelogicau/intentions#44. Behaviour is unchanged: the value was never
  resolved.

### Fixed

- **`install.sh` works with BusyBox `wget`**, as on Alpine. With `wget` alone,
  finding the latest release used `--max-redirect`, which BusyBox lacks, so the
  script failed unless `INTENTIONS_VERSION` was set. The Installer workflow
  now also runs on linux/arm64, and with `wget` alone on Alpine and Debian.

## [0.18.0] - 2026-11-22

Implements four format changes within `intentions/0.2`: split termini
(nodelogicau/intentions `split-terminus`,
[#16](https://github.com/nodelogicau/intentions-cli/issues/16)), time zones on
placements (nodelogicau/intentions#37,
[#15](https://github.com/nodelogicau/intentions-cli/issues/15)), calendar
import and adoption (nodelogicau/intentions#35,
[#14](https://github.com/nodelogicau/intentions-cli/issues/14)) and the
imported-hold warning (nodelogicau/intentions#36,
[#13](https://github.com/nodelogicau/intentions-cli/issues/13)), and titles a
terminus as a practice, not who the person is
([#19](https://github.com/nodelogicau/intentions-cli/issues/19)). **Upgrade
every binary that shares a workspace before splitting a terminus, placing
with a zone, or adopting an import.**

### Added

- **Split a terminus** (#16, format change `split-terminus`,
  nodelogicau/intentions@e90e073). A terminus may be superseded by several
  termini of its subject, recording that one
  self-understanding was refined into several: `intention retire
  --superseded-by` repeats, and `intention_retire` takes `superseded_by` as an
  array. The file carries a block-sequence list sorted by id. One successor
  is still written as an id. The grounding walk tries every successor and
  grounds if any does, so a split with at least one firm successor keeps its
  dependents grounded, and one of drafts only is refused. Validation reports
  a list on anything but a terminus, of fewer than two, or with a repeated
  entry (`superseded_by`), and each entry that dangles or isn't a terminus of
  the subject. At info level, `split_terminus` names each unretired
  intention whose `serves` reaches a split, with re-pointing as the fix, and
  a split's result carries the same findings. `superseded_by` is outside
  every projection, so no version moves.
- **Time zones on placements** (#15, format change `placement-time-zone`,
  nodelogicau/intentions#37). A placement's start may end in one RFC 9557
  suffix naming an IANA zone, `2026-09-15T10:00:00+10:00[Australia/Melbourne]`,
  so the record keeps which zone's clock it was placed on. Only that form is
  admitted: offset suffixes, tags, the `!` flag, more than one suffix, a suffix
  on a calendar day, and a suffix on any other datetime are errors. Files keep
  the start byte for byte. Versions hash the instant in UTC, so no version
  moves.
- **`select` writes the resolver's zone** on the intention, the record and any
  commitment. `commitment adopt` copies the event's zone. `resolve` candidates
  stay plain instants, and nothing back-fills existing placements.
- **`time_zone` on `commitment import`.** A known IANA name is kept as the
  start's suffix with the offset as given; UTC gets none; any other name is
  dropped and reported as `zone_dropped` in the result. A start already
  carrying a suffix must agree. A re-import that only gains a zone is
  `updated` with the version unchanged.
- **Zone warnings.** `zone_offset_mismatch` (the written offset isn't the
  zone's at that instant; re-place with `select <int> --replace`) and
  `zone_unknown`. A `Z` start is never checked.
- **Calendar import through the CLI** (#14, format change
  `import-parties-and-solo-events`, nodelogicau/intentions#35).
  `commitment import --event <file|->`, and `commitment_import` over MCP,
  take one occurrence the harness has parsed (`system`, `uid`, `start`,
  `duration`, and optionally `recurrence_id`, `title`, a URI `location`,
  `transparent`, `organizer`, `attendees`) and write the commitment
  themselves. Parties are mapped by rule: non-participants are dropped; an
  address under the new `calendar.addresses` in `intentions.yaml` becomes
  that subject's URI; `PARTSTAT` and `participationStatus` map to
  `accepted`, `tentative` or `declined`; and the subject is always a party.
  An intention's own hold is recognised and skipped. A re-import updates the
  same commitment, keeping the intention it was adopted for, and a cancelled
  one stays cancelled.
- **Adopting an imported commitment.** `commitment adopt <cmt> <int>
  [--replace]`, and `commitment_adopt`, record the person's selection that an
  imported event (a ticket, a booking) is their intention's occasion. It
  writes a RESOLUTION record with `selector: person`, places the intention at
  the event, and names the intention on the commitment, which stays an
  import. It is refused for an intention with parties or a hold link, one
  whose subject isn't a party, or one another commitment names. `intention
  edit` refuses to give an adopted intention a hold link or parties.
- **New findings.** Errors: `adopted_subject_not_party`,
  `adopted_with_parties`, `adopted_with_hold`, `intention_two_commitments`.
  Warning: `adopted_moved`, with adopting again as the fix. Info:
  `directed_at_no_one` and `calendar_addresses_missing`.

- **A warning for a hold imported before it was recognised** (#13, format
  change `hold-imported-before-recognised`, nodelogicau/intentions#36).
  When an intention, retired or not, and an unretired commitment carry the
  same `external` `system` and `uid`, `validate` warns `hold_imported` on the
  intention, once per commitment. The warning offers two fixes: if the
  commitment is the intention's own hold, imported by an older importer or
  by a merge, run `commitment cancel`. If it is a real event that shares the
  UID, clear the intention's link with `--clear-external`. A write that sets
  such a link is accepted, and the same warning appears under `findings` in
  the CLI and MCP results. The exit status, the import rule, `window-clash`
  and every hash are unchanged.

### Changed

- **A terminus is titled as a practice, not who the person is**
  ([#19](https://github.com/nodelogicau/intentions-cli/issues/19), format
  change `terminus-as-practice`). The generated `intentions.md`'s **Termini**
  section, the agent skill and the messages that describe a terminus now say
  it is titled as something the person chooses to keep doing (*following
  through*), not as an identity (*being someone who follows through*) and
  not as a task; the test is whether the title could ever be done. The
  skill's first question becomes what the person means to keep doing, for
  its own sake. `terminus_fulfilled` now says a practice is never finished.
  Validation still never reads a terminus's wording.
- **A commitment and the intention it fulfils are one occupation.** They
  never `window-clash` each other, whatever the commitment's origin, and the
  person's capacity is spent once only where their times agree. An adopted
  event that has moved now occupies its new time while the intention still
  holds the old one, where before the intention's time stopped counting.
- **A replacing `select` releases an adopted import** (clears its
  `intention`) instead of cancelling the venue's event. A resolution's
  commitment is still cancelled.
- **The `ungrounds` refusal's alternative** now reads: supersede it with one
  or more termini of the subject, at least one of them firm.
- **`--superseded-by` is repeatable** on `intention retire`, `desire retire`
  and `availability retire`. Only a terminus takes more than one, and a
  repeated value is refused rather than collapsed.
- **Upgrade before splitting a terminus.** v0.17.0 and earlier fail to read
  a list-valued `superseded_by`. Upgrade every binary that shares a
  workspace before anyone splits a terminus.
- **Upgrade before zoned placements.** v0.17.0 and earlier report a zoned
  start as `unparseable`. Upgrade every binary that shares a workspace before
  selecting or importing with this release.
- **Upgrade before adopting.** v0.17.0 and earlier report a `window-clash`
  between an adopted commitment and its intention. A hand-written imported
  commitment may get different `parties`, and a new version, on its first
  re-import, lapsing acknowledgements on it as any re-import change does.

## [0.17.0] - 2026-11-03

Implements the calendar hold link within `intentions/0.2`, also admitted
under 0.1 (nodelogicau/intentions#34,
[#12](https://github.com/nodelogicau/intentions-cli/issues/12)). The field is
outside every projection: no version moves and no workspace needs migrating.
**Upgrade every binary that shares a workspace before a harness records
holds.**

### Added

- **A calendar hold link on a placed solo intention** (#12, format change
  `hold-placed-intentions`, nodelogicau/intentions#34). A placed intention
  with no parties may carry `external: {system, uid}`, the busy event a
  harness wrote to the person's calendar for its placement.
  `intention edit --external <system>:<uid>` records it, and
  `--clear-external` drops it. Over MCP, `intention_edit` takes
  `external` and `clear: [external]`. The link is outside the projection
  under both formats, so no version moves, no acknowledgement lapses, and no
  policy is needed: a harness may record a hold on an intention the person
  firmed. A replacing `select` and retirement keep it.
- **Hold rules.** A write is refused, and `validate` reports an error
  (`hold_unplaced`, `hold_with_parties`, `hold_duplicate`), when the link sits
  on an intention with no placement, on one with parties (whose hold belongs
  on its commitment), or on a second intention, retired or not. An edit that
  adds parties to a held intention must clear the link in the same write.
- **Finding a hold.** `intention list --external <uid>
  [--external-system <s>]`, and `external` on `intention_list`, return the
  holder, retired ones included, so an importer can recognise its own hold
  and skip it. The skill gives the harness the whole workflow: the event's
  fixed shape, the lookup before import, moving it on re-selection, and
  releasing it after `abandoned` or `superseded`.
- **Upgrade before a harness records holds.** v0.16.0 and earlier keep the
  field verbatim but neither validate it nor know it marks a hold.

### Fixed

- **The Homebrew cask no longer warns that `postflight` is deprecated.** It
  strips the quarantine attribute with `postflight_steps` instead.

## [0.16.0] - 2026-10-31

Implements two settlements within `intentions/0.2`: grounding through retired
intentions and the guards on retiring a terminus (nodelogicau/intentions#31,
[#11](https://github.com/nodelogicau/intentions-cli/issues/11)), and habit on
recurring intentions (nodelogicau/intentions#30 and #32, SPEC-FEEDBACK item
30, [#10](https://github.com/nodelogicau/intentions-cli/issues/10)). No
existing version moves and no workspace needs migrating. **Upgrade every
binary that shares a workspace before anyone sets `habit`.**

### Added

- **A recurring intention may be held as habit** (#10, format changes
  `habit-needs-no-plan` and `habit-joins-frozen-projection`).
  `intention edit --habit` sets it, as the person's act; a harness is refused
  whatever `--policy` it names, and `--clear-habit` (or `habit: false` over
  MCP) brings the plan back from any source. A habit generates no instances,
  and its unplaced instances are dormant: `resolve` and `select` refuse them,
  `unresolved` omits them, and `intention-inconsistency` does not count them.
  A habit still has to reach a firm terminus. `habit_not_recurring` and
  `habit_format` are new validation errors.
- **Upgrade before you set it.** `habit` joins the `intentions/0.2`
  projection as the format's one named exception to the freeze rule: no
  existing version moves, but a binary from v0.15.0 or earlier reports a
  habit as `stale_version`, fails `index --check`, and keeps generating its
  instances. Upgrade every binary that shares a workspace before anyone sets
  `habit`. In a 0.1 workspace setting it is refused, naming `migrate`.

### Changed

- **Grounding passes through retired intentions** (#11, format change
  `ground-through-retirement`). The walk to a terminus follows
  `superseded_by` at a superseded intention and walks any other retired
  intention through its own `serves`. A superseded terminus grounds through
  its successor, so replacing a reason with a firm terminus keeps what rested
  on it served. A retired terminus grounds nothing, and the `unserved`
  message now names it as retired.
- **Retiring a terminus is guarded**, under 0.1 and 0.2 alike, in
  `intention retire` and `intention_retire`. `fulfilled` is refused;
  `superseded_by` must name a terminus of the subject; a retirement that
  would leave a served intention with no firm terminus is refused, naming
  them and the two ways out (set it tentative, or supersede it with a firm
  terminus); and a harness may retire only a tentative terminus it drafted.
- **New findings.** `abandoned_end` warns on an unretired intention whose
  `in-order-to` or `instance-of` end was abandoned. `terminus_fulfilled` and
  `terminus_successor` are errors. A workspace holding a terminus retired as
  `fulfilled` now fails `validate`.
- The skill says to supersede a changed reason rather than reword it, and to
  set a terminus tentative to withdraw it.

### Fixed

- **MCP results reach the model in clients that read only text.** Every
  successful tool result now repeats its structured content as a JSON text
  block after the summary. Claude Desktop passes the model only text, so it
  saw "6 intentions" and none of the six.
- **`make bundle` no longer ships a stale macOS binary.** The local universal
  binary is built in the bundle's staging directory instead of `dist/`, where
  later runs picked up whatever was left there.
- **`workspace_status` says where the details are.** Its description now tells
  the model to call `check` for the flags and `validate` for the problems it
  only counts. Claude Desktop had reported "2 flags" and stopped there.

## [0.15.0] - 2026-09-23

Implements `intentions/0.2` (nodelogicau/intentions 60796e8, change
`format-version-0-2`, settling SPEC-FEEDBACK item 29) as
[#9](https://github.com/nodelogicau/intentions-cli/issues/9). **Nothing
happens to an existing workspace until its owner runs `intentions migrate`.**

### Changed

- **New workspaces are `intentions/0.2`; 0.1 is read as it is.** Every object
  is read, projected and written under the format its workspace names. A 0.1
  workspace keeps its spellings, its versions and its rules until migrated,
  and re-saving any of its files changes nothing. A workspace naming a format
  this binary does not read is refused, naming both versions. `version`
  prints what the binary writes and reads.
- **The four 0.2 breaks.** Availability's `duration` is `capacity` and
  `conditional` is `activities` (`--capacity`, `--activities`; the old flags
  stay as hidden aliases; the MCP keys are the new names only). A
  commitment's `origin` is `resolution` or `import` with a sibling
  `resolution` field, both projected. An intention that reaches no firm
  terminus is a validation error under 0.2, and a write that would leave one
  unserved is refused; under 0.1 both stay warnings.
- **Timestamp is the time of the last write.** Every verb that rewrites an
  object file sets its `timestamp` to the act's time (`--timestamp` where
  offered, else now): the edits, `firm`, the retirements, `renew`,
  `supersede`, `select`'s placement write, cancel's freeing write, the
  commitment answers and `acknowledge`. Records keep the time of the act.
  Versions are unaffected.
- **The skill** uses the 0.2 names, states the person's act (absence of
  `firmed_under` on an object, `selector: person` on a record), and says how
  a workspace migrates: `--check` first, walk up, then the person runs it.

### Added

- **`migrate [--check]`, a verb and a tool.** Moves a 0.1 workspace to 0.2 as
  the person's act. Refused while any intention is unserved, naming them.
  Otherwise rewrites each commitment's `origin` shape and the availability
  names, recomputes every version, rewrites `counterpart_version` on every
  acknowledgement whose counterpart changed only by the migration so nothing
  lapses, rebuilds the index, and rewrites `format` last. Nothing a person
  wrote moves. `--check` reports and writes nothing; a 0.2 workspace is a
  no-op. The reference tool set is thirty-two.
- **`parties` on a desire**, bare URIs kept as a hint and carried onto the
  intention on adoption (`--party`, `parties` over MCP).

## [0.14.0] - 2026-09-23

Implements DESIRE, the fourth object type the specification added in
`add-desire` and `adoption-makes-a-plan`
([#7](https://github.com/nodelogicau/intentions-cli/issues/7); SPEC-FEEDBACK
item 28 for the adoption refusal).

### Added

- **Desires: the inbox.** A want the person expressed and has not committed
  to, stored in `desires/` with a `des_` id: `subject`, `title`,
  `description`, `activity` and `location` as hints, `serves` admitting only
  `for-the-sake-of` to a terminus of the subject that may still be a draft,
  `reference`, `source`, `timestamp`, `retired`. It carries none of an
  intention's temporal or deontic fields, and a file that does is a
  validation error naming the field. Nothing resolves, checks, lists as
  unresolved, or grounds a desire; two may conflict freely. Projection:
  `subject`, `serves`, `retired.kind`.
- **Six verbs and six tools.** `desire add | edit | adopt | retire | show |
  list` and `desire_add`, `desire_edit`, `desire_adopt`, `desire_retire`,
  `desire_show`, `desire_list`; the reference tool set is thirty-one.
- **Adoption.** `desire adopt` writes a tentative intention carrying the
  desire's subject, title, description, serves, reference, activity and
  location plus the supplied duration and window, then retires the desire as
  `adopted` with `adopted_as` naming it. The intention is the record. Refused
  when the desire is retired, and when the result would be a terminus, that
  is no terminus served and neither a duration nor a window, naming what is
  missing: a why or a when. The result carries both objects and the
  intention's `findings`.
- **Retirement.** Desire kinds `abandoned`, `superseded` (naming a desire)
  and `adopted`, the last written only by adoption; `retire --kind adopted`
  is refused on every type. `adopted_as` sits in the retired block after
  `superseded_by` and validation checks it names an intention.
- **`init` creates `desires/`**; the index carries `type: desire`; the skill
  gains an inbox section and reads it each session.

## [0.13.0] - 2026-09-23

Aligns with the upstream settlement of SPEC-FEEDBACK item 27 (spec commit
`16e178e`, change `policies-authorise-when-firm`), raised from implementing
item 26 and implemented here as
[#6](https://github.com/nodelogicau/intentions-cli/issues/6).

### Changed

- **A policy authorises nothing until it is firm.** A terminus is inert
  until firm in both roles: it grounds nothing (0.12.0) and now authorises
  nothing. `intention firm --policy` and `select --policy`, in the CLI and
  over MCP, refuse a tentative policy whatever its condition, naming the
  draft and the command the person runs to firm it. This closes the loophole
  0.12.0 left open, where a harness could draft a policy and use it in the
  same session.
- **Withdrawing a policy withdraws what rested on it.** Setting a firm
  policy tentative suspends it and retiring it ends it. `validate` reports
  an error on every intention whose `firmed_under` names a withdrawn policy,
  with the two ways out: re-firm by the person's own act, or set the
  intention tentative. A resolution record whose `selector` names a policy
  since withdrawn is a warning (`selector_withdrawn`), not an error, because
  the record is history and the placement stands; a retired selector was an
  error before and is a warning now.
- **The skill says so** where it describes firming and selecting under a
  policy.

## [0.12.0] - 2026-09-22

Aligns with the upstream settlement of SPEC-FEEDBACK item 26 (spec commit
`72d7f9f`, change `ground-every-intention`), raised from this repository and
implemented here as [#5](https://github.com/nodelogicau/intentions-cli/issues/5).

### Changed

- **Every intention reaches a terminus.** An intention that is not a
  terminus reaches a firm terminus of its own subject through `serves`, by
  any path of `in-order-to`, `for-the-sake-of` and `instance-of`;
  reachability is the test, so a chain ending on a scheduled intention or a
  tentative terminus is unserved all the way down, and an instance reaches
  through its recurring intention. `validate` reports an unserved intention
  at warning level (`unserved`) naming the fix, and `intention add`, `edit`
  and `firm`, with their MCP tools, accept a write that leaves one unserved
  and carry the same finding under `findings` in the result. Every workspace
  written before this rule warns on every intention; exit codes do not
  change, and the next file-breaking revision refuses.
- **A terminus is the person's word.** A tentative terminus is reported at
  info level as a draft (`draft_terminus`) and grounds nothing. `intention
  firm` on a terminus refuses any `--policy` and any source carrying a
  harness, in the CLI and over MCP, so only the person's own act firms one;
  `firmed_under` on a terminus is a validation error. A harness may still
  draft a terminus tentative.
- **The skill asks rather than invents.** A new section walks a workspace up
  to its termini one intention at a time; the loop opens with who the person
  is trying to be when no firm terminus exists; the `init` conventions stub
  says a terminus grounds nothing until the person firms it.

### Fixed

- **A firming act writes its own source.** `intention firm`, and `add` or
  `edit` setting firm, left the file's `source` as the drafter's, so a
  person could never firm what a harness had drafted: validation read the
  drafter's harness and demanded a policy. The act that sets firm now writes
  its source, which is what the harness boundary was always about.

## [0.11.1] - 2026-09-20

Follows the upstream Reference Tool Set (spec commit `8dd6f6e`) and the
`place-early-firm-late` change (`384aad0`), closing the three issues raised
while verifying the set against this binary.

### Changed

- **`init` writes the terminus convention, and the skill states it**
  ([#2](https://github.com/nodelogicau/intentions-cli/issues/2)). The
  generated `intentions.md` gains a **Termini** heading saying a terminus is
  titled as who the person is, not what they do, as the specification's
  `intentions.md` section recommends (spec change `place-early-firm-late`).
  The agent skill's "Say what it is for" bullet states the same convention
  and asks for an intention's chain before drafting it, and the loop now says
  to place early and firm late: resolve and offer candidates as soon as
  duration and window are known, and treat `unresolved` as the inventory to
  shrink each session.

- **The tool names are the format's Reference Tool Set**
  ([#3](https://github.com/nodelogicau/intentions-cli/issues/3)). The server's
  `instructions` and `docs/mcp.md` said the Intentions Format names no tools.
  Since spec commit `8dd6f6e` it carries a Reference Tool Set naming exactly
  the twenty-five tools this binary exposes, so both now say so and point at
  that section. Nothing about the tools themselves changes.

### Fixed

- **Tool schemas declare the parameters their verbs require**
  ([#4](https://github.com/nodelogicau/intentions-cli/issues/4)). `tools/list`
  reported no `required` for `intention_add` and `availability_add`, though
  the verbs refuse an add without `title`, and without `subject`, `duration`
  and `window`. Both now declare them, matching the specification's Reference
  Tool Set; the other twenty-three tools already did. A call missing one is
  rejected against the schema before it reaches the verb, with a text result
  naming the missing property rather than a `usage` error.

## [0.11.0] - 2026-09-08

Aligns with the upstream settlement of SPEC-FEEDBACK item 25 (spec commit
`234c67c`), which came from the first harness feedback
([#1](https://github.com/nodelogicau/intentions-cli/issues/1)).

### Changed

- **A party the workspace does not track is unconstrained.** A workspace
  tracks a party exactly when it holds at least one availability whose
  subject is that party, counting retired and expired records. An untracked
  party contributes no supply constraint and is no longer reported as having
  none, so an intention naming someone at another organisation resolves
  against the subject's own supply instead of never resolving at all. A
  tracked party whose availability does not fit still yields no candidates,
  because that is their own answer. The subject is never unconstrained,
  whatever their records.
- **An untracked party's placements still constrain.** The workspace knows
  nothing of an external party's capacity but knows what it has already asked
  of them, so a second meeting with the same person at the same hour is
  displacement rather than nothing.

### Added

- `presumed` on the RESOLUTION record and on the `resolve` result: the sorted
  URIs of parties that contributed no supply because the workspace does not
  track them, so a reader sees whose time the placement assumes without
  evidence. Written after `supply` and outside the projection, so no version
  moves and older readers ignore it.

### Notes

- The skill's rule that an intention naming someone outside the workspace has
  no candidates until their availability is recorded is reversed, and now
  states the consequence upstream made explicit: declaring your first
  availability makes you strictly harder to schedule with than declaring
  none.

## [0.10.0] - 2026-09-07

Makes the four additions upstream attached to the resolution settlements in
spec commit `e5c5753`, which this implementation had not followed.

### Changed

- **One planning horizon.** `resolver.horizon` is the horizon for resolution
  and for instance generation, so the two cannot drift. `generation.horizon`
  is no longer written or read; an existing one loads, is ignored, and
  `validate` reports it at info level. `init` takes `--horizon`;
  `--generation-horizon` is gone.
- **A ranged duration is honoured.** When the nominal yields no candidate,
  resolution now tries successively shorter lengths on the same grid down to
  `min` and offers the longest that yields any. Each candidate carries the
  duration offered, and selecting one places that rather than the nominal.
  Previously only the nominal was tried, which made a declared range
  decoration.
- **Personal availability is judged by whose plan it serves, not by the
  resolver's scope.** A `personal` availability is supply when its subject is
  the intention's subject or one of its parties, whatever `resolver.scope`
  says; wider scopes still follow the lattice with `resolver.scope` as the
  ceiling. Supply was already looked up per particular, so no availability
  was ever readable as another person's capacity; what this fixes is
  `--scope organisation` or `public` excluding the subject's own personal
  availability, which left a legitimate resolution with no supply at all.
- **Replacement carries the commitment.** `select --replace` on a placement a
  live commitment rests on now cancels that commitment, with the new
  resolution's id as its reason, and writes a fresh one with every party at
  `tentative`. A placement its parties accepted cannot move under them
  without their act. The retired file still records who had accepted, and the
  result names both commitments.

No file format change and no projection change.

## [0.9.1] - 2026-09-07

Guidance only, from the first report of an agent harness driving this CLI
against a real workspace ([#1](https://github.com/nodelogicau/intentions-cli/issues/1)).
No behaviour changes.

### Changed

- The skill no longer tells the agent to generate instances ahead of time. It
  said so in three places, which is why creating a recurring intention was
  followed by a workspace full of instances nobody asked for. Resolution
  already materialises what its own range needs; `generate` is now described
  as something to reach for when the person asks to plan a named period,
  narrowed with `--horizon` and `--recurring`.
- A new rule: no supply is an answer to report, not an obstacle to write
  around. Never create availability so that a resolution succeeds, and never
  widen a window, drop an activity or extend a horizon to force a fit.
- A new rule for parties: an intention naming someone outside the workspace
  has no candidates until that person's availability is recorded, which for an
  external party it never will be. Say so and ask; do not invent capacity for
  other people, whose time is not the person's to declare.
- The availability rule now names the real failure, and says one availability
  per intention is a sign of fabrication.

### Notes

- SPEC-FEEDBACK item 25 asks upstream what resolution should do about a party
  whose availability the workspace does not track, which is the structural
  cause of the invented records.
- The SPEC-FEEDBACK index now records that items 14, 17, 20 and 22 were
  settled upstream with additions this implementation does not yet make.

## [0.9.0] - 2026-09-07

Aligns with the upstream settlement of SPEC-FEEDBACK item 24 (spec commit
`2b14e6b`), which went the other way from what 0.8.0 guessed.

### Changed

- **Occupancy is per party.** A commitment occupies a particular's time,
  consuming their capacity and standing to be displaced, exactly where that
  party's own entry is `tentative` or `accepted`. One party's decline changes
  nothing for the others, whose commitment still stands.
- **Capacity follows suit, with one exception.** Where a commitment fulfils an
  intention, that intention's placement consumes the subject's capacity
  whatever their party entry says, and the two still count once. A subject who
  declines their own arrangement frees nothing while the placement stands;
  only `cancel` frees it.
- **The ranking rungs read the resolving subject's own entry**, never another
  party's. A commitment that does not occupy the subject, whether declined or
  transparent, is not listed in `displaces` and does not raise a rank.

### Added

- A seventh flag kind, `party-declined`, reported when a commitment has a
  party at `declined` while the intention it fulfils is still placed. It is
  raised on both objects, each naming the other, with the detail naming the
  declining party and whether they are the subject. An imported commitment
  names no intention and never raises it. The flag decides nothing: the
  person cancels, re-resolves, or acknowledges and goes ahead without them.

No file format change: every existing file is still valid and its version
unchanged.

## [0.8.0] - 2026-09-07

The interpersonal object gets its acts. `select` has written commitments since
0.4.0; now a person can answer one.

### Added

- `commitment accept|decline <id> [--party <uri>]`: set one party's status.
  The party defaults to `defaults.subject`. No policy authorises either act
  and nothing infers one: a party's status is a fact about their will, so the
  verb records what the person said, as `acknowledge` does. Setting a status
  the party already holds is refused rather than written.
- `commitment cancel <id> [--reason]`: append the terminal `cancelled`
  retirement, the only kind a commitment admits, and clear the placement of
  the intention it fulfils in the same act. That intention keeps its window,
  duration and stability, is not retired, and returns to `unresolved`. The
  resolution record is left as history.
- `commitment show <id>` and `commitment list [--party] [--status]
  [--intention] [--cancelled]`.
- Five MCP tools mirroring them, taking the surface to twenty-five.
- SPEC-FEEDBACK item 24: the format does not say what a declined party means
  for occupancy, or whether the intention behind it should be freed.

## [0.7.0] - 2026-09-06

### Added

- `workspace pointer [workspace-dir] [--at <dir>] [--force]`: write a
  `.intentions` pointer so a directory and everything below it resolves to an
  existing workspace. The target is relative when the workspace lies inside
  the pointer's directory and absolute otherwise, which the result reports.
- `init [dir] --pointer`: write `./.intentions` naming the new workspace.

### Changed

- `store.WritePointer` is idempotent on an identical pointer and refuses one
  naming a different workspace with exit code 1, rather than silently
  redirecting every verb run in that tree.

## [0.6.0] - 2026-09-06

### Added

- `unresolved [--subject <uri>]`: every active intention still without a
  placement and what stands in its way, from a dry resolution that writes
  nothing: `ready` (candidate count, best rank), `blocked` (on a relational
  target with no placement), `no_candidates` (the resolver's reason),
  `incomplete` (duration or window missing), `unresolvable` (a serves
  cycle). Termini and recurring parents are not listed; their instances are.
  Soonest deadline first.
- `unresolved` MCP tool with the same result; the skill's loop runs it after
  listing.

## [0.5.0] - 2026-09-06

The same operations over the Model Context Protocol, for harnesses without a
shell.

### Added

- `serve --mcp`: an MCP server over stdio bound to one workspace, with one
  tool per verb (`intention_*`, `availability_*`, `generate`, `resolve`,
  `select`, `check`, `acknowledge`, `bounds`, `validate`,
  `workspace_status`). Results equal the verbs' `--json` output; errors carry
  the CLI's codes; writes are serialised. Inputs are typed: a window is
  `{calendar, clock, relative}`, a duration a string or `{nominal, min, max}`,
  `serves` a list of `{id, role}`.
- The server's `initialize` instructions carry the agent skill and the
  workspace's `intentions.md` (to 16 KiB); the same text is the prompt
  `intentions-discipline`, and `intentions.md` is a `file://` resource.
- Attribution over MCP: the call, then `serve --author/--harness/--model`,
  then `INTENTIONS_*`, then `intentions.yaml`, then the client's name as the
  harness. An unsubstituted `${…}` placeholder counts as absent.
- Claude Desktop extension bundle (`intentions-<version>.mcpb`, macOS
  universal and Windows x64) on every release; `make bundle` locally.
- `internal/render`: the JSON result shapes shared by both front-ends.
- `docs/mcp.md`: skill-versus-server guidance, client configurations, the
  tool table.
- SPEC-FEEDBACK item 23: the format names no tool set; this implementation's
  is proposed as a reference.

## [0.4.0] - 2026-09-06

The format starts computing. Nine rules the draft did not state are recorded
as SPEC-FEEDBACK items 14 to 22.

### Added

- `generate`: instances of recurring intentions over a horizon, idempotent on
  `(recurring, occurrence)`; a retired instance is not regenerated.
- `resolve <id>`: ranked candidate placements against the availability of the
  subject and every party, on a `resolver.step` grid, within capacity, ranked
  by reconsideration cost then preference. Writes only the instances it
  generates over its range. Reports blocked targets and missing supply.
- `select <id>`: the recorded act. `--candidate N` for a person, `--policy`
  for a harness under `auto_select` with a rank-1 candidate. Writes the
  RESOLUTION record (with an implementation-added `supply` list), the
  placement, and a COMMITMENT with every party tentative when there are
  parties. `--replace` re-resolves a placed intention.
- `check`: the consistency check with its six flag kinds, suppression by
  acknowledgement, and `--fail-on-flags`.
- `acknowledge <id>`: appends an acknowledgement carrying the counterpart's
  current version.
- `intention show` carries the object's flags; `list` gains `--placed`,
  `--unplaced`, `--instances-of`. Writes run the check for what they touched.
- `validate` errors for a placement outside its window, an instance outside
  its recurring intention's window, and a resolution `selector` that is not a
  policy.
- Optional `resolver.step`, `resolver.horizon`, `resolver.scope`; `init`
  writes the first two.

## [0.3.0] - 2026-09-06

### Added

- `intentions skill show|install`: the agent-facing skill is embedded in the
  binary, stamped with its version, and installed for Claude Code, GitHub
  Copilot, the vendor-neutral `.agents/skills` location, Cursor, or as a
  bounded section of `AGENTS.md`. `install --check` verifies without writing
  and exits 4 on drift; CI runs it against the committed copy. A file the tool
  did not write is never overwritten without `--force`.
- `install.sh`, a checksum-verified installer for Linux and macOS, with a CI
  matrix that installs `latest` and a pinned release on both and refuses a
  tampered checksum. (Shipped on `main` after 0.2.1.)
- A Homebrew cask in `nodelogicau/homebrew-tap`: `brew install nodelogicau/tap/intentions`. (0.2.1.)

## [0.2.0] - 2026-09-06

Aligns the CLI with the thirteen resolutions the draft made in
[nodelogicau/intentions@b3bb420](https://github.com/nodelogicau/intentions/commit/b3bb420),
recorded item by item in [SPEC-FEEDBACK.md](SPEC-FEEDBACK.md).

### Changed

- **BREAKING:** `version` is now required and written immediately after `id`
  on every object and resolution record. Files written by 0.1.0 carry it last;
  they still read and validate, and are re-emitted canonically on their next
  edit. A file with no `version` is a validation warning.
- **BREAKING:** `resolver.week_start` is removed. Weeks are ISO weeks, Monday
  to Sunday, in every context. `init` and `bounds` lose `--week-start`; a stale
  key in `intentions.yaml` is ignored and reported at info level.
- **BREAKING:** `intention list --standing` is now `--recurring`. An intention
  with a cadence is a recurring intention; "standing" no longer names it.
- A harness that sets `firm` under a policy now writes `firmed_under` naming
  that policy, after `stability` and outside the projection. A person's own
  firming leaves it absent and clears any previous value.
- `--policy` accepts only a terminus of the subject carrying `auto_firm`: an
  intention with no window, no duration and no serves entries. A scheduled
  intention cannot authorise a firming.
- `auto_select` and `auto_firm` are admitted on termini only; a condition on
  any other intention is refused at write and an error in `validate`.
- A cadence on an intention or an availability now requires a window with a
  calendar anchor to expand within; refused at write, an error in `validate`.
- EDTF hemisphere-specific season codes `25` to `28` (Northern) and `29` to
  `32` (Southern) are admitted alongside the neutral `21` to `24`, which still
  resolve through `resolver.hemisphere`.
- `transparent: false` is omitted on write, as the general rule that a boolean
  equal to its documented default is not written.
- `validate` now reports as errors: a firm intention whose source carries a
  harness and which has no `firmed_under`; `firmed_under` naming anything but
  an active policy of the subject; `firmed_under` on a tentative intention; a
  condition on a non-terminus; a cadence without a calendar anchor. The 0.1.0
  warning for a harness-firmed intention is superseded by the first of these.

### Unchanged

- The scheduling projection and its hashing. Every golden vector recorded by
  0.1.0 still passes: none of the resolutions touched a projection field set,
  and the normalisation rules the spec now states are the ones 0.1.0 implemented.

## [0.1.0] - 2026-09-06

Initial release: the foundation of the reference implementation. Workspace
init and discovery, the object model with canonical field order, projection
versioning, the temporal engine, intention and availability verbs, `validate`,
`index`, `show`, `bounds`. Stops before resolution, consistency, commitments
and calendar import. Raised the thirteen SPEC-FEEDBACK items.

[Unreleased]: https://github.com/nodelogicau/intentions-cli/compare/v0.23.1...HEAD
[0.23.1]: https://github.com/nodelogicau/intentions-cli/compare/v0.23.0...v0.23.1
[0.23.0]: https://github.com/nodelogicau/intentions-cli/compare/v0.22.0...v0.23.0
[0.22.0]: https://github.com/nodelogicau/intentions-cli/compare/v0.21.0...v0.22.0
[0.21.0]: https://github.com/nodelogicau/intentions-cli/compare/v0.20.0...v0.21.0
[0.20.0]: https://github.com/nodelogicau/intentions-cli/compare/v0.19.0...v0.20.0
[0.19.0]: https://github.com/nodelogicau/intentions-cli/compare/v0.18.0...v0.19.0
[0.18.0]: https://github.com/nodelogicau/intentions-cli/compare/v0.17.0...v0.18.0
[0.17.0]: https://github.com/nodelogicau/intentions-cli/compare/v0.16.0...v0.17.0
[0.16.0]: https://github.com/nodelogicau/intentions-cli/compare/v0.15.0...v0.16.0
[0.15.0]: https://github.com/nodelogicau/intentions-cli/compare/v0.14.0...v0.15.0
[0.14.0]: https://github.com/nodelogicau/intentions-cli/compare/v0.13.0...v0.14.0
[0.13.0]: https://github.com/nodelogicau/intentions-cli/compare/v0.12.0...v0.13.0
[0.12.0]: https://github.com/nodelogicau/intentions-cli/compare/v0.11.1...v0.12.0
[0.11.1]: https://github.com/nodelogicau/intentions-cli/compare/v0.11.0...v0.11.1
[0.11.0]: https://github.com/nodelogicau/intentions-cli/compare/v0.10.0...v0.11.0
[0.10.0]: https://github.com/nodelogicau/intentions-cli/compare/v0.9.1...v0.10.0
[0.9.1]: https://github.com/nodelogicau/intentions-cli/compare/v0.9.0...v0.9.1
[0.9.0]: https://github.com/nodelogicau/intentions-cli/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/nodelogicau/intentions-cli/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/nodelogicau/intentions-cli/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/nodelogicau/intentions-cli/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/nodelogicau/intentions-cli/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/nodelogicau/intentions-cli/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/nodelogicau/intentions-cli/compare/v0.2.1...v0.3.0
[0.2.0]: https://github.com/nodelogicau/intentions-cli/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/nodelogicau/intentions-cli/releases/tag/v0.1.0

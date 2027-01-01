# Feedback on the Intentions Format draft from the `intentions` reference implementation

The [Intentions Format](https://github.com/nodelogicau/intentions) README says
that no implementation exists yet and that the first will shape the text as the
DKF reference implementation shaped its specification. This file is that
record: the points where implementing the draft forced a decision the text did
not make, what this implementation decided, and how each was resolved upstream
once it was. "We" below means this implementation as it was when the item was
raised.

Items 1 to 13 were raised on 2026-09-06 from the `bootstrap-intentions-cli`
change (v0.1.0), which implements the object model, the temporal engine,
validation and the index and stops before resolution. **All thirteen were
settled the same day** in
[nodelogicau/intentions@b3bb420](https://github.com/nodelogicau/intentions/commit/b3bb420)
(the `settle-first-reader-feedback` change); the resolution is recorded under
each item. Nine were adopted as proposed; bold entries are where the draft
decided differently and v0.2.0 changed to follow it.

Items 14 to 22 were raised on 2026-09-06 from the `add-resolution` change
(v0.4.0), which implements generation, resolution, selection, the consistency
check and acknowledgement. Each is a rule the text did not state and the
implementation had to invent; "we decided" is what v0.4.0 does. **All nine
were settled** in
[nodelogicau/intentions@e5c5753](https://github.com/nodelogicau/intentions/commit/e5c5753):
five as proposed and four with an addition. The four are 14 (one
`resolver.horizon` for both resolution and generation, `generation.horizon`
ignored and reported at info level), 17 (a ranged duration tries successively
shorter durations down to `min` and offers the longest that yields anything),
20 (personal availability is visible only when its subject is the intention's
subject or one of its parties), and 22 (`select --replace` cancels a live
commitment on the old placement and writes a fresh one with every party
tentative). They went unimplemented until the first harness feedback surfaced
them, and v0.10.0 makes all four.

Items 23 onwards were raised one at a time as later changes met them: 23 from
the MCP server, 24 from commitments, 25 from the first report of an agent
harness driving this CLI against a real workspace
([intentions-cli#1](https://github.com/nodelogicau/intentions-cli/issues/1)),
26 from writing the terminus convention into the skill and finding the
format gave it nothing to stand on, 27 from implementing 26 and finding
the same object inert as a ground and live as an authorisation, 28 from
reading the DESIRE text against the terminus definition before implementing
it, 29 from reading a field refinement against the text's own rule on
projections, 30 from reviewing the habit change against that rule as
item 29 settled it, and 31 from implementing the calendar hold link.

| # | Topic | Status |
|---|---|---|
| 1 | Duration normalisation in the projection | adopted, [#1](https://github.com/nodelogicau/intentions/issues/1) |
| 2 | Set-valued list ordering in the projection | adopted, [#2](https://github.com/nodelogicau/intentions/issues/2) |
| 3 | Position of the cached `version` in canonical order | adopted, [#3](https://github.com/nodelogicau/intentions/issues/3) |
| 4 | The seed an RRULE cadence expands from | adopted, [#4](https://github.com/nodelogicau/intentions/issues/4) |
| 5 | Week granules under a non-Monday `week_start` | **decided differently**, [#5](https://github.com/nodelogicau/intentions/issues/5) |
| 6 | Season codes need a hemisphere | **decided differently**, [#6](https://github.com/nodelogicau/intentions/issues/6) |
| 7 | Explicit `transparent: false` in the projection | adopted, [#7](https://github.com/nodelogicau/intentions/issues/7) |
| 8 | Where a policy-authorised firming is recorded | **decided differently**, [#8](https://github.com/nodelogicau/intentions/issues/8) |
| 9 | "Standing intention" names two things | **decided differently**, [#9](https://github.com/nodelogicau/intentions/issues/9) |
| 10 | Deictic vocabulary a writer accepts | adopted, [#10](https://github.com/nodelogicau/intentions/issues/10) |
| 11 | `validate` cannot tell a policy-authorised harness firming from an unauthorised one | adopted, [#11](https://github.com/nodelogicau/intentions/issues/11) |
| 12 | The canonical form of a zero duration | adopted, [#12](https://github.com/nodelogicau/intentions/issues/12) |
| 13 | The example objects disagree on list style | adopted, [#13](https://github.com/nodelogicau/intentions/issues/13) |
| 14 | Resolution needs a bounded range: horizon and now | settled with an addition, adopted in v0.10.0, [#14](https://github.com/nodelogicau/intentions/issues/14) |
| 15 | Capacity depletes per occasion | adopted, [#15](https://github.com/nodelogicau/intentions/issues/15) |
| 16 | What a placement rests on is recomputed; propose `supply` on the record | adopted, [#16](https://github.com/nodelogicau/intentions/issues/16) |
| 17 | Candidate enumeration on a step grid | settled with an addition, adopted in v0.10.0, [#17](https://github.com/nodelogicau/intentions/issues/17) |
| 18 | Relational anchor bounds per relation | adopted, [#18](https://github.com/nodelogicau/intentions/issues/18) |
| 19 | `intention-inconsistency` is pairwise | adopted, [#19](https://github.com/nodelogicau/intentions/issues/19) |
| 20 | The resolver's scope comes from `resolver.scope` | settled with an addition, adopted in v0.10.0, [#20](https://github.com/nodelogicau/intentions/issues/20) |
| 21 | Instances copy `location` and the recurring intention's clock | adopted, [#21](https://github.com/nodelogicau/intentions/issues/21) |
| 22 | Re-resolving a placed intention | settled with an addition, adopted in v0.10.0, [#22](https://github.com/nodelogicau/intentions/issues/22) |
| 23 | A reference tool set for harnesses | adopted with refinements, aligned in v0.11.1, [#23](https://github.com/nodelogicau/intentions/issues/23) |
| 24 | What a declined party means | **decided differently**, [#24](https://github.com/nodelogicau/intentions/issues/24) |
| 25 | A party the workspace does not track | adopted with refinements, [#25](https://github.com/nodelogicau/intentions/issues/25) |
| 26 | Every intention reaches a terminus | adopted with refinements, implemented in v0.12.0, [#26](https://github.com/nodelogicau/intentions/issues/26) |
| 27 | A policy authorises nothing until it is firm | adopted with refinements, implemented in v0.13.0, [#27](https://github.com/nodelogicau/intentions/issues/27) |
| 28 | Adopting a bare desire creates a terminus | adopted with additions, [#28](https://github.com/nodelogicau/intentions/issues/28) |
| 29 | The origin change alters the commitment projection under intentions/0.1 | adopted with refinements, implemented in v0.15.0, [#29](https://github.com/nodelogicau/intentions/issues/29) |
| 30 | `habit` joins a 0.2 projection files already carry | adopted, option (a), implemented in v0.16.0, [#32](https://github.com/nodelogicau/intentions/issues/32) |
| 31 | A hold imported before it was recognised | open, [#36](https://github.com/nodelogicau/intentions/issues/36) |
| 32 | Re-importing an occurrence, and replacing an adopted placement | open, [#52](https://github.com/nodelogicau/intentions/issues/52) |
| 33 | Pruning an untouched instance that has a retired twin | open, [#53](https://github.com/nodelogicau/intentions/issues/53) |

---

## 1. Duration normalisation in the projection ([#1](https://github.com/nodelogicau/intentions/issues/1))

**The draft says:** projection values are normalised with "ISO 8601 durations
with no zero components", and the scenario *Normalisation before hashing*
requires `PT1H` and `PT60M` to hash identically.

**The problem:** dropping zero components does not make `PT1H` and `PT60M`
agree. Some conversion rule is needed, and the obvious one (total seconds)
would also make `P1D` and `PT24H` agree, which is wrong on a day with a
timezone transition.

**We decided:** drop zero components; fold weeks into days (`P1W` becomes
`P7D`, since a week is exactly seven days); re-express the time part from total
seconds as hours, minutes and seconds (`PT90M` becomes `PT1H30M`, `PT60M`
becomes `PT1H`); never convert between the date part and the time part, so
`P1D` and `PT24H` stay distinct, and never convert months or years.

**Proposed text:** state these rules in the Versioning section.

**Resolution (b3bb420):** Settled as proposed: zero components dropped, weeks folded into days, the time part re-expressed from total seconds as hours, minutes and seconds, no conversion between the date and time parts, months and years untouched. Stated as a list under Versioning.

## 2. Set-valued list ordering in the projection ([#2](https://github.com/nodelogicau/intentions/issues/2))

**The draft says:** "reference lists sorted by id".

**The problem:** `location`, `conditional`, `parties` on an intention, and
`displaced` are sets too. Two writers that order them differently would hash
differently for identical state.

**We decided:** sort every set-valued list in the projection: references by id
then role, commitment parties by uri, strings lexically. The on-disk writer
sorts them too, so files are byte-identical across writers.

**Proposed text:** "set-valued lists sorted" in place of "reference lists
sorted by id", naming the lists.

**Resolution (b3bb420):** Settled as proposed. Every set-valued list is sorted and the lists are named: references by id then role, commitment parties by uri, and location, conditional, intention parties and displaced lexically. The on-disk writer sorts them too.

## 3. Position of the cached `version` in canonical order ([#3](https://github.com/nodelogicau/intentions/issues/3))

**The draft says:** "A tool may cache the version in the file under `version`;
the computed value is authoritative", and "fields an implementation adds beyond
this specification are written after all specified fields".

**The problem:** `version` is mentioned by the specification but absent from
every canonical field list, so by the letter it goes last, after `retired`.
Two writers that both cache it and place it differently are not byte-identical.

**We decided:** always write it, because a diff then shows whether an edit
changed the projection, which is what acknowledgement lapse hinges on; and
place it last, per the letter.

**Proposed text:** give `version` a canonical position. We suggest immediately
after `id`, where a reviewer reading a diff sees it first.

**Resolution (b3bb420):** Settled: `version` is now always written, immediately after `id`, on every object and on RESOLUTION records, as suggested. Optional caching defeated byte-identical files, and the second line of a diff is where a reviewer looks. v0.2.0 writes it second; a missing `version` is a validation warning.

## 4. The seed an RRULE cadence expands from ([#4](https://github.com/nodelogicau/intentions/issues/4))

**The draft says:** a cadence is an RRULE using only date-level parts.

**The problem:** an RRULE expands from a DTSTART, which the format never
names. `FREQ=WEEKLY;BYDAY=TU` is unambiguous, but `FREQ=WEEKLY` alone takes its
weekday from DTSTART, and `FREQ=MONTHLY` without `BYMONTHDAY` takes its day.

**We decided:** the seed is the first local day of the window's calendar
anchor; when the lower bound is open (`../X`) the seed is the start of the
expansion horizon the caller supplies. `WKST` defaults to the resolver's
`week_start` unless the rule states one.

**Proposed text:** state the seed in the Cadence section.

**Resolution (b3bb420):** Settled as proposed: the seed is the first local day of the calendar anchor's lower bound, or the horizon start when that bound is open. Added: an object with `cadence` must have a calendar anchor, which validation checks. `WKST` defaults to `MO` since `week_start` is gone (see 5).

## 5. Week granules under a non-Monday `week_start` ([#5](https://github.com/nodelogicau/intentions/issues/5))

**The draft says:** `resolver.week_start` is part of the context a window's
bounds are computed from, and `2026-W36` is an ISO week.

**The problem:** ISO week identifiers are Monday-based by definition. It is
not clear what `2026-W36` means to a resolver whose week starts on Sunday.

**We decided:** `YYYY-Www` spans the seven local days starting on the
`week_start` day on or before that ISO week's Monday. With `monday` it is the
ISO week exactly; with `sunday` it is the Sunday-to-Saturday week containing
that Monday. `this-week` resolves to the ISO week of today either way.

**Proposed text:** either state this rule, or drop `week_start` and let weeks
be ISO weeks.

**Resolution (b3bb420):** **Decided differently:** `week_start` is removed and weeks are ISO weeks in every context. The proposed rule contradicted its own deixis rule on a Sunday, where `this-week` resolves to the ISO week of today but the shifted W36 bounds ended the day before. A week identifier that lies about the ISO week it names seemed worse than no preference. A stale `week_start` key is ignored and reported at info level. v0.2.0 drops the flag and the key.

## 6. Season codes need a hemisphere ([#6](https://github.com/nodelogicau/intentions/issues/6))

**The draft says:** `2026-21` to `2026-24` are spring, summer, autumn, winter,
and the example resolver is in Melbourne.

**The problem:** EDTF's season codes name seasons without months. Spring is
March in Europe and September in Melbourne.

**We decided:** an optional `resolver.hemisphere` in `intentions.yaml`, `north`
(the default) or `south`. North maps spring to March–May; south maps it to
September–November. A winter or summer that begins in December starts in the
granule's year and runs into the next.

**Proposed text:** add `resolver.hemisphere` to the workspace configuration,
and state the month mapping.

**Resolution (b3bb420):** **Partly differently:** EDTF's own hemisphere-specific season codes `25` to `32` are now admitted, from the same extended set the quarter codes come from, so a season can be unambiguous in the file. The neutral `21` to `24` stay admitted and resolve through `resolver.hemisphere`, default north, with the proposed month mapping and December seasons running into the next year. v0.2.0 admits all twelve codes.

## 7. Explicit `transparent: false` in the projection ([#7](https://github.com/nodelogicau/intentions/issues/7))

**The draft says:** `transparent` is optional and "absent means false", and it
is in the commitment's projection.

**The problem:** a writer that emits `transparent: false` explicitly (the
draft's own example does) would hash differently from one that omits it, for
identical state.

**We decided:** `transparent` enters the projection only when true.

**Proposed text:** say so under Versioning.

**Resolution (b3bb420):** Settled as proposed: a boolean equal to its documented default leaves the projection, and the writer omits it. The example that wrote `transparent: false` is fixed upstream; v0.2.0 omits it on write.

## 8. Where a policy-authorised firming is recorded ([#8](https://github.com/nodelogicau/intentions/issues/8))

**The draft says:** `firm` may be set by a harness "acting under a standing
intention of the subject whose `auto_firm` condition the intention satisfies,
naming that policy on the act."

**The problem:** a resolution record has `selector` to name the policy. A
firming is an edit to `stability` and the intention has no field to carry the
policy. The act names it only in the command's result and in git history.

**We decided:** the command result carries `policy: <int_id>`; nothing is
written to the file.

**Proposed text:** either a field on the intention (`firmed_under`) or an
embedded record, so the file itself shows the policy.

**Resolution (b3bb420):** **Decided with a field rather than a record:** `firmed_under` on the intention names the policy, sits after `stability` and outside the projection like `source`, and is required whenever a firm intention's source carries a harness. A firming is an edit to stability, not a record, so a field is the format's own pattern for it. v0.2.0 writes it on every harness firming and clears it on a person's own act.

## 9. "Standing intention" names two things ([#9](https://github.com/nodelogicau/intentions/issues/9))

**The draft says:** "An intention with a `cadence` generates instances" is a
standing intention, and a policy is "a standing intention (a terminus or
policy)" carrying `auto_select` or `auto_firm`.

**The problem:** a terminus has no window and a cadence needs one to expand
within; a policy holder need not recur. The two uses of "standing" pick out
different objects.

**We decided:** `--policy` may name any active intention of the subject that
carries `auto_firm`, cadence or not. Instance generation applies to intentions
with a cadence only.

**Proposed text:** distinct terms, for example "recurring intention" for the
cadenced kind and "policy" for the condition holder.

**Resolution (b3bb420):** **Decided with distinct terms, narrower than this implementation's reading:** an intention with `cadence` is a recurring intention; a terminus is an intention with no window, duration or outbound references; a policy is a terminus carrying `auto_select` or `auto_firm`. Conditions are admitted on termini only, because a policy is a for-the-sake-of sink and a scheduled intention should not be able to authorise a firming. v0.2.0 accepts only termini as `--policy`, refuses a condition elsewhere, and renames `list --standing` to `--recurring`.

## 10. Deictic vocabulary a writer accepts ([#10](https://github.com/nodelogicau/intentions/issues/10))

**The draft says:** "Deixis is resolved at write time".

**We decided:** the writer accepts `today`, `tomorrow`, `this-week`,
`next-week`, `this-month`, `next-month`, `this-quarter`, `next-quarter`,
`this-year`, resolved at the current instant in the resolver's timezone.

**Proposed text:** informative; a list of terms writers should accept helps
harnesses behave alike.

**Resolution (b3bb420):** Settled: the deixis paragraph now lists `today`, `tomorrow`, `this-week`, `next-week`, `this-month`, `next-month`, `this-quarter`, `next-quarter` and `this-year`, resolved in the resolver's timezone, plus a note on `this-week` on a Sunday.

## 11. `validate` cannot tell a policy-authorised harness firming from an unauthorised one ([#11](https://github.com/nodelogicau/intentions/issues/11))

**The draft says:** validation reports as an error "`firm` set by a harness
without a policy".

**The problem:** because of item 8 the file does not carry the policy, so
validation cannot distinguish the authorised case. The check can only be
write-time.

**We decided:** `validate` reports a warning, not an error, for an intention
with `stability: firm` whose `source` carries a harness. The write path
refuses the unauthorised case.

**Proposed text:** resolve item 8, after which this becomes an error again.

**Resolution (b3bb420):** Settled via 8: with `firmed_under` in the file, `firm` with a harness source and no `firmed_under` is an error again, and `firmed_under` naming anything but an active policy of the subject is also an error. v0.2.0 reports both.

## 12. The canonical form of a zero duration ([#12](https://github.com/nodelogicau/intentions/issues/12))

**The draft says:** nothing; its example writes `gap: {min: P0D, max: P3D}`.

**The problem:** ISO 8601 admits `P0D`, `PT0S` and others for zero. A writer
must pick one to be byte-stable, and the projection must pick one to hash
stably.

**We decided:** `P0D`, as the example writes it, on disk and in the projection.

**Proposed text:** state it under Values.

**Resolution (b3bb420):** Settled as proposed: `P0D` is the one form of zero, on disk and in the projection, stated under Values and in the normalisation list.

## 13. The example objects disagree on list style ([#13](https://github.com/nodelogicau/intentions/issues/13))

**The draft says:** the availability example writes
`conditional: [deep-work, writing]` in flow style and `location:` as a block
sequence; the intention example writes `serves` entries in flow style and
`location` as a block sequence.

**The problem:** canonical order "is what makes two implementations produce
byte-identical files", but the examples do not fix a style for lists.

**We decided:** string lists (`location`, `conditional`, `parties` on an
intention, `displaced`) are block sequences; small records (`serves` entries,
ranged durations, `gap`, policy conditions) are flow mappings; everything else
is block style. Multi-line prose is a literal block scalar.

**Proposed text:** fix a list style in the Field order section and align the
examples.

**Resolution (b3bb420):** Settled as proposed: block sequences for string lists, flow mappings for small records, literal block scalars for multi-line prose. Stated under Field order; the availability example's `conditional` is now a block sequence.

## 14. Resolution needs a bounded range: horizon and now ([#14](https://github.com/nodelogicau/intentions/issues/14))

**The draft says:** resolution takes an intention with a window and produces
candidate placements; the deixis rule says deixis is resolved at write time
and bounds at resolution time.

**The problem:** a window such as `../2026-12` or `2026-09/..` has an open
side, and even a closed window that runs for months would enumerate
candidates nobody wants. Nothing says how far ahead resolution looks or
whether a candidate in the past may be offered.

**We decided:** the resolution range starts at the later of the window's
start and now, and ends at the earlier of the window's end and now plus
`resolver.horizon` (a new optional key, default `P4W`). An open side
contributes nothing. A window that has passed, or starts beyond the horizon,
yields no candidates and a reason. Candidates before now are never offered.

**Proposed text:** state the range rule under Resolution and add
`resolver.horizon` to the workspace configuration.

## 15. Capacity depletes per occasion ([#15](https://github.com/nodelogicau/intentions/issues/15))

**The draft says:** an availability's `duration` is "capacity offered per
occasion" and "may be shorter than the window's clock interval".

**The problem:** whether that capacity is consumed as placements land on the
occasion is not stated. Read as a length limit only, two two-hour intentions
may both be placed on one three-hour morning.

**We decided:** an occasion offers its nominal duration (the max when
ranged); a candidate may not exceed it, and the opaque unretired placements
already resting on the occasion plus the candidate may not exceed it. Two
two-hour intentions cannot both land on one three-hour Tuesday morning.

**Proposed text:** say under Availability that capacity is consumed by the
placements resting on an occasion.

## 16. What a placement rests on is recomputed; propose `supply` on the record ([#16](https://github.com/nodelogicau/intentions/issues/16))

**The draft says:** `expired-ground` is "an availability the placement rests
on has expired or been retired", and `condition-mismatch` and
`location-mismatch` speak of "the supplying availability".

**The problem:** nothing records which availability a placement rests on.
The RESOLUTION record carries the placement and what it displaced, not what
supplied it.

**We decided:** at check time a placement rests on every occasion of each
involved particular that contains it. No containing occasion is a
`window-clash` without counterpart; containing occasions that all fail are
reported by their failure (retired or expired as `expired-ground`,
conditional as `condition-mismatch`, location as `location-mismatch`). The
RESOLUTION record gains an implementation-added `supply` list naming the
availabilities the placement was chosen against, written after `timestamp`
and outside the projection.

**Proposed text:** add `supply` to the RESOLUTION record, and state the
"rests on" rule under Consistency.

## 17. Candidate enumeration on a step grid ([#17](https://github.com/nodelogicau/intentions/issues/17))

**The draft says:** resolution "produces a ranked set of candidate
placements".

**The problem:** a window of a week with a three-hour clock interval admits
infinitely many starts. Something must make the set finite, and two
implementations should produce the same set.

**We decided:** candidate starts lie on a grid of `resolver.step` (a new
optional key, default `PT15M`) aligned to each supply interval's start, with
the candidate spanning the intention's nominal duration. A ranged duration
tries the nominal only. The full ranked set is computed;
`candidates_considered` records its size and a caller limits what it sees.

**Proposed text:** state the grid under Resolution and add `resolver.step`.

## 18. Relational anchor bounds per relation ([#18](https://github.com/nodelogicau/intentions/issues/18))

**The draft says:** a relational anchor names a target, one of the four RFC
9253 relations, and an optional `gap` of `{min, max}`; the dependent window
holds the reference.

**The problem:** what the relation constrains on the candidate, and what an
absent `gap` or an absent `max` means, is not stated.

**We decided:** `FINISHTOSTART` puts the candidate's start in
`[target end + min, target end + max]`; `STARTTOSTART` the start in
`[target start + min, target start + max]`; `FINISHTOFINISH` the end in
`[target end + min, target end + max]`; `STARTTOFINISH` the end in
`[target start + min, target start + max]`. An absent gap is a minimum of
zero and no maximum; an absent `max` alone is unbounded above. A retired or
cancelled target counts as unplaced, so the intention is blocked.

**Proposed text:** a table under WINDOW's relational anchor.

## 19. `intention-inconsistency` is pairwise ([#19](https://github.com/nodelogicau/intentions/issues/19))

**The draft says:** the flag means "two active intentions cannot both be
placed within their windows given available supply".

**The problem:** taken globally this is a feasibility problem; taken
pairwise it is tractable. The text does not say which.

**We decided:** pairwise, over active unplaced intentions of one subject
with both duration and window whose ranges intersect: each has candidates
alone, but no pair of candidates exists that do not overlap. The flag's
detail says "pairwise". Anything global is out of scope.

**Proposed text:** say "pairwise" in the flag's definition.

## 20. The resolver's scope comes from `resolver.scope` ([#20](https://github.com/nodelogicau/intentions/issues/20))

**The draft says:** "only availability with scope at or wider than a
resolver's own scope shall be visible to it".

**The problem:** nothing in `intentions.yaml` or on the resolver says what
its own scope is.

**We decided:** a new optional key `resolver.scope`, default `personal`,
overridable per call with `--scope`. In a personal workspace the default sees
everything, which is what the draft's example implies.

**Proposed text:** add `resolver.scope` to the workspace configuration.

## 21. Instances copy `location` and the recurring intention's clock ([#21](https://github.com/nodelogicau/intentions/issues/21))

**The draft says:** an instance carries "a window derived from that
occurrence, and the recurring intention's subject, duration, activity, and
parties unless overridden".

**The problem:** `location` is not in the copied list, and "derived from
that occurrence" does not say whether the recurring intention's clock anchor
survives. A place constraint that vanished on generation would surprise, and
a Tuesday-mornings arrangement whose instances lost their mornings would too.

**We decided:** an instance's window is `calendar: <occurrence day>` plus
the recurring intention's `clock` when it has one, and `location` is copied
with the rest.

**Proposed text:** add `location` and the clock to the instance rule.

## 22. Re-resolving a placed intention ([#22](https://github.com/nodelogicau/intentions/issues/22))

**The draft says:** resolution takes an "unplaced" intention, and a
displaced intention "carries a window-clash flag until acknowledged or
re-resolved".

**The problem:** "re-resolved" has no rule: a placed intention cannot be
resolved, and nothing clears a placement except cancelling a commitment.

**We decided:** `select --replace` clears the previous placement and writes
the new one in the same act, with a new RESOLUTION record; the previous
record is left as it is. Without `--replace`, selecting a placed intention is
refused.

**Proposed text:** say under Resolution that a new selection may replace a
placement, and that each selection is its own record.

## 23. A reference tool set for harnesses ([#23](https://github.com/nodelogicau/intentions/issues/23))

**The draft says:** nothing about how a harness reaches an implementation
programmatically. The verbs are described as operations without naming a
tool set, and every harness that is not a shell has to invent one.

**The problem:** DKF names its tools so two implementations expose the same
surface to a model and the discipline transfers between them. The Intentions
Format does not, so another MCP server for intentions would name and shape its
tools differently, and a skill written against one would not work against the
other.

**We decided:** one MCP tool per operation, named after the verb. As of
v0.8.0 the set is twenty-five: six `intention_*`, five `availability_*`, five
`commitment_*`, `generate`, `resolve`, `select`, `unresolved`, `check`,
`acknowledge`, `bounds`, `validate` and `workspace_status`. Inputs are typed
after the format's own structures: a window is `{calendar, clock, relative}`,
a duration a string or `{nominal, min, max}`, `serves` a list of `{id, role}`,
and `select` takes a person's `candidate` or a harness's `policy`. Results
equal the CLI's `--json`. The server tells the model these names are the
implementation's, not the format's. See [docs/mcp.md](docs/mcp.md#tools).

Three carry semantics a second implementation would have to keep for a skill
to transfer: `select` (a candidate or a policy, never both, while `resolve`
chooses nothing), `intention_firm` (a harness needs a policy), and the two
answering tools (no policy exists at all, because a party's status is a fact
about their will). `unresolved` is the one tool with no verb in the draft.

**Proposed text:** a non-normative "Reference tool set" appendix listing
these names and parameters, with the status DKF gives its tool names: an
implementation MAY expose them under other names, but one that exposes these
SHOULD keep their semantics, so that skills and prompts transfer.

**Resolution (nodelogicau/intentions 8dd6f6e):** Adopted with three refinements. A "Reference Tool Set" section now sits between Status and References, listing the twenty-five names grouped by object with parameters generated from this binary's own tool schemas (v0.11.0, verified over `tools/list` rather than from `docs/mcp.md`). The standing is as proposed except that an implementation exposing a listed name SHALL, not SHOULD, keep its semantics; the four semantics named here (`select`, `intention_firm`, the two answering tools, and `unresolved`) are stated with SHALL and carried as a `harness-tools` capability in the spec. `unresolved` is named in the text, both in the section and in the resolution lifecycle, as the inventory of intentions still carried without a plan. Every name and parameter this binary exposes matches the section. Verifying the section against the binary then found three things in this repository that did not match the text ([intentions-cli#2](https://github.com/nodelogicau/intentions-cli/issues/2), [#3](https://github.com/nodelogicau/intentions-cli/issues/3), [#4](https://github.com/nodelogicau/intentions-cli/issues/4)): `intention_add` and `availability_add` declared no `required` where the section marks `title`, and `subject`, `duration` and `window`; the server's instructions and `docs/mcp.md` still said the format names no tools; and the terminus convention that the same round of spec changes (`384aad0`, `place-early-firm-late`) asks a workspace's `intentions.md` to carry under a **Termini** heading was absent from `init`'s stub and from the skill, which also lacked the text's place-early-firm-late guidance. v0.11.1 fixes all three: the schemas declare what the verbs require and reject a call without it before the verb runs, the server and docs say the names are the format's Reference Tool Set, and `init` and the skill state the convention. The binary, what it tells a model, and the text now agree.

## 24. What a declined party means ([#24](https://github.com/nodelogicau/intentions/issues/24))

**The draft says:** a party's status is one of `tentative`, `accepted`,
`declined`, changed only by that party's own act; cancellation is a separate
`retired` record that clears the intention's placement.

**The problem:** nothing says what `declined` means for the rest of the
model. An unretired commitment occupies its parties' time, so a declined one
keeps blocking the person's calendar and costing later resolutions a
displacement, for a thing they have refused. Its intention also stays placed,
so it is no longer resolvable, though the person has decided this placement
will not happen. And the subject declining is not the same situation as a
counterparty declining, though the field records them identically.

**We decided:** v0.8.0 recorded the answer and changed nothing else.

**Resolution (`2b14e6b`):** Settled as the other reading, refined per party,
and not as we shipped. Occupancy follows a party's own entry: a commitment
occupies a party exactly where they are `tentative` or `accepted`, so each
decline frees only the decliner. Our objection does not hold, because nothing
is hidden from the others: their commitment still stands and still occupies
their own time. The two origins then differ. An import names no intention, so
declining it frees the hour and disagrees with nothing. A commitment from a
resolution leaves the intention placed and still occupying, so a decline frees
nothing and is a disagreement between two objects: the seventh flag kind,
`party-declined`, on both, naming the declining party. It also settled
something the issue did not ask: the ranking rungs said "an accepted
commitment" as though a commitment had one status, and now read the resolving
subject's own entry. Implemented in v0.9.0.

**Proposed text:** state under Commitment what `declined` entails: either a
declined party's own time is free while the commitment stands, said also where
Resolution defines occupancy and naming whose decline frees whose time, or
declining is purely a record and cancellation is the only act that frees
anything, in which case say a decline by the subject SHOULD prompt one.

## 25. A party the workspace does not track ([#25](https://github.com/nodelogicau/intentions/issues/25))

**The draft says:** supply is the intersection of eligible availability for
the subject and for every URI in `parties`, and a party with no eligible
availability yields an empty set naming that party.

**The problem:** a workspace holds the capacity of the people it is for, not
of someone at another organisation. An intention naming an external party
therefore has no candidates, ever, and the reason reads like a defect. Either
no external meeting can be placed, or the writer manufactures availability for
that person. An agent harness driving this CLI did the second, inventing an
availability per external party: a record of a fact nobody asserted, about
someone whose time is not the workspace owner's to declare
([intentions-cli#1](https://github.com/nodelogicau/intentions-cli/issues/1)).
Nothing in the format distinguishes "this party has offered no capacity that
fits" from "this workspace does not track this party".

**We decided:** nothing at first. v0.9.1 told the harness to report the dead
end and ask rather than invent, leaving the behaviour as the draft required.

**Resolution (`234c67c`):** Settled as the reading we preferred, with three
refinements that correct it and the reporting half of the alternative kept. A
workspace tracks a party exactly when it holds any availability whose subject
is that party, retired and expired included, so the test needs no new
configuration. The refinements: the subject is never unconstrained, whatever
their records, including where they appear in their own parties; an untracked
party contributes no supply but still contributes their placements, since the
workspace knows exactly what it has already asked of them, and without this
two meetings with the same external person at one hour would be placed and
neither reported; and the presumption is recorded, as `presumed` beside
`supply` on the resolution record, outside the projection. Two things fell
out: `window-clash` now reads as two placements sharing a party whom both
occupy, and the object model says plainly that a workspace does not write an
availability to make a resolution succeed. One consequence is stated rather
than left to be discovered: declaring your first availability makes you
strictly harder to schedule with than declaring none. Implemented in
v0.11.0.

**Proposed text:** say what resolution does about a party whose availability
the workspace does not track. Either a party with no records at all is
unconstrained, so the intention resolves against the subject's capacity and
the commitment is written with that party `tentative`, which is the state an
invitation is sent from; or the refusal stands but the result must say which
of the two cases it is. We prefer the first: a `tentative` party is precisely
someone who has not yet agreed.

## 26. Every intention reaches a terminus ([#26](https://github.com/nodelogicau/intentions/issues/26))

**The draft says:** `serves` is required on every intention but may be
empty. A terminus is an intention with no `serves`, no `window` and no
`duration`. The Design Principles argue that the chain up to a terminus is
the instrument of the stronger reading: an intention read at the level of
what it is for resists reconsideration better than one read at the level of
how it is done. The only normative trace of that argument is the SHOULD on
how a terminus is titled. Validation checks that the graph has no cycles and
that a terminus has no outbound references, and nothing else about the chain.

**The problem:** an intention with no chain is admitted, placed, firmed and
committed without anyone having said what it is for, and nothing reports it.
Every argument the text makes for the chain applies to none of these
intentions; they are the cheapest thing to write and the least tested. DKF
settles the corresponding question the other way: every claim carries a
`subject` and an `evidential`, and a claim backed by nothing external is
marked `held`. The Intentions Format already has the matching slots, an
intention serves a terminus `for-the-sake-of` and a terminus may `reference`
a held DKF claim, so the grounding chain is designed end to end with every
link optional. The harness side is the same gap: our skill says to ask what
an intention is for, and the format gives the question no backing.

**We decided:** nothing yet. v0.11.1 writes the terminus convention into a
workspace's `intentions.md` and tells the skill to look for the chain before
drafting, and the CLI admits an unserved intention and reports nothing.

**Proposed text:** three rules. Every intention that is not a terminus SHALL
reach a terminus through its `serves` graph, by reachability rather than the
presence of an entry, so an `in-order-to` chain ending on a scheduled
intention is unserved all the way down; a write that would leave an
intention unserved is refused and validation reports an existing one, at
warning level in the current draft. A terminus is the person's word: a write
of a terminus whose `source` carries a `harness` is refused, on the felicity
logic that already governs `firm` and a party's status, since otherwise the
first rule makes a harness invent selves to satisfy it. And the consequence
stated in the Design Principles: a workspace's first act is a terminus, a
harness's first question is who the person is trying to be, and the format
does not hold an intention the person cannot say the point of. Set aside:
admitting an unserved intention but refusing to select or firm it, which
sits badly with placing early and lets the clutter in on a promise. The why
is the price of entry, as the subject and the evidential are in DKF.

**Resolution (`72d7f9f`, change `ground-every-intention`):** Adopted with
three refinements from the review. Rule 1 as proposed, at one level: every
intention that is not a terminus reaches a firm terminus of its own subject
by reachability, and in this revision both `validate` and the write report an
unserved intention at warning level, the write accepted with the finding in
its result; the next file-breaking revision refuses both, as DKF refuses a
claim with no particular, and the Status paragraph announces it. Rule 2 was
aimed at the right danger and the wrong mechanism: over MCP every write
carries a harness, so refusing harness-sourced termini would make a terminus
impossible to create from Claude Desktop, and under rule 1 an intention too.
Rebuilt from rules the text already had: a terminus grounds nothing until
`firm`, no policy applies to a terminus, so `firm` on one comes only from an
act with no harness; a harness may draft one tentative, validation reports it
at info level as a draft, and intentions reaching only drafts are unserved.
The invented self is answered with visibility rather than refusal: it exists,
grounds nothing, and waits. Third, the subject match is stated: reaching
another subject's terminus does not count. Rule 3 is in Design Principles as
"The why is the price of entry", with the DKF grounding analogy in the text's
own voice. The site's example workspace now has every intention reaching its
terminus with the proof figure's candidates unchanged. The maintainer's own
workspace holds forty-six intentions and no terminus, which is why the
transition has a warning that names the fix and a skill that walks a
workspace up to its termini by asking. The CLI work is
[intentions-cli#5](https://github.com/nodelogicau/intentions-cli/issues/5),
implemented in v0.12.0: the warning on `validate` and on the write, the
terminus firmness rules, and the skill's walk-up. Implementing it surfaced
that a firming act never wrote its own source, so a person could not firm
what a harness had drafted; v0.12.0 fixes that too.

## 27. A policy authorises nothing until it is firm ([#27](https://github.com/nodelogicau/intentions/issues/27))

**The draft says:** a policy is a terminus carrying `auto_select` or
`auto_firm`, the only means by which a harness selects or firms without a
person's direct act. `firmed_under` names an active terminus of the subject
carrying `auto_firm`, and validation checks that it exists and is a policy.
Since item 26, a terminus grounds nothing until `firm`, no policy applies to
it, and a harness may draft one tentative.

**The problem:** nothing requires a policy to be firm, so a harness may
draft one and use it in the same session. With v0.12.0 on a fresh workspace,
a harness added a tentative policy with `auto_firm max_duration=PT30M`,
added a twenty-minute intention, firmed it under that policy, and `validate`
reported no error. Every rule about the harness boundary held: the policy
was the subject's, the condition was satisfied, `firmed_under` named it.
The boundary was meant to make a harness's firming rest on something the
person holds, and what it rested on was never held by anyone. `auto_select`
has the same hole. Item 26 settled the analogous question for grounding, a
tentative terminus grounds nothing, and did not reach the terminus's other
role, which leaves it inert as a ground and live as an authorisation: the
wrong way round, since authorising a harness to act alone is the stronger
power.

**We decided:** nothing yet. v0.12.0 reports a tentative policy as a draft
at info level, like any tentative terminus, and accepts it as a policy.

**Proposed text:** a policy's condition applies only while the policy is
`firm`. A tentative policy is a draft: a harness may write one, and until
the person firms it, `intention_firm` and `select` refuse to act under it,
naming the draft and the command that makes it the person's. `firmed_under`
and a resolution's `selector` name a firm policy; naming a tentative one is
a validation error, with the finding saying which policy to firm for a
workspace written before the rule. And the principle beside "The why is the
price of entry": a terminus is the person's word whether it grounds or
authorises, and it does neither until they have said it. One clause on the
existing rule, closing the loop item 26 opened: a harness may draft the self
and the standing permission, and the person's one act makes either real.
Nothing changes for a person who writes and firms their own policies, which
is every correct use today.

**Resolution (`16e178e`, change `policies-authorise-when-firm`):** Adopted
with two refinements from the review. The rule is stated once, on the
terminus: a terminus is inert until it is firm, grounding nothing and
authorising nothing; Policies says a condition applies only while the policy
is firm, Auto-selection says a firm policy, and the Design Principles
sentence gains two words rather than a paragraph. Withdrawal is defined and
treats live objects and records differently: `firmed_under` must name an
active, firm policy, so a person withdrawing a policy, by setting it
tentative to suspend it or retiring it to end it, puts every intention
firmed under it in error until they re-firm it by their own act or set it
tentative; a RESOLUTION record whose `selector` names a policy since
withdrawn is a warning, not an error, because a record is history and the
act was authorised when it happened. The retired case, previously unstated,
is settled the same way. Error level from the first revision, since no known
workspace holds a tentative policy. The CLI work is
[intentions-cli#6](https://github.com/nodelogicau/intentions-cli/issues/6):
the refusals by name, the `firmed_under` error with the two ways out, the
record warning, and the skill. Implemented in v0.13.0.

## 28. Adopting a bare desire creates a terminus ([#28](https://github.com/nodelogicau/intentions/issues/28))

**The draft says:** adopting a DESIRE creates a new INTENTION carrying the
desire's fields, the `duration` and `window` the adopting act supplies,
`stability: tentative`, and the act's `source`. In the Reference Tool Set,
`desire_adopt` takes `id`, `duration?`, `window?`: both optional. A desire's
`serves` may be empty. A terminus is an intention with no `serves`, no
`window` and no `duration`, and since items 26 and 27 it is the person's
word, inert until they firm it.

**The problem:** adopt a bare want bare and the result is a terminus.
`desire_adopt{id}` on "call the accountant" with an empty `serves` and no
duration or window writes an intention with none of the three, which is a
self titled as a task, reported only as a draft at info level. Nothing
refuses it. The ladder is desire, intention, commitment, and adoption is the
rung from want to plan; this path steps sideways from a want to a self. The
skill's advice to adopt when the want has a when and a how long is advice to
a harness; the tool's own semantics admit the call, and a harness that treats
adoption as "promote this" will produce termini named after errands and ask
the person to firm them as selves.

**We decided:** nothing yet; DESIRE is not implemented here
([intentions-cli#7](https://github.com/nodelogicau/intentions-cli/issues/7)
is open). This is the one question in the tool's semantics worth settling
before it hardens.

**Proposed text:** one sentence in the adoption requirement: adoption is
refused where the intention it would write is a terminus, that is where the
desire's `serves` is empty and the act supplies neither `duration` nor
`window`; an adopted want is a plan, and a self is declared, not adopted.
The refusal names what is missing. `duration?` and `window?` stay optional
on the tool, since a desire that already serves a terminus may be adopted
with either alone, or with neither into an intention that has a why and not
yet a when, which the format admits and `unresolved` reports as incomplete.
Set aside: requiring a duration or a window on every adoption, which would
make adoption stricter than `intention_add`; the skill says when to adopt,
the rule says only what adoption may not produce.

**Resolution (`ee432d9`, change `adoption-makes-a-plan`):** Adopted as
proposed, with two additions from the review. The text says the refusal is
permanent: a terminus is exempt from the grounding rule because it is the
ground, so no later refusal of unserved intentions ever reaches the errand
terminus a bare adoption would write, and this rule is the only thing that
closes the path. And it names the asymmetry with the ordinary intention
write as intended: `intention_add` with a bare title still drafts a
terminus, a self the person may firm, because drafting a self and promoting
a want are different acts. The refusal is stated by the shape of what
adoption would write, empty `serves` with neither `duration` nor `window`,
and names what is missing, a why or a when; both stay optional on the tool.
Folded in from the same requirement: `desire_retire` refuses `kind:
adopted`, since only adoption writes the intention the pointer must name,
and `superseded_by` on a desire naming anything but a desire is a validation
error. The refinements are on
[intentions-cli#7](https://github.com/nodelogicau/intentions-cli/issues/7).

## 29. The origin change alters the commitment projection under intentions/0.1 ([#29](https://github.com/nodelogicau/intentions/issues/29))

**The draft says:** since `refine-object-fields`, a commitment carries
`origin: resolution` or `origin: import` and a sibling `resolution: res_…`
present when and only when `origin` is `resolution`, replacing the union
`origin: {resolution: res_…}` | `import`, with both in the projection. The
format version stays `intentions/0.1`. Elsewhere: "a change to any
projection is a new format version, so a stored `counterpart_version` stays
comparable", and twice the text defers a change to "the next revision that
breaks files".

**The problem:** this is that revision, without the version. For every
workspace that has selected with parties: every resolution-born
commitment's version moves, so `validate` warns `stale_version` on each and
`index --check`, the CI gate the README recommends, exits non-zero until
the index is rebuilt; every acknowledgement against such a commitment
lapses, since lapsing on a version change is the mechanism, which changes
what the workspace says without anyone saying it; and compatibility runs
one way, since a new reader can accept the old map and rewrite it while a
`0.1` reader sees `origin: resolution` as malformed and `resolution` as an
unknown key. The other three refinements in the change are additive or
outside the projection and raise none of this.

**We decided:** nothing yet;
[intentions-cli#8](https://github.com/nodelogicau/intentions-cli/issues/8)
is open, and we would rather have the version settled than write files a
`0.1` reader rejects under a `0.1` label.

**Proposed text:** declare `intentions/0.2` with this change, carrying the
other deferred file-breaking changes with it, the unserved refusal on
`validate` and on the write, and say in Status how a `0.1` file is read:
the old `origin` map accepted on read and written new on the next write,
versions recomputed under `0.2`, acknowledgements against a rewritten
commitment lapsing once. Or hold the `origin` change for that revision and
ship the three safe refinements now. Either way the stated rule should
decide it, or it stops being a rule.

**Resolution (`60796e8`, change `format-version-0-2`):** Option (a),
with four refinements from the review, one of which changes the rule. The
error was upstream's: the change's design leaned on the clause that a
projection change "costs nothing while v0.1 is still undeclared", which
keyed the freeze to a declaration ceremony when readers key on the version
string in the file, and files carrying `intentions/0.1` have existed since
this CLI's first release. So: v0.1 is declared at tag `v0.1` on `54c9a83`,
the last commit whose projections the first implementation reads, and the
current text is the `intentions/0.2` draft. The rule is fixed: a projection
is frozen from the moment any implementation writes the version string into
a file, and the "costs nothing" clause is gone. 0.2 is the one break: the
`origin` shape, the unserved refusal deferred by item 26, and two renames
on availability (`duration` to `capacity`, `conditional` to `activities`).
Migration is the person's act and un-acknowledges nothing: a 0.2 reader
accepts a 0.1 workspace under 0.1 rules until `migrate` rewrites shapes and
names, recomputes versions, rewrites `counterpart_version` wherever the
counterpart changed only by the migration, regenerates the index and flips
`format`; it refuses to flip while any intention is unserved, so the
walk-up comes first. A reader refuses a workspace newer than it knows,
naming both versions. The CLI work is
[intentions-cli#9](https://github.com/nodelogicau/intentions-cli/issues/9),
which supersedes #8. Implemented in v0.15.0: the binary writes 0.2, reads
0.1 as it is, migrates as the person's act, and refuses anything newer.

## 30. `habit` joins a 0.2 projection files already carry ([#32](https://github.com/nodelogicau/intentions/issues/32))

**The draft says:** since `habit-needs-no-plan` (`894bb69`, archived in
`0f23c1d`), a recurring intention may carry `habit`, boolean, omitted at
its default, and `habit` is in the INTENTION scheduling projection between
`cadence` and `occurrence`. Versioning records it: "`window.clock` and
`transparent` joined the 0.1 projection before any file carried the string,
and `habit` joined the 0.2 projection while 0.2 was unreleased." The same
paragraph keeps the rule item 29 fixed: projection field sets are frozen
"from the moment any implementation writes the version string into a file,
not from any declaration."

**The problem:** the precedent and the rule disagree. v0.15.0 of this CLI,
released 2026-09-23, writes `intentions/0.2` into every new workspace and
every migrated one, so the 0.2 projection froze then by the rule's own
terms. "Unreleased" is the declaration ceremony item 29 removed as the key.
The two precedents it cites are not like this one: no file carried 0.1 when
they joined, and files carry 0.2 now.

The harm is smaller than item 29's, and it is real. No existing hash moves,
because `habit` at its default is omitted, so no workspace needs
migrating. A reader from before the change, though, decodes `habit` as an
unknown key it keeps but does not hash. Once someone sets `habit: true`,
that object has two versions under one format string: a v0.15.0 reader
warns `stale_version` on it, `index --check` exits non-zero until someone
rebuilds the index with one binary or the other, and an acknowledgement on
the recurring intention lapses or holds depending on which binary last
wrote the file. The old reader also keeps generating instances for the
habit and puts its dormant instances back in `unresolved`, which is the
deliberation the change exists to remove. A stored `counterpart_version`
"stays comparable for as long as its format version is known" stops being
true for those objects, because knowing the format version no longer
settles which fields were hashed.

The text also says nothing about `habit` in a 0.1 workspace, which a 0.2
reader reads under 0.1 rules until `migrate`. The 0.1 projection is frozen
without `habit`, so a 0.1 object carrying it would either hash under a set
that has no place for it or carry a field with no effect on the version
while it changes what generation and resolution do.

**We decided:** nothing yet, and nothing ships until this is settled.
[intentions-cli#10](https://github.com/nodelogicau/intentions-cli/issues/10)
is open. If it ships as written, the plan is to hash `habit` under 0.2 only,
keep it out of the 0.1 projection, and refuse to write `habit` in a 0.1
workspace with a pointer to `migrate`.

**Proposed text:** one of:

- **(a) Bend the rule and say so.** Keep `habit` in 0.2, and replace the
  "while 0.2 was unreleased" clause with the actual ground: an optional
  field omitted at its default joins a frozen projection without moving any
  existing hash, and the cost falls on readers older than the field, which
  compute a different version for any object that carries it. Then state
  that the freeze rule has this exception, since a rule with a silent
  exception stops being a rule. Say in Status that a reader too old to know
  `habit` must be upgraded before anyone sets it, and that `habit` is
  admitted only under 0.2: a write that sets it in a 0.1 workspace is
  refused, naming `migrate`.
- **(b) Hold `habit` for `intentions/0.3`.** The rule stands as written,
  the 0.2 projection stays as v0.15.0 hashes it, and the habit semantics
  wait for the next version string.

We lean to (a). The field is additive, no file carries it yet, and the
harm needs a workspace shared across binaries on either side of the change.
But the text should name the trade rather than call 0.2 unreleased.

**Resolution (`968f9c5`, archived in `b914b56`, change
`habit-joins-frozen-projection`):** Option (a), with the exception made a
closed list rather than a general clause. Field sets stay frozen as
written; the text names one exception, an optional field omitted at its
documented default joining a frozen projection without moving any existing
hash, and names `habit` under 0.2 as the only field admitted that way. Any
further change, a field of the same kind included, needs a new format
version. The cost is stated where the guarantee was: a stored
`counterpart_version` stays comparable between readers that agree on the
admitted fields. `habit` is admitted only under 0.2: in a 0.1 workspace a
write that sets it is refused naming `migrate`, validation reports it as an
error, and until migration the object is hashed under the 0.1 projection
with the field given no effect. Status says a reader older than `habit`
(v0.15.0 and earlier) must be upgraded before anyone sharing a workspace
sets it. The CLI work is
[intentions-cli#10](https://github.com/nodelogicau/intentions-cli/issues/10).
Implemented in v0.16.0.

## 31. A hold imported before it was recognised ([#36](https://github.com/nodelogicau/intentions/issues/36))

**The draft says:** since `hold-placed-intentions` (nodelogicau/intentions#34),
a placed intention with no `parties` may carry `external`, the link to the
busy hold a harness wrote for its placement. On import, "an external event
whose `system` and `uid` match any intention's `external`, retired or not,
SHALL be recognised as that intention's hold and SHALL NOT create a
commitment." Validation gains three errors: `external` without `placement`,
`external` with `parties`, and two intentions carrying the same `system` and
`uid`.

**The problem:** the import check prevents the loop from now on. It does not
find the loop already closed. A harness that wrote holds before the field
existed, or an importer older than the check, has already imported its own
hold as a commitment with `origin: import`, the subject as its only party,
and the hold's `uid`. Once the harness records that same `uid` on the
intention, the workspace holds an intention and a commitment linked to one
event, and they overlap. `check` reports them as a `window-clash`, which is
the self-inflicted clash the change exists to prevent, and nothing names the
cause. The error list covers two intentions sharing a link and is silent on
an intention and a commitment sharing one. The same can arise by merge,
without either write passing the import check.

**We decided:** nothing beyond the text. v0.17.0 of this CLI reports the three errors
as written and reports nothing for an intention and a commitment sharing a
link.

**Proposed text:** add a warning to Validation: an intention whose `external`
`system` and `uid` match an unretired commitment's `external`, naming both,
with the fix that the commitment is the intention's own hold imported before
it was recognised and is retired as `cancelled`. A warning rather than an
error, because the workspace is still consistent as data, and the person may
judge that the commitment is a real event that happens to share the UID.

**Resolution (`eab9c4b`):** Settled as proposed, with the second fix we had
left out: the warning also offers clearing the intention's `external` when
the commitment is a real event sharing the UID, and a write setting such a
link is accepted with the warning in its result. The next release reports it
as `hold_imported` ([#13](https://github.com/nodelogicau/intentions-cli/issues/13)).

## 32. Re-importing an occurrence, and replacing an adopted placement ([#52](https://github.com/nodelogicau/intentions/issues/52))

**The draft says:** since `import-parties-and-solo-events` (nodelogicau/intentions#35),
"each import of an event SHALL apply this mapping", "a re-import SHALL NOT
clear or change a commitment's `intention`", and a recurring event is
imported as "one commitment per occurrence ..., each carrying the same `uid`
plus the occurrence's placement". Adopting "may replace an existing
placement, as a re-selection". Replacement under Resolution says a replacing
selection cancels the commitment resting on the previous placement.

**The problem:** two cases the text leaves open.
1. *Which commitment a re-import updates.* For a single event it can only be
   the one carrying the `uid`. For a recurring event every occurrence shares
   the `uid`, and a commitment stores no recurrence id, so an occurrence the
   organiser moved can't be told from a new occurrence. "An adopted
   commitment is re-imported with a later start" (scenario Event moved)
   assumes the importer finds it.
2. *A replacing selection on an adopted intention.* Replacement cancels "the
   commitment that rested on" the previous placement. For an adopted import,
   cancelling it would record that the venue's event is cancelled, which the
   person didn't say and which re-import then can't undo.

**We decided:** the next release's `commitment import` takes an occurrence's
`recurrence_id` (iCalendar `RECURRENCE-ID`, JSCalendar `recurrenceId`, the
original start) and matches the commitment at the same start, else the one
still at `recurrence_id`, else creates one. Without `recurrence_id`, the only
commitment with the `uid` is the match, moved or not, and several with none
at the start are refused, with `--commitment <id>` to name the match. A
retired match is never brought back. A replacing `select` on an adopted
intention clears the import's `intention` and cancels nothing; a
resolution's commitment is still cancelled.

**Proposed text:** under Parties on import (or External reference only), say
that a re-import updates the commitment for the same occurrence, identified
by `uid` and, for a recurring event, the occurrence's original start, and
that an importer never revives a commitment the person retired. Under
Replacement, say that a commitment whose `origin` is `import` is released
(its `intention` cleared), not cancelled.

## 33. Pruning an untouched instance that has a retired twin ([#53](https://github.com/nodelogicau/intentions/issues/53))

**The draft says:** on request, migration to `intentions/0.3` deletes an
instance that is unretired, unplaced, unacknowledged, referred to by nothing,
and the same as the occurrence its rule yields.

**The problem:** a merge can leave two instances of one occurrence, one retired
and one not, which validation tolerates. The unretired one may meet every
condition. Deleting it leaves the retired one standing in for the day, so an
occasion that was on becomes one that is skipped.

**We decided:** such an instance is kept.

**Proposed text:** add "no retired instance carries the same `occurrence`" to
the conditions.

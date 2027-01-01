# Using intentions from Claude Desktop and other MCP clients

`intentions serve --mcp` speaks the Model Context Protocol over stdio, or over
Streamable HTTP with `--http` ([Over HTTP](#over-http)). One server is bound to one workspace; a second workspace is a second server entry
in your client. There is one tool per CLI operation, and every result is
exactly what the corresponding verb prints with `--json`.

## Which should I use: the MCP server or the skill and CLI?

Both reach the same core and write the same files, so this is not a lock-in
decision. It comes down to whether your harness already has a shell.

| | Always in context | When planning work happens |
|---|---|---|
| MCP server | ~22,000 tokens (35 tool schemas ≈ 12,700, instructions ≈ 9,500) | the same |
| Skill + CLI | ~200 tokens (the two skills' frontmatter descriptions) | ~7,000 tokens for the core body when triggered; ~9,000 when the `intentions-calendar` body also loads, which happens only with a calendar event, a hold or a commitment in hand |

Figures are characters ÷ 4, measured on a fresh workspace's `tools/list` and
`initialize` responses and on the two SKILL.md files.

**Use the skill and the CLI in harnesses that have a shell**: Claude Code,
Cursor's agent, Codex.

- The tool definitions and instructions are loaded in *every* session, whether
  or not it touches the person's plans; each skill stays collapsed to its
  description until something triggers it.
- The shell composes: `intentions resolve <id> --json | jq …`, a loop over
  ids, `check --fail-on-flags` in CI. MCP tools are atomic calls.
- The CLI resolves the workspace on **every invocation**, so it follows you
  across worktrees, branches and repositories within one session. The server
  binds its workspace root and `intentions.yaml` once at startup (object files
  are still read fresh per call).
- Review is shell work anyway: branch, write, commit, open the pull request.

**Use the MCP server where there is no shell**, or where you would rather not
grant one: Claude Desktop chat, mobile, and similar clients. There, typed
arguments earn their cost. A window is `{calendar, clock, relative}` rather
than three flags the model has to remember, `serves` is a list of `{id, role}`
pairs, and a ranged duration is `{nominal, min, max}`. It is also the right
choice if you want writes confined to an explicit allowlist of operations,
since the CLI is reachable through any shell command.

**Avoid running both in the same harness.** Two surfaces for the same
operations duplicate the context cost and make it a coin flip which one the
model reaches for. Mixing across harnesses is expected: Claude Desktop through
the bundle and Claude Code through the CLI, against one git repository. Every
object records the harness that wrote it.

## Connecting

### Claude Desktop: extension bundle

Download `intentions-<version>.mcpb` from the
[releases page](https://github.com/nodelogicau/intentions-cli/releases) and
open it; Claude Desktop asks for:

| Setting | What it is |
|---|---|
| Intentions workspace | the folder containing `intentions.yaml` (create one with `intentions init <folder>`) |
| Your URI or name | recorded as `source.author`; optional when `intentions.yaml` sets `defaults.source.author` |

The bundle contains the server binary (macOS universal, Windows x64); nothing
else needs installing. The server starts when a conversation uses its tools.

**Enable the extension after installing it.** Claude Desktop installs
extensions switched off; until you toggle `intentions` on in Settings →
Extensions, no intentions tools appear and no server is launched, so there is
nothing in `~/Library/Logs/Claude/` to explain the absence either. If tools
are still missing once it is enabled,
`~/Library/Logs/Claude/mcp-server-intentions.log` will exist and say why.

### Claude Desktop: manual configuration

If you already have `intentions` installed:

```json
{
  "mcpServers": {
    "intentions": {
      "command": "/opt/homebrew/bin/intentions",
      "args": ["serve", "--mcp", "--workspace", "/Users/you/planning", "--author", "https://example.com/people/you"]
    }
  }
}
```

### Claude Code

`.mcp.json` in the repository. The server is spawned in the project, so it
finds the workspace the same way the CLI does, `intentions.yaml` in an
ancestor or a `.intentions` pointer, and no `--workspace` is needed:

```json
{
  "mcpServers": {
    "intentions": { "command": "intentions", "args": ["serve", "--mcp"] }
  }
}
```

Prefer the skill in Claude Code (see above); this is here for completeness.

### Cursor and others

Any client that launches stdio servers: command `intentions`, args
`serve --mcp [--workspace <dir>]`.

`--workspace` and `$INTENTIONS_WORKSPACE` accept either the workspace root or
a directory holding a `.intentions` pointer to it, so a host may pass its
project directory. A server that exits before answering `initialize` (clients
report `EOF` or "connection closed") almost always could not resolve a
workspace; run the same command by hand from the same directory to see the
message.

### Over HTTP

A client that cannot start a local process, such as a Cloudflare Agent or any
hosted runtime, reaches the server over MCP Streamable HTTP:

```sh
INTENTIONS_HTTP_TOKEN=… intentions serve --mcp --workspace /data/planning --http :8080
```

- **Endpoint.** `/mcp`. Tools, results, errors, instructions, prompts and
  resources are the same as over stdio. Every session shares the one workspace
  and its write lock, so concurrent writers keep the index consistent.
- **Token.** Requests to `/mcp` need `Authorization: Bearer <token>`, or get
  401. The token is the trimmed contents of `--http-token-file`, else
  `$INTENTIONS_HTTP_TOKEN`; it is never a flag value, which would show in
  process listings. A named token file wins over the environment, even when
  it is empty.
- **No token, loopback only.** Without a token the server listens only on
  `127.0.0.1`, `::1` or `localhost`. A bare `:port` listens on every
  interface, so it is refused without a token (exit 2).
- **TLS** is not the server's job: put it behind the platform's or a proxy's
  TLS.
- **`GET /healthz`** answers `{"status":"ok","version":"…"}` without the token,
  for readiness probes. It reveals nothing about the workspace. Every other
  path is 404.
- **A remote session is never the person.** A session whose handshake names
  no client gets `source.harness: http` (see [Attribution](#attribution)), so
  it cannot firm a terminus by passing an author-only `source`. The one way a
  session reaches the person's act is [asking them](#firming-a-terminus) in
  the client's own form.
- **Shutdown.** On SIGTERM or SIGINT the server stops accepting connections,
  lets calls in flight finish for up to 30 s, and exits 0. Clients
  re-initialise after a restart.
- **Logs.** The startup line on stderr names the version, the workspace, the
  address, the paths served and whether a token is required. Stdout stays
  empty.
- **REST alongside.** Add `--api` and the same listener serves read-only REST
  views under `/api/v1/`, behind the same token, for an app that needs no
  model. See [rest.md](rest.md).

In a container, with the token mounted as a secret:

```dockerfile
FROM alpine:3.20
COPY intentions /usr/local/bin/intentions
EXPOSE 8080
HEALTHCHECK CMD wget -qO- http://127.0.0.1:8080/healthz || exit 1
CMD ["intentions", "serve", "--mcp", "--workspace", "/data/planning", \
     "--http", ":8080", "--http-token-file", "/run/secrets/intentions_http_token"]
```

The server writes YAML files into the workspace and nothing else. Keeping them,
by committing and pushing to a git remote, belongs to the deployment around
it.

## What the model is told

At `initialize` the server sends `instructions`: which workspace it is bound
to and its default subject, that writes land as files for a person to review,
that the tool names are the format's Reference Tool Set, exposed as listed,
and the full intentions discipline, the same text as the agent skills: list before you
add, a duration and a window never a slot, draft tentative, resolve then ask,
a policy is the only way a harness firms or selects alone. Instructions have
no progressive disclosure, so they carry both skill bodies, the `intentions`
core and then `intentions-calendar` (importing events, calendar holds,
answering and cancelling commitments). The same text is
available as the prompt `intentions-discipline` for clients that surface
prompts.

### Workspace conventions

A workspace's own conventions, the activity terms in use, the terminus
convention and what the workspace is for, live in `intentions.md` at the
workspace root, the prose sibling of `intentions.yaml`. The server appends it to the instructions under
a heading naming the file. At least the first 16 KiB is always delivered, cut
only on a character boundary, with a note naming the file when longer. For
clients that never surface `instructions`, the same document is listed as an
MCP resource (`file://…/intentions.md`, `text/markdown`), read from disk on
each request, so an edit after startup is visible there while the
instructions stay a startup snapshot. Keep it short: it rides in every
session's context.

## Tools

These names are the Intentions Format's [Reference Tool
Set](https://github.com/nodelogicau/intentions#reference-tool-set), one per
CLI operation, which this implementation exposes as listed: a listed name
keeps the semantics and accepts the parameters the specification states, and
its result equals the verb's `--json` output. The keys are the
`intentions/0.3` names; a 0.1 workspace is read and written under its own names and the tools
take the same keys either way. Every optional field may be omitted;
`source` is `{author?, harness?, model?}`; a `window` is
`{calendar?, clock?, relative?: {target, relation, gap?: {min?, max?}}}`; a
`duration` is an ISO 8601 string or `{nominal, min?, max?}`.

In an `intentions/0.3` workspace, a tool that takes an intention's id also takes
an occurrence address, `<recurring id>@<YYYY-MM-DD>`. A write through one returns
the id of the instance it wrote, and `materialised` with the address.

| Tool | Parameters | Returns (= CLI `--json`) |
|---|---|---|
| `desire_add` | `title`, `subject?`, `activity?`, `description?`, `location[]?`, `reference?`, `serves[{id, role}]?`, `timestamp?`, `source?` | `{id, type, path, version, object, created}` |
| `desire_edit` | `id`, any of the above, `clear[]?` | `{…, previous_version, projection_changed}` |
| `desire_adopt` | `id`, `duration?`, `window?`, `timestamp?`, `source?` | `{intention, desire, id, findings?}`: the intention written first, the desire retired as `adopted` second; refuses a retired desire and a bare adoption |
| `desire_retire` | `id`, `kind` (`abandoned` \| `superseded`), `superseded_by?`, `reason?` | `{…, previous_version, retired}`; `adopted` refused |
| `desire_show` | `id` | `{…, serves_resolved}` |
| `desire_list` | `subject?`, `activity?`, `retired?` | `{desires, count}` |
| `intention_add` | `title`, `subject?`, `duration?`, `window?`, `activity?`, `location[]?`, `parties[]?`, `serves[{id, role}]?`, `cadence?`, `habit?`, `preference?`, `auto_select?`, `auto_firm?`, `stability?`, `policy?`, `reference?`, `description?`, `timestamp?`, `source?` | `{id, type, path, version, object, created, findings?}`; `habit: true` is refused, since every call here carries a harness: holding an intention as habit is the person's act in the CLI |
| `intention_edit` | `id`, any of the above, `external{system, uid}?`, `clear[]?` | `{…, previous_version, projection_changed, flags}`; `habit: false` or `clear: [habit]` brings a habit's plan back; `external` records the calendar hold the client wrote for a placed intention with no parties, needing no policy and leaving the version unchanged, and `clear: [external]` drops it; when an unretired commitment already carries the link the write is accepted and `findings` carries `hold_imported`, naming the commitment and both fixes |
| `intention_firm` | `id`, `policy?`, `source?` | `{…, previous_version, policy?, confirmed_by?, findings?}`; on a tentative terminus, a client that can ask the person puts the question to them, and `confirmed_by: elicitation` marks a firm they confirmed (see [Firming a terminus](#firming-a-terminus)) |
| `terminus_ask` | `id` | `{id, title, asked: "view"}`; shows the person the view in which they firm the terminus themselves. Writes nothing. Only for a stdio client that can show MCP App views and cannot be asked by elicitation (see [In a view](#in-a-view)) |
| `intention_retire` | `id`, `kind`, `superseded_by?` (an id, or on a terminus an array of two or more), `reason?` | `{…, retired, findings?}`; on a terminus, `fulfilled` is refused, `superseded_by` must name a terminus of the subject (or a list of distinct ones, written sorted), and only a tentative terminus you drafted may be retired. `retired.superseded_by` is a string, or an array for a split, and a split's `findings` name each dependent left resting on it (`split_terminus`) |
| `intention_show` | `id`, `now?` | `{…, serves_resolved, flags}` |
| `intention_list` | `subject?`, `activity?`, `stability?`, `recurring?`, `placed?`, `unplaced?`, `instances_of?`, `retired?`, `external?`, `external_system?` | `{intentions, count}`; `external` (a UID) finds the holder of that calendar hold, retired or not, for an importer to skip |
| `availability_add` | `subject`, `capacity`, `window`, `title?`, `activities[]?`, `location[]?`, `cadence?`, `valid_until?`, `scope?`, `description?`, `timestamp?`, `source?` | `{…, effective_valid_until, effective_valid_until_from, flags, created}` |
| `availability_renew` | `id`, `valid_until` | `{…, previous_version}` |
| `availability_supersede` | `id`, changed terms, `reason?` | `{…, created, superseded: {id, version}}` |
| `availability_retire` | `id`, `kind`, `superseded_by?`, `reason?` | `{…, retired}` |
| `availability_list` | `subject?`, `activities?`, `scope?`, `retired?`, `now?` | `{availability, count}` |
| `occurrences` | `from?`, `to?`, `recurring[]?`, `now?` | `{occurrences: [{recurring, occurrence, address, title, window, start, end, instance?, retired?, placement?}], skipped, count, range}`; writes nothing |
| `generate` | `horizon?`, `recurring[]?`, `now?` | `{created, skipped, count, range}`; refused under `intentions/0.3` |
| `resolve` | `id`, `limit?`, `step?`, `scope?`, `now?` | `{intention, candidates, candidates_considered, generated, range?, reason?, blocked_on?, no_supply?, presumed?, excluded?}` |
| `select` | `id`, `candidate` **or** `policy`, `replace?`, `scope?`, `now?` | `{resolution, intention, candidate, commitment?, replaced?, flags, policy?}` |
| `unresolved` | `subject?`, `scope?`, `now?` | `{entries: [{id, title, subject, activity?, duration?, window?, status, reason?, blocked_on?, candidates, best_rank?, range?, deadline?, timestamp}], count, counts}` |
| `commitment_import` | `event{system, uid, start, duration, recurrence_id?, title?, location?, transparent?, organizer?, attendees?, time_zone?}`, `subject?`, `commitment?`, `timestamp?`, `source?` | `{outcome, id?, object?, version?, previous_version?, intention?, flags, findings?, zone_dropped?}`; `outcome` is `created`, `updated`, `unchanged`, `recognised` (the event is an intention's own hold; nothing written) or `retired` (cancelled; stays so). Parties are mapped by rule from `organizer` and `attendees` (`{address, status?, non_participant?}`) and `calendar.addresses`. A `time_zone` the tz database knows becomes the start's `[Zone]` suffix; any other is dropped and reported as `zone_dropped{time_zone, reason}` |
| `commitment_adopt` | `id`, `intention`, `replace?`, `now?`, `source?` | `{resolution, intention, commitment, adopted, candidate, candidates_considered: 1, flags, replaced?}`; the person's selection that an imported event is the intention's occasion, made only on their word |
| `commitment_accept` / `commitment_decline` | `id`, `party?`, `source?` | `{…, previous_version, party, status, source, flags}` |
| `commitment_cancel` | `id`, `reason?`, `timestamp?`, `source?` | `{…, previous_version, cancelled, freed?}` |
| `commitment_show` | `id`, `now?` | `{…, intention_resolved, flags}` |
| `commitment_list` | `party?`, `status?`, `intention?`, `cancelled?` | `{commitments, count}` |
| `check` | `ids[]?`, `scope?`, `now?` | `{flags, count, counts}` |
| `acknowledge` | `id`, `kind`, `counterpart?`, `reason?`, `now?` | `{…, acknowledgement, flags}` |
| `bounds` | `id?`, `calendar?`, `clock?`, `timezone?`, `hemisphere?`, `now?` | `{window, timezone, hemisphere, intervals, count}` |
| `validate` | | `{findings, counts, ok}` |
| `migrate` | `check?`, `prune?` | `{format_before, format_after, objects, acknowledgements, rewritten, moved, pruned, instances_kept, version_controlled, applied}`; `prune` deletes files, so it needs an earlier call with `check` and `prune` whose list still holds |
| `workspace_status` | | root, subject, author, timezone, counts, `validate` summary, flag count (call `check` and `validate` for the details), and inside a git checkout `git.uncommitted` (read-only) |

A successful result carries that output as structured content and again as a
JSON text block after a one-line summary, since some clients (Claude Desktop
among them) show the model only the text.

Errors are tool results with `isError: true`, a text line `<code>: <message>`,
and `{"error": {"code", "message"}}` using the CLI's codes (`usage`,
`refused`, `invalid`, `not_found`, `runtime`). Every refusal the verbs make,
the tools make: a harness firming without a policy, a subject change, a cycle
in `serves`, a narrowed scope, selecting a placed intention without `replace`.
Where a write can tell that its result would warn, it accepts and reports:
`intention_add`, `intention_edit` and `intention_firm` carry `findings`, in
the shape `validate` reports, when the written intention reaches no firm
terminus of its subject (`unserved`, a warning) or is a tentative terminus
(`draft_terminus`, info), and omit the key otherwise. One class of error
never reaches a verb: each tool's `inputSchema.required`
names the parameters its verb refuses to run without (`title` on
`intention_add`; `subject`, `capacity` and `window` on `availability_add`;
`id` on every tool that takes one), and a call missing one is rejected against
the schema with a text result naming the missing property and no structured
`error`.

## Attribution

`source.harness` defaults to the connected client's name from the MCP
handshake (`claude-ai`, `claude-code`, `cursor`, …) when neither the call, the
server flags, `INTENTIONS_HARNESS`, nor `intentions.yaml` supplies one. Over
HTTP, a session whose handshake names no client (or a blank or `${…}` name)
gets `http`, so a remote caller is never taken for the person; over stdio it
stays unset, since the person started the binary. So an
act through this server is always a harness's act: `intention_firm` needs
`policy`, and `select` needs either the person's `candidate` relayed by you or
a `policy`, and the policy must be firm: a draft you wrote authorises
nothing, and the refusal names the command the person runs. A terminus is the
one thing no policy covers: draft it tentative, and only the person firms it,
in the client when it can ask them (see [Firming a terminus](#firming-a-terminus))
or in the CLI with `intentions intention firm <id>`, run with their author and
no harness. Until they do, it grounds nothing. Retiring a terminus is the
person's act in the same way: `intention_retire` refuses a firm terminus and
a draft the person wrote, and accepts only a tentative terminus you drafted.
When a reason has changed, suggest the person supersede it with a firm
terminus; to withdraw one, they set it tentative. `source.author` comes from the call, `--author`,
`INTENTIONS_AUTHOR`, or `defaults.source.author` in `intentions.yaml`; an
intention or availability with no author is refused.

**Leaving "Your URI or name" blank in the Desktop extension is safe.** Claude
Desktop substitutes `${user_config.author}` only when the field has a value;
left empty, the literal text reaches the server. An unsubstituted `${…}` in
any attribution value, whether flag, `INTENTIONS_*`, or config, is treated as
absent, so it falls through to the workspace default rather than being
recorded as the author.

## Firming a terminus

A terminus is the person's word, so no call from the model firms it. When the
client declares the MCP **elicitation** capability, the server asks the person
instead:

1. The model calls `intention_firm{id}` on a tentative terminus, with no
   `policy`, once the person has asked to firm it.
2. The server puts a form to the person through the client: "Firm the terminus
   "<title>" for <subject>?", with its description, id and any `auto_firm` or
   `auto_select` terms, and one checkbox, `firm`. The server builds the message
   from the file alone. Nothing the model passed, except the id, reaches it.
3. If the person confirms, the server writes `stability: firm` with
   `source: {author}` and nothing else, exactly what the CLI writes, and the
   result carries `confirmed_by: elicitation`. The author is the server's own
   (`--author`, `INTENTIONS_AUTHOR`, then `intentions.yaml`), never the
   call's. If they decline or cancel, nothing is written and the result is
   `refused`.
4. If the terminus changed while they were asked (edited, retitled, made a
   policy, firmed or retired elsewhere), nothing is written and the result is
   `refused`: ask again so they see it as it is now.

On protocol `2026-07-28` and later the question travels as an input request
with a signed request state (multi round-trip requests); for older clients
the server sends `elicitation/create` during the call. A client without the
capability gets the usual refusal, which says it cannot ask the person and
names the CLI command, or `terminus_ask` when the client can show a view.

### In a view

Claude Desktop declares no elicitation, but it does declare MCP Apps
(`io.modelcontextprotocol/ui`), which lets a server show a small HTML view in
the conversation. For a stdio session whose client declares MCP Apps and not
elicitation, `intention_firm`'s refusal names `terminus_ask{id}`:

1. The model calls `terminus_ask{id}`. It writes nothing; the host shows the
   view `ui://intentions/terminus-ask.html`, embedded in the binary.
2. The view calls `terminus_ask_open{id}` and shows the message the server
   built from the file, the same as the elicitation form's, with **Firm** and
   **Not now**.
3. A click calls `terminus_ask_answer{state, firm}`. The server checks the
   signed state, re-checks the terminus as in step 4 above, and writes the
   same record; the result carries `confirmed_by: view`. The view then tells
   the model the outcome.

`terminus_ask_open` and `terminus_ask_answer` are marked app-only
(`_meta.ui.visibility: ["app"]`), so the host keeps them from the model. They
are also left out of `tools/list`, and refused, for any session that cannot
show the view, so a client that ignores the marking never offers them to its
model. A state issued for the view is not accepted as an elicitation's, nor
the other way round.

Over HTTP all three tools refuse, so the view is offered only over stdio, which
is how the Desktop bundle runs. When it was written, it wasn't known whether
Claude keeps an open view's tools from the model for a remote connector. On
2026-12-29 a test server found that it did, on the web, on Desktop and on a phone.
The view still isn't offered there: in all three, Claude declares elicitation over
a remote connector, so `intention_firm` asks with the form instead.

Of the clients checked, Claude Code shows the form, as does Claude on the web over
a remote connector, and Claude Desktop shows the view for a local server; see the [README](../README.md#firming-a-terminus-from-a-client) for the
list.

The guarantee is only as strong as the client: one that answered forms itself,
or let its model call app-only tools, would defeat it. Start the server with
`--no-ask` to turn both off and keep
firming termini to the CLI, for example on a hosted server shared by
automated clients.

## Reviewing what a Desktop conversation wrote

The server never runs git. Files accumulate in the workspace folder; if that
folder is a git checkout, `workspace_status` lists what is uncommitted so the
assistant can tell you "three intentions and a resolution await review".
Committing, branching, and opening the pull request remain yours; see
[review-workflow.md](review-workflow.md).

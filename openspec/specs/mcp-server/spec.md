# MCP Server

## Purpose

`serve --mcp`: one Model Context Protocol server, optionally beside the read-only REST views of `rest-api`, bound to one workspace, over stdio or Streamable HTTP, the tool surface and its results, the harness boundary, attribution from the handshake, the instructions, prompt and conventions resource, error mapping to the CLI's codes, and write serialisation.
## Requirements
### Requirement: MCP server bound to one workspace
`intentions serve [--mcp] [--api] [--workspace <dir>] [--author] [--harness] [--model] [--http <addr>] [--http-token-file <path>]` SHALL run a server bound at startup to exactly one workspace, resolved as every verb resolves it. With `--mcp` it SHALL serve the Model Context Protocol. Without `--http` the server SHALL speak stdio, and SHALL write nothing to stdout except JSON-RPC. With `--http` it SHALL speak Streamable HTTP as *HTTP transport* requires, and SHALL write nothing to stdout. With `--api` it SHALL also serve the read-only REST views that `rest-api` defines, on the same listener. Without a workspace it SHALL exit with code 5 and a message on stderr, before speaking either transport. `serve` with neither `--mcp` nor `--api` SHALL be a usage error. So SHALL `--api` without `--http`, and `--http-token-file` without `--http`.

#### Scenario: Started in a project
- **WHEN** `intentions serve --mcp` is started in a directory whose ancestor has a `.intentions` pointer at a valid workspace
- **THEN** the server initialises over stdio and every tool operates on that workspace

#### Scenario: No workspace
- **WHEN** `intentions serve --mcp` is started with no resolvable workspace
- **THEN** the process exits with code 5 and stdout is empty

#### Scenario: No workspace over HTTP
- **WHEN** `intentions serve --mcp --http 127.0.0.1:8080` is started with no resolvable workspace
- **THEN** the process exits with code 5 without listening

#### Scenario: Neither protocol
- **WHEN** `intentions serve --http 127.0.0.1:8080` is started
- **THEN** it exits 2 with a message saying `serve` needs `--mcp` or `--api`

### Requirement: Tool surface
The server SHALL expose tools named `workspace_status`, `desire_add`, `desire_edit`, `desire_adopt`, `desire_retire`, `desire_show`, `desire_list`, `intention_add`, `intention_edit`, `intention_firm`, `intention_retire`, `intention_show`, `intention_list`, `availability_add`, `availability_renew`, `availability_supersede`, `availability_retire`, `availability_list`, `commitment_import`, `commitment_adopt`, `commitment_accept`, `commitment_decline`, `commitment_cancel`, `commitment_show`, `commitment_list`, `occurrences`, `generate`, `resolve`, `select`, `unresolved`, `check`, `acknowledge`, `bounds`, `validate`, `migrate`, and `terminus_ask`. Each tool's structured result SHALL equal the corresponding CLI verb's `--json` output, except `terminus_ask`, which has no CLI verb. The server SHALL also expose the app-only tools `terminus_ask_open` and `terminus_ask_answer`, as *A terminus is firmed in an app view* defines; they have no CLI verb and are listed only to sessions that can show the view. Every write SHALL apply the same rules and refusals as the verb. Query tools SHALL be annotated read-only and no tool destructive except `migrate`, which deletes files when asked to prune. Inputs that name a window SHALL take `{calendar, clock, relative}`; a duration SHALL be a string or `{nominal, min, max}`; `serves` a list of `{id, role}`. `desire_adopt` SHALL write the intention first and the desire's retirement second, return both, refuse a retired desire, and refuse a bare adoption naming what is missing; `desire_retire` SHALL accept `abandoned` and `superseded` and refuse `adopted`.

#### Scenario: Add, resolve, select over MCP
- **WHEN** a client calls `availability_add`, then `intention_add{title, duration: "PT90M", window: {calendar: "2026-W38"}}`, then `resolve{id}`, then `select{id, candidate: 1}`
- **THEN** the intention file carries the first candidate as its placement and the result equals `select --json`

#### Scenario: Same file either way
- **WHEN** an intention is added over MCP and an identical one through the CLI with the same timestamp
- **THEN** the two files differ only in `id` and `version`

#### Scenario: Refusal over MCP
- **WHEN** a client calls `intention_add` with `activity: "Deep Work"`
- **THEN** the result is an error with code `refused` or `invalid` naming the rule and nothing is written

#### Scenario: Adopt over MCP
- **WHEN** a client calls `desire_add{title}` then `desire_adopt{id, duration: "PT30M", window: {calendar: "2026-W40"}}`
- **THEN** the result carries `intention.id` and `desire.id`, the intention file is tentative with the title and duration, and the desire file is retired as `adopted` naming it

#### Scenario: Bare adopt over MCP
- **WHEN** a client calls `desire_adopt{id}` on a desire with an empty `serves`
- **THEN** the result is an error with code `refused` naming a why or a when, and nothing is written

#### Scenario: App-only tools are not listed to a client that can't show views
- **WHEN** a client that did not declare `io.modelcontextprotocol/ui` calls `tools/list`
- **THEN** the result includes `terminus_ask` and excludes `terminus_ask_open` and `terminus_ask_answer`

### Requirement: Unresolved tool
The server SHALL expose `unresolved{subject?, scope?, now?}` as a read-only tool whose structured result equals `intentions unresolved --json`.

#### Scenario: Unresolved over MCP
- **WHEN** a client adds an intention with a duration and a window, and one with a window only, then calls `unresolved{}`
- **THEN** the result has two entries, one `ready` and one `incomplete`, and `counts` reflects both

### Requirement: Commitment tools
The server SHALL expose `commitment_accept`, `commitment_decline`, `commitment_cancel`, `commitment_show`, `commitment_list`, `commitment_import` (taking the event object as `event`, and optional `subject` and `commitment`) and `commitment_adopt` (taking `id`, `intention`, and optional `replace`), whose structured results equal the corresponding CLI verbs' `--json` output. The answering tools SHALL be described as recording the person's own answer, never the model's inference. `commitment_adopt` SHALL be described as the person's selection, made only on their instruction.

#### Scenario: Accept over MCP
- **WHEN** a client calls `commitment_accept{id}` for a commitment listing the workspace's default subject
- **THEN** that party's status is `accepted`, the source records the client as harness, and the result equals `commitment accept --json`

#### Scenario: Cancel frees the intention
- **WHEN** a client calls `commitment_cancel{id, reason}` and then `unresolved{}`
- **THEN** the commitment is retired as cancelled and the intention it named is listed again

#### Scenario: Import over MCP
- **WHEN** a client calls `commitment_import{event}` for a new event
- **THEN** the outcome is `created` and the result equals `commitment import --json` for the same event

#### Scenario: Adopt over MCP
- **WHEN** a client calls `commitment_adopt{id, intention}`
- **THEN** the source records the client as harness, the record's `selector` is `person`, and the result equals `commitment adopt --json`

### Requirement: The harness boundary holds
`intention_firm` and `select` with `policy` SHALL require, for a source carrying a harness, an active, firm terminus of the subject carrying the matching condition that the intention satisfies, exactly as the CLI does. A tentative policy SHALL be an error result naming the draft and the command by which the person firms it.

A client identifying itself in `initialize` is a harness unless the call names an author with no harness. `intention_firm` without `policy` from a harness SHALL be an error result, except for a terminus confirmed by the person as below or in an app view as *A terminus is firmed in an app view* defines.

**Refusals on a terminus.** When the intention is a terminus, `intention_firm` SHALL refuse:
- any call naming a `policy`;
- any call whose source carries a harness, except by elicitation as below.

**Firming a terminus by elicitation.** The server SHALL ask the person to confirm only when all of the following hold:
- the session's client declared the `elicitation` capability in `initialize`;
- the server was not started with `--no-ask`;
- the terminus exists, is tentative and is not retired;
- the call names no `policy`.

Before asking, the server SHALL resolve the person's author from its own configuration only: `--author`, then `INTENTIONS_AUTHOR`, then `intentions.yaml` `defaults.source.author`. It SHALL NOT use the call's `source.author`. With no author configured, it SHALL refuse without asking.

**The request:**
- It SHALL be a form elicitation: an input request in the tool result, with a request state, for a client on a protocol version with multi round-trip requests, and `elicitation/create` otherwise. Its message SHALL be built by the server from the terminus's file: its title, its description if any, its subject, its id, and its `auto_firm` and `auto_select` terms if any. It SHALL contain nothing taken from the call apart from the id.
- Its schema SHALL be a single required boolean property, `firm`.
- It SHALL be sent without holding the write lock.
- The request state SHALL be signed by the server, and a retry whose state the server did not issue for that id SHALL be refused with code `refused`, writing nothing.

**The outcome:**
- **Accepted with `firm: true`:** under the write lock, the server SHALL reload the workspace. It SHALL write `stability: firm`, a fresh `timestamp`, and `source` carrying only the resolved author: no harness, no model, and no `firmed_under`. It writes only when the terminus still exists, is still tentative, is not retired, and its version and the message built from it equal those shown to the person. Otherwise it SHALL write nothing and return an error result with code `refused` saying the terminus changed while the person was asked.
- **Declined, cancelled, or accepted with `firm` not `true`:** the result SHALL be an error result with code `refused` saying the person did not confirm, and nothing SHALL be written.
- **The request fails:** the call SHALL fail, and nothing SHALL be written.

A successful result SHALL equal the CLI's `intentions intention firm --json` for the same act, plus `"confirmed_by": "elicitation"`.

When elicitation does not apply, every refusal SHALL be as before. A refusal for a client without the capability SHALL say that this client cannot ask the person by elicitation. When the session can show the app view (*A terminus is firmed in an app view*), the refusal SHALL name `terminus_ask{id}`; otherwise it SHALL name the CLI command.

**Descriptions.** The tool's description SHALL say that a terminus is firmed only by the person: in the client, when it can ask them, which the call triggers; through `terminus_ask` when the refusal names it; otherwise in the CLI. It SHALL also say never to call it because the person sounds sure, but only when they have asked for it.

#### Scenario: Client firms without a policy
- **WHEN** a client identifying as `claude-ai` calls `intention_firm{id}` with no `policy` on an intention that is not a terminus
- **THEN** the result is an error with code `refused`, and the file is unchanged

#### Scenario: Client firms under a policy
- **WHEN** the same client calls `intention_firm{id, policy: <firm terminus id>}` and the condition holds
- **THEN** the file carries `stability: firm`, `firmed_under: <terminus id>`, and `source.harness: claude-ai`

#### Scenario: Client firms under a draft
- **WHEN** the same client calls `intention_firm{id, policy: <tentative terminus id>}`
- **THEN** the result is an error with code `refused` naming the draft and the person's command, and the file is unchanged

#### Scenario: Client selects under a draft
- **WHEN** the same client calls `select{id, policy: <tentative terminus id>}`
- **THEN** the result is an error with code `refused`, and nothing is written

#### Scenario: Client firms a terminus under a policy
- **WHEN** the same client calls `intention_firm{id: <terminus id>, policy: <policy id>}`
- **THEN** the result is an error with code `refused` saying no policy applies to a terminus, no elicitation is sent, and the file is unchanged

#### Scenario: A client that cannot ask the person
- **WHEN** a client that did not declare `elicitation` calls `intention_firm{id: <terminus id>, source: {author: <uri>}}`
- **THEN** the result is an error with code `refused` saying this client cannot ask the person and naming the CLI command, and the file is unchanged

#### Scenario: The person confirms
- **WHEN** a client declaring `elicitation` calls `intention_firm{id: <tentative terminus id>}` on a server with `--author <person>`, and the person accepts with `firm: true`
- **THEN** the file carries `stability: firm`, `source.author: <person>`, and no `source.harness`, `source.model` or `firmed_under`; the result carries `confirmed_by: elicitation`; and `validate` reports nothing about it

#### Scenario: The person declines
- **WHEN** the same call is made and the person declines or cancels
- **THEN** the result is an error with code `refused` saying the person did not confirm, and the file is unchanged

#### Scenario: The call's author is not used
- **WHEN** a client declaring `elicitation` calls `intention_firm{id: <terminus id>, source: {author: <someone>}}` on a server with no author configured
- **THEN** the result is an error with code `refused` naming the missing author, no elicitation is sent, and the file is unchanged

#### Scenario: The terminus changes while the person is asked
- **WHEN** the terminus is edited or firmed by another session between the request and the person's acceptance
- **THEN** nothing is written, and the result is an error with code `refused` saying the terminus changed

#### Scenario: A confirmation the server never asked for
- **WHEN** a client retries `intention_firm{id: <terminus id>}` with an accepting answer and a request state the server did not issue
- **THEN** the result is an error with code `refused`, and the file is unchanged

#### Scenario: A policy's terms are shown
- **WHEN** a client declaring `elicitation` calls `intention_firm{id}` on a tentative terminus carrying `auto_firm: {max_duration: PT30M}`
- **THEN** the message states those terms

#### Scenario: Elicitation turned off
- **WHEN** the server runs with `--no-ask` and a client declaring `elicitation` calls `intention_firm{id: <terminus id>}`
- **THEN** no elicitation is sent, and the result is today's refusal

#### Scenario: The message comes from the file
- **WHEN** a client calls `intention_firm{id: <terminus id>}` while its other arguments carry arbitrary text
- **THEN** the elicitation message contains the terminus's title, subject and id from its file, and none of that text

#### Scenario: A client that can show the view but not elicit
- **WHEN** a stdio client that declared `io.modelcontextprotocol/ui` and not `elicitation` calls `intention_firm{id: <tentative terminus id>}`
- **THEN** the result is an error with code `refused` naming `terminus_ask`, and the file is unchanged

### Requirement: A terminus is firmed in an app view
The server SHALL let the person firm a terminus through an MCP App view when all of the following hold:
- the session is over stdio;
- its client declared the `io.modelcontextprotocol/ui` extension with the MIME type `text/html;profile=mcp-app`, and did not declare `elicitation`;
- the server was not started with `--no-ask`.

A session meeting all of these *can show the view*. For any other session, the three tools below SHALL refuse with code `refused`, saying how the person can firm the terminus instead (`intention_firm` for a client that can be asked by elicitation, otherwise the CLI command), and SHALL write nothing.

**The view.** The server SHALL serve one resource, `ui://intentions/terminus-ask.html`, with MIME type `text/html;profile=mcp-app`, embedded in the binary. It SHALL show the message `terminus_ask_open` returns, with a button to firm and a button to decline. After an answer it SHALL tell the host the outcome with `ui/update-model-context`.

**`terminus_ask{id}`** SHALL be listed to the model and SHALL declare `_meta.ui.resourceUri` naming the view. It SHALL write nothing. It SHALL refuse with code `refused` when:
- the intention is not a terminus, or is retired, or is already firm;
- no author is configured, resolved as *The harness boundary holds* defines.

Otherwise its result SHALL say that the person has been shown whether to firm the terminus, name it, and tell the model to wait for their answer. It SHALL carry no request state. Its description SHALL say to call it only when the person has asked to firm a terminus, never because they sound sure.

**`terminus_ask_open{id}`** and **`terminus_ask_answer{state, firm}`** SHALL declare `_meta.ui.visibility: ["app"]`. `tools/list` SHALL omit both for a session that cannot show the view, and SHALL mark its result `cacheScope: "private"`.

`terminus_ask_open{id}`, under the write lock, SHALL apply the same checks as `terminus_ask`. It SHALL then return:
- `message`, built from the terminus's file exactly as the elicitation message is;
- `state`, a request state signed by the server holding the id, the version, a digest of the message, and the purpose `view`.

A terminus that is already firm SHALL be reported as such, with no state.

`terminus_ask_answer{state, firm}`, under the write lock:
- SHALL refuse with code `refused`, writing nothing, when the state was not issued by this server process or its purpose is not `view`;
- SHALL write nothing and say the person did not confirm when `firm` is not `true`;
- SHALL otherwise reload the workspace and write `stability: firm`, a fresh `timestamp`, and `source` carrying only the resolved author, with no harness, no model, and no `firmed_under`. It writes only when the terminus still exists, is tentative, is not retired, and its version and the message built from it equal the state's. Otherwise it SHALL refuse with code `refused`, saying the terminus changed after the person was shown it.

A successful result SHALL equal the CLI's `intentions intention firm --json` for the same act, plus `"confirmed_by": "view"`.

A request state issued for elicitation SHALL NOT be accepted by `terminus_ask_answer`, and a state issued by `terminus_ask_open` SHALL NOT be accepted as an elicitation's request state.

#### Scenario: The person firms in the view
- **WHEN** a stdio client that can show the view calls `terminus_ask{id: <tentative terminus id>}` on a server with `--author <person>`, then `terminus_ask_open{id}`, then `terminus_ask_answer{state, firm: true}` with the returned state
- **THEN** the file carries `stability: firm`, `source.author: <person>`, and no `source.harness`, `source.model` or `firmed_under`; the result carries `confirmed_by: view`; and `validate` reports nothing about it

#### Scenario: Asking writes nothing
- **WHEN** a client that can show the view calls `terminus_ask{id: <tentative terminus id>}`
- **THEN** the result names the terminus and carries no request state, and the file is unchanged

#### Scenario: The person declines in the view
- **WHEN** the view calls `terminus_ask_answer{state, firm: false}`
- **THEN** the result says the person did not confirm, and the file is unchanged

#### Scenario: A state the server never issued
- **WHEN** `terminus_ask_answer` is called with a state that is altered, from another server process, or issued for elicitation
- **THEN** the result is an error with code `refused`, and the file is unchanged

#### Scenario: The terminus changes after the view opens
- **WHEN** the terminus is retitled, made a policy, or firmed by another session between `terminus_ask_open` and `terminus_ask_answer`
- **THEN** the result is an error with code `refused` saying the terminus changed, and the file is unchanged

#### Scenario: The message comes from the file
- **WHEN** `terminus_ask_open{id}` is called for a terminus carrying `auto_firm` terms
- **THEN** the message contains the terminus's title, subject, id and those terms, from its file

#### Scenario: A client that can't show views
- **WHEN** a client that did not declare `io.modelcontextprotocol/ui` calls `terminus_ask_open{id}` or `terminus_ask_answer{state, firm: true}`
- **THEN** the result is an error with code `refused`, and nothing is written

#### Scenario: A client that can elicit
- **WHEN** a client that declared both `elicitation` and `io.modelcontextprotocol/ui` calls `terminus_ask{id}`
- **THEN** the result is an error with code `refused` naming `intention_firm`, and nothing is written

#### Scenario: Asking turned off
- **WHEN** the server runs with `--no-ask` and a client that declared `io.modelcontextprotocol/ui` calls `terminus_ask{id}`
- **THEN** the result is an error with code `refused` naming the CLI command, and nothing is written

#### Scenario: Not a terminus, or no author
- **WHEN** a client that can show the view calls `terminus_ask{id}` on an intention that is not a terminus, or on a server with no author configured
- **THEN** the result is an error with code `refused`, and the view's `terminus_ask_open` refuses the same way

### Requirement: Attribution from the handshake
For each session the server SHALL default `source.harness` to the client's `clientInfo.name` when no harness is supplied by the call, server flags, environment, or `intentions.yaml`. `author` SHALL default from the call, `--author`, `INTENTIONS_AUTHOR`, then `intentions.yaml`. An attribution value or workspace path that is an unsubstituted `${…}` placeholder SHALL be treated as absent.

#### Scenario: Harness from the handshake
- **WHEN** a client identifying as `claude-ai` calls `intention_add` with no `source`
- **THEN** the intention carries `source.author` from the workspace default and `source.harness: claude-ai`

#### Scenario: Call overrides handshake
- **WHEN** the same client passes `source: {harness: "other"}`
- **THEN** the intention records `harness: other`

#### Scenario: Blank Desktop field
- **WHEN** the server is started with `--author '${user_config.author}'`
- **THEN** the author falls through to `intentions.yaml`

### Requirement: Results carry their data as text
A successful tool result SHALL carry, after its one-line summary text block, a second text block holding its structured content as JSON, so that a client which passes the model only text content still passes the data.

#### Scenario: Listing in a text-only client
- **WHEN** `intention_list` returns one intention
- **THEN** the first text block is `1 intentions` and the second parses as JSON equal to the structured content, naming that intention's id

### Requirement: Errors are tool results with CLI codes
A domain failure SHALL be returned as a tool result with `isError: true`, a text block `<code>: <message>`, and structured `{"error": {"code", "message"}}` using the CLI's error codes (`usage`, `refused`, `invalid`, `not_found`, `check_failed`, `runtime`). Protocol-level failures only SHALL be JSON-RPC errors.

#### Scenario: Unknown id
- **WHEN** `intention_show{id: "int_nope"}` is called
- **THEN** the result has `isError: true` and `error.code: "not_found"`

### Requirement: Instructions, prompt, and conventions resource
The `initialize` response SHALL include `instructions`, consisting of:
- a header naming the bound workspace root and its default subject;
- a line saying tool names are this implementation's and results equal the CLI's `--json`;
- the body of every skill in the embedded skill set, in set order (`intentions` first, then `intentions-calendar`);
- when `intentions.md` exists, its content under a heading naming the file.

The conventions content SHALL be delivered to at least 16 KiB of UTF-8, cut only on a character boundary, and followed by a note when truncated. A prompt named `intentions-discipline` SHALL return the same text. When `intentions.md` is readable at startup it SHALL be listed as an MCP resource with a `file://` URI, `name` `intentions.md` and `mimeType` `text/markdown`, read from disk at request time.

#### Scenario: Instructions present
- **WHEN** a client initialises
- **THEN** `instructions` contains the workspace root and the phrase "List before you add"

#### Scenario: Every skill body is carried
- **WHEN** a client initialises
- **THEN** `instructions` contains the `intentions` body followed by the `intentions-calendar` body, both before any conventions heading

#### Scenario: Conventions delivered and readable
- **WHEN** the workspace root holds `intentions.md` and a client initialises, lists resources, and reads the one named `intentions.md`
- **THEN** `instructions` contains a heading naming `intentions.md` followed by its content after the skill bodies, the listing has exactly one resource, and its content equals the file's current bytes

#### Scenario: Truncation on a character boundary
- **WHEN** `intentions.md` is longer than 16 KiB and a multi-byte character straddles the mark
- **THEN** the delivered text is valid UTF-8, at least 16 KiB, contains the whole character, and ends with a note naming the file

### Requirement: Concurrent writes keep the index consistent
Mutating tools SHALL be serialised by a server-wide lock.

#### Scenario: Parallel adds
- **WHEN** twenty `intention_add` calls run concurrently
- **THEN** twenty intention files exist and `index --check` passes

### Requirement: Write tools report what they accepted with a warning
`intention_add`, `intention_edit` and `intention_firm` SHALL carry `findings` in their structured result exactly as the CLI verbs do: a list of `{severity, code, id, message}` present when the written intention is unserved (code `unserved`, severity `warning`) or is a tentative terminus (code `draft_terminus`, severity `info`), and absent otherwise. The tool descriptions SHALL say that an intention that is not a terminus should serve one, and that a terminus is firmed only by the person.

#### Scenario: Unserved write over MCP
- **WHEN** a client identifying as `claude-ai` calls `intention_add{title, duration, window}` in a workspace holding no firm terminus of the subject
- **THEN** the file is written, the result is not an error, and its structured content carries `findings` with one `unserved` entry naming the new id

#### Scenario: Draft terminus over MCP
- **WHEN** the same client calls `intention_add{title}` with no window, duration or serves
- **THEN** the write is accepted tentative and the result carries a `draft_terminus` finding at info level

### Requirement: Migrate tool
`migrate` SHALL take `check?` and `prune?` and SHALL do what `intentions migrate [--check] [--prune]` does with the same result and refusals, so that a harness can report what a migration would change and the person can run it. Because a tool has one result, a call with `prune` and without `check` SHALL be refused, writing nothing, unless an earlier call in the same server with both listed exactly the instances it would delete.

#### Scenario: Migrate check over MCP
- **WHEN** a client calls `migrate{check: true}` on a 0.1 workspace
- **THEN** the result lists what would change and no file is modified

#### Scenario: Prune before its list
- **WHEN** a client calls `migrate{prune: true}` without having called it with `check`
- **THEN** the result is an error with code `refused` and no file is modified

### Requirement: intention_retire guards termini
`intention_retire` on a terminus SHALL apply the same refusals as `intentions intention retire`, as error results with code `refused` and nothing written: the kind `fulfilled`; a `superseded_by`, or any entry of a list, that is not a terminus of the same subject; a list with a repeated entry; a call whose source carries a harness, unless the terminus is tentative and its own `source` carries a harness; and any retirement that would leave a served intention with no firm terminus, naming those intentions and the alternatives, `intention_edit` with `stability: tentative` or supersession by one or more termini, at least one of them firm. `superseded_by` SHALL accept a string or an array of strings; an array of one SHALL be written as an id, an array of two or more SHALL be written sorted by id, and an array on anything but a terminus SHALL be refused. A result that leaves dependents resting on a split SHALL carry the `split_terminus` finding for each of them, as the CLI's does. `desire_retire` and `availability_supersede` SHALL take a single id only. Since every call through this server carries the client as harness, a firm terminus and a person's draft are never retired through it, and the tool's description SHALL say that a terminus admits `abandoned` and `superseded` only that a firm terminus is the person's to retire in the CLI, and that a terminus may be superseded by several.

#### Scenario: Client retires a firm terminus
- **WHEN** a client identifying as `claude-ai` calls `intention_retire{id, kind: abandoned}` on a firm terminus
- **THEN** the result is an error with code `refused` naming the act as the person's, and the file is unchanged

#### Scenario: Client withdraws its own draft
- **WHEN** the same client calls `intention_retire{id, kind: abandoned}` on a tentative terminus whose `source` carries a harness
- **THEN** the file carries the `retired` record

#### Scenario: Client and a person's draft
- **WHEN** the same client calls `intention_retire` on a tentative terminus whose own `source` carries no harness
- **THEN** the result is an error with code `refused`

#### Scenario: Client fulfils a terminus
- **WHEN** the same client calls `intention_retire{id, kind: fulfilled}` on a tentative terminus it drafted
- **THEN** the result is an error with code `refused` naming `abandoned` and `superseded`

#### Scenario: Client splits its own draft
- **WHEN** the same client calls `intention_retire{id, kind: superseded, superseded_by: [int_V, int_U]}` on a tentative terminus it drafted, int_U and int_V termini of the subject
- **THEN** the file carries `superseded_by: [int_U, int_V]` and the result's `retired.superseded_by` is that array

#### Scenario: Array on a non-terminus
- **WHEN** the same client calls `intention_retire` with `superseded_by` an array on an intention with a window
- **THEN** the result is an error with code `refused` and the file is unchanged

### Requirement: intention_add and intention_edit carry habit
`intention_add` and `intention_edit` SHALL accept an optional boolean `habit`, and `intention_edit` SHALL accept `habit` in `clear`. `habit: true` that sets the field SHALL be an error result with code `refused` when the call's source carries a harness, whatever `policy` it names, naming the act as the person's; since every call through this server carries the client as harness, habituation is never done through it, and the tools' descriptions SHALL say the harness may suggest habituation and the person sets it in the CLI. `habit: false` or `clear: [habit]` SHALL clear it from any source. In a 0.1 workspace setting it SHALL be refused naming `migrate`. Results SHALL equal the CLI's.

#### Scenario: Client habituates
- **WHEN** a client identifying as `claude-ai` calls `intention_edit{id, habit: true}` on a recurring intention
- **THEN** the result is an error with code `refused` naming the act as the person's, and the file is unchanged

#### Scenario: Client reverts
- **WHEN** the same client calls `intention_edit{id, habit: false}` on a habit
- **THEN** the file no longer carries `habit` and its version changes

#### Scenario: Unresolved omits dormant instances
- **WHEN** the only unplaced intentions are instances of a habit and the client calls `unresolved{}`
- **THEN** the result has no entries

### Requirement: intention_edit and intention_list carry the hold link
`intention_edit` SHALL accept `external: {system, uid}` and SHALL accept `external` in `clear`, with the same refusals as the CLI (`hold_unplaced`, `hold_with_parties`, `hold_gains_parties`, `hold_duplicate`). It SHALL accept the write from the client harness without a policy, and SHALL leave the intention's `source` unchanged. `intention_add` SHALL NOT take `external`. `intention_list` SHALL accept `external` (a UID) and `external_system`, matching retired intentions as well. The tool descriptions SHALL say that the client records the hold it wrote, that no policy is needed, and that the version does not change.

#### Scenario: Client records a hold
- **WHEN** a client calls `intention_edit` with `id: int_A` and `external: {system: icalendar, uid: abc-123@cal.example}` on a placed, person-firmed intention with no `parties`
- **THEN** the result carries the link and int_A's version and `source` are unchanged

#### Scenario: Client looks up its hold before importing
- **WHEN** a client calls `intention_list` with `external: abc-123@cal.example`
- **THEN** the result lists the intention carrying that link, whether or not it is retired

### Requirement: HTTP transport
With `--http <addr>`, where `addr` is `host:port` and a missing host means every interface, the server SHALL serve MCP Streamable HTTP at the path `/mcp`. Every session SHALL be served by the one server bound to the workspace. Tools, results, errors, instructions, prompts and resources SHALL be identical to those over stdio, and every write SHALL apply the same rules and refusals. Other paths SHALL return 404, except `/healthz`. On startup the server SHALL write to stderr the version, the workspace root, the address it listens on, and whether a token is required.

#### Scenario: The same result over both transports
- **WHEN** one client calls `intention_list` over stdio and another calls it over HTTP, on the same workspace
- **THEN** both results equal `intentions list --json`

#### Scenario: Unknown path
- **WHEN** a request is sent to `/` on a server started with `--http`
- **THEN** the response is 404

### Requirement: HTTP requires a token off loopback
The token SHALL be read from `INTENTIONS_HTTP_TOKEN`, or from the file named by `--http-token-file`, whose contents with surrounding whitespace trimmed are the token. The file SHALL win when both are set, even when its trimmed contents are empty, and a file that cannot be read SHALL be a usage error. An empty token SHALL count as none. When a token is configured, every request to `/mcp` SHALL carry `Authorization: Bearer <token>`. The comparison SHALL be in constant time. A request without the token, or with a different one, SHALL get 401 and SHALL not reach the server. When no token is configured, the server SHALL listen only if `addr`'s host is `127.0.0.1`, `::1` or `localhost`. Otherwise it SHALL exit with a usage error before listening.

#### Scenario: Missing token
- **WHEN** a server started with `INTENTIONS_HTTP_TOKEN=s3cret --http :8080` receives an `initialize` request with no `Authorization` header
- **THEN** the response is 401 and no session is created

#### Scenario: Correct token
- **WHEN** the same server receives `initialize` with `Authorization: Bearer s3cret`
- **THEN** a session is created and the tools are listed as over stdio

#### Scenario: Tokenless on all interfaces
- **WHEN** `intentions serve --mcp --http :8080` is started with no token configured
- **THEN** it exits with a usage error saying a token is required off loopback, and does not listen

#### Scenario: Tokenless on loopback
- **WHEN** `intentions serve --mcp --http 127.0.0.1:8080` is started with no token configured
- **THEN** it listens, and serves requests without an `Authorization` header

### Requirement: Health endpoint
`GET /healthz` SHALL return 200 with a JSON body `{"status": "ok", "version": <version>}` once the workspace is loaded and the listener is up. It SHALL not require the token, and SHALL reveal no workspace content, path or configuration.

#### Scenario: Readiness probe
- **WHEN** a container platform sends `GET /healthz` without a token to a server started with a token
- **THEN** the response is 200 with `status: ok` and the binary's version, and nothing else

### Requirement: HTTP sessions share one workspace and one write lock
Concurrent HTTP sessions SHALL share the server-wide lock that serialises mutating tools, so that writes from different sessions never interleave load, write and index update. Each session SHALL take its attribution defaults from its own `initialize`, as *Attribution from the handshake* requires.

#### Scenario: Parallel adds from two sessions
- **WHEN** two HTTP sessions each issue ten `intention_add` calls concurrently
- **THEN** twenty intention files exist and `intentions index --check` passes

#### Scenario: Each session's own harness
- **WHEN** a session whose client is named `executive` and a session whose client is named `backend` each add an intention with no `source`
- **THEN** the intentions carry `source.harness: executive` and `source.harness: backend` respectively

### Requirement: A remote session is never the person
Over HTTP, when no harness is supplied by the call, server flags, environment or `intentions.yaml`, and the session's `initialize` carries no `clientInfo.name`, `source.harness` SHALL default to `http`. A name that is blank or an unsubstituted `${…}` placeholder SHALL count as none. Every call through such a session SHALL therefore carry a harness for *The harness boundary holds*. Over stdio the existing default SHALL be unchanged.

A session reaches the person's act only by the elicitation that *The harness boundary holds* defines or, over stdio only, by the app view that *A terminus is firmed in an app view* defines. The answer then comes from the client's user, and the author from the server's configuration. An HTTP session SHALL NOT be asked through an app view: `terminus_ask`, `terminus_ask_open` and `terminus_ask_answer` SHALL refuse with code `refused`.

#### Scenario: Nameless remote client adds
- **WHEN** an HTTP session whose `initialize` has an empty `clientInfo.name` calls `intention_add` with no `source`, in a workspace with no default harness
- **THEN** the intention is written with `source.harness: http`

#### Scenario: Blank client name
- **WHEN** an HTTP session whose `initialize` has `clientInfo.name` `"   "` calls `intention_add` with no `source`, in a workspace with no default harness
- **THEN** the intention is written with `source.harness: http`

#### Scenario: Nameless remote client cannot firm a terminus without asking
- **WHEN** the same session, which declared no `elicitation`, calls `intention_firm{id: <terminus id>, source: {author: <uri>}}`
- **THEN** the result is an error with code `refused`, because the session carries the harness `http`, and the file is unchanged

#### Scenario: A remote session cannot ask through a view
- **WHEN** an HTTP session that declared `io.modelcontextprotocol/ui` calls `terminus_ask{id: <terminus id>}`
- **THEN** the result is an error with code `refused`, and the file is unchanged

### Requirement: Clean shutdown over HTTP
On SIGTERM or SIGINT, a server speaking HTTP SHALL stop accepting new connections. It SHALL let requests in flight finish for up to 30 seconds, then exit 0. A mutating call that has started SHALL either complete, or leave the workspace as it was before the call.

#### Scenario: Terminated during a write
- **WHEN** SIGTERM arrives while an `intention_add` call is in flight
- **THEN** the call completes, its intention file and index entry are written, and the process exits 0


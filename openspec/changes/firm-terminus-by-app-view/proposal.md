## Why

`firm-terminus-by-elicitation` lets the person firm a terminus from a client that can ask them directly. Claude Desktop can't: in local agent mode it declares no `elicitation` capability, so a Desktop-only person still can't firm a terminus, and everything they draft stays `unserved`. Giving them a setup-time or settings-field workaround would add a second way to write termini rather than letting them firm one where they already are.

Desktop does declare MCP Apps (`io.modelcontextprotocol/ui`, `text/html;profile=mcp-app`). A spike on 2026-12-07 (Desktop, local agent mode, protocol 2025-11-25, stdio) showed it is a channel that isn't the model:
- a tool marked app-only (`_meta.ui.visibility: ["app"]`) is not listed to the model, and the model's attempts to call it are refused before reaching the server;
- a tool carrying `_meta.ui.resourceUri` makes Desktop render the server's view in the conversation;
- the view can call app-only tools, and a click on its button reached the server;
- the tool result's `_meta` is not passed to the view, so anything the view needs must come from an app-only tool;
- Desktop offers the view `updateModelContext` and `message`.

One caveat came up: Desktop has an "App view tool list" through which the model can reach an open view's tools. It refused for the local connector ("Tools inside widgets from local connectors can't be called from chat"), so for a remote connector the model may be able to call app-only tools.

## What Changes

- **New model-visible tool `terminus_ask{id}`.** It carries `_meta.ui.resourceUri` pointing to the confirmation view. On a tentative, unretired terminus, with an author configured, it returns a result telling the model the person has been shown the question and to wait. It writes nothing.
- **New app-only tools, never listed to the model:**
  - `terminus_ask_open{id}`, called by the view when it opens: returns the message the server built from the terminus's file and a signed request state (id, version, message digest, purpose);
  - `terminus_ask_answer{state, firm}`, called by the view's buttons: verifies the state, reloads under the write lock, re-checks the terminus, and writes `stability: firm` with `source: {author}`, exactly what the CLI writes.
- **The view** is a single HTML resource embedded in the binary (`ui://intentions/terminus-ask.html`). It shows the server's message with **Firm** and **Not now** buttons and, after an answer, tells the model the outcome through `ui/update-model-context`.
- **Where it applies:** sessions over stdio whose client declared the `io.modelcontextprotocol/ui` extension with `text/html;profile=mcp-app`. Elsewhere the three tools refuse, and the app-only tools are left out of `tools/list` for sessions that didn't declare the extension, so a client that ignores visibility never shows them to its model.
- **`intention_firm` on a terminus** from a client that can't be asked by elicitation but can show the view refuses as today, naming `terminus_ask` instead of the CLI command. A client that can do both is asked by elicitation.
- **`--no-ask`** turns off asking the person through the client, by elicitation or by the view.
- **Unchanged:**
  - the format, `validate`, `model.CheckFirm` and the CLI;
  - HTTP sessions, which keep today's refusal until a remote host is shown to keep app-only tools from the model;
  - firming non-terminus intentions, which still needs a policy from a harness.

This change builds on `firm-terminus-by-elicitation` (its signed request state, `firmMessage`, `personAuthor` and `writeFirm`) and archives after it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `mcp-server`:
  - *Tool surface* gains `terminus_ask` and the two app-only tools, which have no CLI verb.
  - *The harness boundary holds* names `terminus_ask` in the refusal for a client that can show the view, and admits the act written by `terminus_ask_answer`.
  - *A remote session is never the person* states that HTTP sessions are not asked through a view.
  - New requirement *A terminus is firmed in an app view*.

## Impact

- **Code:**
  - `internal/mcp/tools_terminus_ask.go` (new): the three tools;
  - `internal/mcp/terminus_ask.html` (new, embedded): the view;
  - `internal/mcp/server.go`: the UI capability check, the resource, and per-session filtering of app-only tools in `tools/list`;
  - `internal/mcp/state.go`: a `purpose` field in the signed state so an elicitation state and a view state can't stand in for each other;
  - `internal/mcp/tools_intention.go`: the refusal text naming `terminus_ask`.
- **Dependencies:** none. `go-sdk` v1.7.0 carries `_meta` on tools and results and serves resources; MCP Apps is a host extension over those, and the view speaks its postMessage protocol without a library.
- **Clients:** checked in Claude Desktop local agent mode over stdio, which is how the `.mcpb` bundle runs. claude.ai and remote connectors are not covered.
- **Docs:** the skill and its installed copy, README (*Firming a terminus from a client*), `docs/mcp.md`, CHANGELOG.
- **Other repos:** `intentions-knowledge` gains claims for the spike results. particulars-cli and episodes-cli are unaffected.

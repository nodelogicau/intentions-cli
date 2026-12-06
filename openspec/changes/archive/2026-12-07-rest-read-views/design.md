## Context

particulars-cli added read-only REST views (its change `rest-read-views`). It also set conventions meant to carry over to the sibling stores. In particulars the REST handlers and the MCP tools call a shared view layer.

intentions-cli's MCP read tools are typed handlers over the graph, and each builds its own result. Its HTTP plumbing in `internal/mcp/http.go` is the same as particulars' was before that change.

## Goals / Non-Goals

**Goals:**
- A plain HTTP client gets every read the executive gets, with the same values.
- The conventions are particulars-cli's, unchanged, so one client library serves all three stores.
- One process serves `/mcp` and `/api/v1/` over one workspace.

**Non-Goals:**
- Writes over REST.
- Pagination, change feeds and a graph cache.
- Reconciling the places where an MCP tool's result differs from the CLI's `--json` (see Risks).

## Decisions

**Views call the read-only tools in-process.**
- `mcp.Server.CallRead(ctx, tool, args)` opens one in-memory MCP session to the server on first use and lists which tools are annotated read-only. It then calls the named tool through that session and returns its structured result.
- Calling a tool that is not read-only is refused before it runs, so no route can write.
- A view's value is therefore the tool's value by construction, with no third copy of any result and no refactor of the tool handlers.
- A shared view layer like particulars' was rejected here. It would mean rewriting twelve handlers to gain nothing the session doesn't already give.
- The cost is JSON encoding through the in-memory transport, which is small next to loading the workspace.

**A route table maps HTTP to tool arguments.** Each route names its tool, and its path wildcards fill the arguments of the same name. Each query parameter declares its kind (text, boolean or integer), whether it repeats, and the argument it fills: `/flags?id=a&id=b` fills `check`'s `ids`. Parameters are parsed strictly before the call, so a typo is a 400 that names it, never a silently ignored filter.

**Errors come from the tool.** An error result carries `{"error": {"code", "message"}}`, which becomes the body. The code maps to a status: `usage` and `invalid` → 400, `not_found` → 404, anything else → 500. If the SDK rejects arguments against a tool's input schema, the tool never runs, and the result is a `usage` error. A failure to make the call at all is a 500 `runtime` error.

**`internal/serve` owns the listener**, ported from particulars-cli with the realm `intentions`. It holds the bearer check with a JSON 401 for `/api/`, the loopback-`Host` guard for a tokenless `/api/`, `/healthz`, stream ending and graceful shutdown. `mcp.HTTPHandler` and `RunHTTP` remain as wrappers, and the existing HTTP tests pass unchanged.

**Routes are nouns.**
- The routes are `/intentions`, `/desires`, `/availability`, `/commitments`, `/unresolved`, `/flags` (the `check` tool), `/bounds`, `/validation` and `/status`.
- There is no `/availability/{id}`, because there is no read-only availability show tool. It can be added if one is.

**ETag, caching and OpenAPI** follow particulars:
- the ETag is SHA-256 of the body, truncated to 32 hex characters;
- `Cache-Control: no-cache`;
- 304 on a match;
- `openapi.json` is embedded, and a test holds its `paths` equal to the route table.

## Risks / Trade-offs

- [Some tool results differ from the CLI's `--json`] → `desire_list` returns the bare objects, while `desire list --json` wraps each one. `availability_list` adds `effective_valid_until`, which `availability list --json` lacks. The REST contract is the tool's result, which the tests pin. Reconciling the CLI and MCP shapes is a separate fix.
- [Every request reloads the workspace] → This is acceptable for one person's workspace, and MCP does the same. The ETag saves transfer, not server work.
- [Views depend on the clock (`unresolved`, `flags`, `availability` horizons)] → Such a view of an unchanged workspace can still change over time. The ETag follows the body, so it stays correct. A `now` parameter pins the instant.

## Migration Plan

Nothing to migrate. `serve --mcp` behaves as before. Release as a minor version.

## Why

The executive's architecture (nodelogicau/executive ADR 0006) has two kinds of client for each memory store. The executive reasons and calls memory over MCP. The planning app's backend calls memory over REST for deterministic reads such as lists and timelines, without paying for a model. particulars-cli now serves read-only REST views beside `/mcp`. intentions-cli should serve its reads the same way, with the same conventions, so the app talks to all three stores alike.

## What Changes

- `serve --api` serves read-only REST views under `/api/v1/` on the `--http` listener, beside `/mcp` or alone.
- Twelve views: intentions, desires and commitments (list and one by id), availability, unresolved, flags, bounds, validation and status.
- Each view calls the matching read-only MCP tool in-process, so its value is that tool's structured result by construction.
- The conventions are particulars-cli's:
  - `GET` and `HEAD` only;
  - strict query parameters;
  - `{"error": {"code", "message"}}` with the CLI's codes mapped to statuses;
  - a body-hashed `ETag` with 304 on `If-None-Match`;
  - an embedded `openapi.json`.
- The bearer token guards `/api/` as it guards `/mcp`. Without a token, `/api/` answers only a loopback `Host`, as a guard against DNS rebinding.
- The HTTP plumbing moves from `internal/mcp` to a new `internal/serve` package that mounts MCP and the API on one mux. `/mcp` behaves as before.
- **BREAKING (usage only):** `serve` needs `--mcp` or `--api`, and `--api` needs `--http`. `serve` without `--mcp` was already a usage error, and only its message changes.

## Capabilities

### New Capabilities
- `rest-api`: read-only REST views of one workspace, their conventions, and how they are enabled and authenticated.

### Modified Capabilities
- `mcp-server`: `serve` accepts `--api` alongside or instead of `--mcp`.

## Impact

- New packages `internal/serve` (listener, bearer check, health, shutdown) and `internal/api` (routes, strict parameters, ETags, OpenAPI document).
- `internal/mcp`: `http.go` becomes thin wrappers over `serve`, and the new `CallRead` calls a read-only tool through an in-process session.
- `internal/cli/cmd_serve.go`: the `--api` flag.
- Docs: new `docs/rest.md`, plus README, `docs/mcp.md` and CHANGELOG.
- No change to the format, the files or any tool's result.

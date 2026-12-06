## 1. HTTP plumbing

- [x] 1.1 Port `internal/serve` from particulars-cli (realm `intentions`): one mux from optional MCP and API handlers, the bearer check with a responder (a JSON 401 for `/api/`), the loopback-`Host` guard for a tokenless `/api/`, `/healthz`, stream ending, and `Run` with the 30 s grace.
- [x] 1.2 Reduce `internal/mcp/http.go` to `StreamableHandler`, `HTTPOptions`, and the `HTTPHandler`/`RunHTTP` wrappers. Confirm the existing HTTP tests pass unchanged.

## 2. In-process reads

- [x] 2.1 Add `mcp.Server.CallRead`: one in-memory session, opened on first use; refusal of a tool not annotated read-only; the structured result returned; a schema rejection reported as `usage`.

## 3. REST views

- [x] 3.1 Create `internal/api`: the route table (pattern, tool, parameters with kind, repeat and argument name), strict parsing, the method check, the JSON 404, error-code mapping, and the body-hash `ETag` with 304 and `HEAD`.
- [x] 3.2 Embed `openapi.json` and fill in `info.version` at serve time.
- [x] 3.3 `serve`: the `--api` flag, the usage errors, the startup line listing paths, and the long help.

## 4. Tests

- [x] 4.1 Each route's body equals its tool's result over a real MCP session on the same listener, and `/intentions` equals `intention list --json`.
- [x] 4.2 Errors: unknown, repeated and malformed parameters; unknown id and path; 405; a writing tool refused by `CallRead`.
- [x] 4.3 Caching: a stable body and `ETag`, 304, `HEAD`, and a changed `ETag` after a write.
- [x] 4.4 Auth: a JSON 401, a proxied `Host` with the token, 403 on rebinding, and 404 without `--api`.
- [x] 4.5 The document's paths equal the routes. A fake caller pins the status mapping and argument building.
- [x] 4.6 `serve` usage errors for `--api`.

## 5. Docs

- [x] 5.1 `docs/rest.md`, a README verbs-table row, a `docs/mcp.md` bullet, and a CHANGELOG entry.

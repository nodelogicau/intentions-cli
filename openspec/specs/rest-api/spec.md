# REST API

## Purpose

`serve --api`: read-only REST views under `/api/v1/` on the `--http` listener, beside `/mcp` or alone, for clients that need no model. Each view returns the matching read-only MCP tool's result, with deterministic, cacheable bodies, the CLI's error codes, a self-describing OpenAPI document, and the same bearer token as `/mcp`. An intentions-cli extension, not part of the Intentions Format.
## Requirements
### Requirement: Read-only views
With `serve --api --http <addr>`, the server SHALL serve the following `GET` views under `/api/v1/`. Each view SHALL call the named read-only MCP tool with the arguments its path and query give. Its response body SHALL be compact JSON that parses to the same value as that tool's structured result against the same workspace state.

| Route | Query parameters | Tool |
|---|---|---|
| `/api/v1/intentions` | `subject`, `activity`, `stability`, `recurring`, `placed`, `unplaced`, `instances_of`, `retired`, `external`, `external_system` | `intention_list` |
| `/api/v1/intentions/{id}` | `now` | `intention_show` |
| `/api/v1/desires` | `subject`, `activity`, `retired` | `desire_list` |
| `/api/v1/desires/{id}` | none | `desire_show` |
| `/api/v1/availability` | `subject`, `activities`, `scope`, `retired`, `now` | `availability_list` |
| `/api/v1/commitments` | `party`, `status`, `intention`, `cancelled` | `commitment_list` |
| `/api/v1/commitments/{id}` | `now` | `commitment_show` |
| `/api/v1/occurrences` | `from`, `to`, `recurring` (repeatable), `now` | `occurrences` |
| `/api/v1/unresolved` | `subject`, `scope`, `now` | `unresolved` |
| `/api/v1/flags` | `id` (repeatable, filling `ids`), `scope`, `now` | `check` |
| `/api/v1/bounds` | `id`, `calendar`, `clock`, `timezone`, `hemisphere`, `now` | `bounds` |
| `/api/v1/validation` | none | `validate` |
| `/api/v1/status` | none | `workspace_status` |

A path wildcard SHALL fill the tool argument of the same name. A boolean parameter SHALL accept only `true` or `false`. An unknown query parameter, a non-repeatable parameter given twice, or a malformed value SHALL be a usage error that names the parameter. Only tools annotated read-only SHALL be reachable, and no view SHALL write to the workspace.

#### Scenario: A list over REST equals the tool
- **WHEN** `GET /api/v1/intentions?unplaced=true` is requested
- **THEN** the response is 200 with `Content-Type: application/json`, and its body parses to the same value as `intention_list` called with `{"unplaced": true}`

#### Scenario: Repeated ids
- **WHEN** `GET /api/v1/flags?id=int_a&id=int_b` is requested
- **THEN** the body equals `check` called with `{"ids": ["int_a", "int_b"]}`

#### Scenario: Unknown parameter
- **WHEN** `GET /api/v1/intentions?subjet=x` is requested
- **THEN** the response is 400 with `error.code: "usage"`, and the message names `subjet`

#### Scenario: A writing tool is unreachable
- **WHEN** the in-process caller is asked to call `intention_add`
- **THEN** it refuses before the tool runs, and nothing is written

### Requirement: Views are deterministic and cacheable
Two requests for the same view and parameters, against an unchanged workspace and the same `now`, SHALL return identical bodies. Every successful response SHALL carry a strong `ETag` derived from a hash of its body, and `Cache-Control: no-cache`. A request whose `If-None-Match` matches the current `ETag` SHALL get 304 with no body. `HEAD` SHALL return the headers `GET` would, with no body.

#### Scenario: Revalidation without a change
- **WHEN** a client requests `/api/v1/intentions`, then repeats the request with `If-None-Match` set to the returned `ETag`, and the workspace is unchanged
- **THEN** the second response is 304 with no body

#### Scenario: Revalidation after a write
- **WHEN** an intention is added between the two requests
- **THEN** the second response is 200 with a different `ETag`

### Requirement: Errors carry the CLI's codes
A failed view SHALL return a JSON body `{"error": {"code": <code>, "message": <text>}}`: the tool's error result, or the router's own. The status SHALL be:

| Code | Status |
|---|---|
| `usage`, `invalid` | 400 |
| `unauthorized` | 401 |
| `forbidden` | 403 |
| `not_found` | 404 |
| `method_not_allowed` | 405 |
| anything else | 500 |

Arguments the SDK rejects against a tool's input schema SHALL be `usage`. A failure to call the tool at all SHALL be 500 with `runtime`. An unknown path under `/api/` SHALL return 404 with `error.code: "not_found"`. A method other than `GET` or `HEAD` SHALL return 405 with `Allow: GET, HEAD`.

#### Scenario: Unknown intention
- **WHEN** `GET /api/v1/intentions/int_nothere` is requested
- **THEN** the response is 404 with `error.code: "not_found"`

#### Scenario: Writing is refused
- **WHEN** `POST /api/v1/intentions` is sent
- **THEN** the response is 405 with `Allow: GET, HEAD`, and the workspace is unchanged

### Requirement: The API describes itself
`GET /api/v1/openapi.json` SHALL return an OpenAPI 3.1 document describing every view in *Read-only views*: its path, its parameters, the error body, and the bearer security scheme. Its `info.version` SHALL be the binary's version. The document SHALL list every route the server serves under `/api/v1/`, and no route the server does not serve.

#### Scenario: The document matches the routes
- **WHEN** `openapi.json` is fetched
- **THEN** its `paths` are exactly the routes of *Read-only views* plus `/api/v1/openapi.json`, each with a `get` operation

### Requirement: The API is opt-in and authenticated
`/api/v1/` SHALL be served only when `serve` is given `--api`. `--api` SHALL require `--http`. Without `--api`, every path under `/api/` SHALL return 404.

When a token is configured, every request under `/api/` SHALL carry `Authorization: Bearer <token>`, compared as for `/mcp`. A request without it SHALL get 401 with `error.code: "unauthorized"` and a `WWW-Authenticate` header, and SHALL not reach a view.

When no token is configured, a request under `/api/` whose `Host` is not `127.0.0.1`, `::1` or `localhost` SHALL get 403 with `error.code: "forbidden"`.

#### Scenario: Not enabled
- **WHEN** `GET /api/v1/status` is sent to a server started with `serve --mcp --http 127.0.0.1:8080`
- **THEN** the response is 404

#### Scenario: Missing token
- **WHEN** a server started with `INTENTIONS_HTTP_TOKEN=s3cret serve --api --http :8080` receives `GET /api/v1/status` without an `Authorization` header
- **THEN** the response is 401 with `error.code: "unauthorized"`

#### Scenario: Rebinding refused without a token
- **WHEN** a tokenless server on `127.0.0.1:8080` started with `--api` receives `GET /api/v1/status` with `Host: evil.example`
- **THEN** the response is 403 with `error.code: "forbidden"`

#### Scenario: API without HTTP
- **WHEN** `intentions serve --api` is started without `--http`
- **THEN** it exits 2 with a message saying `--api` needs `--http`


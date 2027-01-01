# Read-only REST views

`intentions serve --api --http <addr>` serves one workspace as plain `GET`
resources under `/api/v1/`. It is for a client that needs no model: an app
backend showing intentions, availability and commitments without paying for an
agent to fetch them. An agent uses MCP (`--mcp`). The two can share one
process:

```sh
INTENTIONS_HTTP_TOKEN=… intentions serve --mcp --api --workspace /data/planning --http :8080
```

The app reads `/api/v1/…` and the agent calls `/mcp`. Both work on one
workspace and one write lock.

The REST API is an intentions-cli extension. It is not part of the Intentions
Format specification. Its conventions are shared with the other memory
stores' servers (`particulars`, `episodes`).

## Views

Each view calls the named read-only MCP tool in-process. Its body is compact
JSON with the same value as that tool's structured result. Where the tool's
result equals a CLI verb's `--json` output, so does the view's.

| Route | Query parameters | Tool |
|---|---|---|
| `/api/v1/intentions` | `subject`, `activity`, `stability`, `recurring`, `placed`, `unplaced`, `instances_of`, `retired`, `external`, `external_system` | `intention_list` |
| `/api/v1/intentions/{id}` | `now` | `intention_show` |
| `/api/v1/desires` | `subject`, `activity`, `retired` | `desire_list` |
| `/api/v1/desires/{id}` | — | `desire_show` |
| `/api/v1/availability` | `subject`, `activities`, `scope`, `retired`, `now` | `availability_list` |
| `/api/v1/commitments` | `party`, `status`, `intention`, `cancelled` | `commitment_list` |
| `/api/v1/commitments/{id}` | `now` | `commitment_show` |
| `/api/v1/occurrences` | `from`, `to`, `recurring`…, `now` | `occurrences` (`recurring` repeats) |
| `/api/v1/unresolved` | `subject`, `scope`, `now` | `unresolved` |
| `/api/v1/flags` | `id`…, `scope`, `now` | `check` (`id` repeats, filling `ids`) |
| `/api/v1/bounds` | `id`, `calendar`, `clock`, `timezone`, `hemisphere`, `now` | `bounds` |
| `/api/v1/validation` | — | `validate` |
| `/api/v1/status` | — | `workspace_status` |
| `/api/v1/openapi.json` | — | the OpenAPI 3.1 document for all of the above |

Booleans are `true` or `false`. `now` is an RFC 3339 instant, for views that
depend on the time; without it the server's clock (or `INTENTIONS_NOW`) is used.

## Conventions

- **Read-only.** `GET` and `HEAD` only. Anything else gets 405 with
  `Allow: GET, HEAD`. Only read-only tools can be reached; no view writes.
- **Strict parameters.** An unknown parameter, a single-valued one given
  twice, or a boolean other than `true`/`false` is a 400 `usage` error that
  names the parameter. A typo is never silently ignored.
- **Errors** are `{"error": {"code": "…", "message": "…"}}`, the tool's own
  error result. The codes are the CLI's, mapped to statuses:

  | Code | Status |
  |---|---|
  | `usage`, `invalid` | 400 |
  | `unauthorized` | 401 |
  | `forbidden` | 403 |
  | `not_found` | 404 (an unknown id, or an unknown path under `/api/`) |
  | `method_not_allowed` | 405 |
  | anything else (`runtime`, `refused`, …) | 500 |

- **Caching.** Every response carries an `ETag` hashed from its body, and
  `Cache-Control: no-cache`. Send it back as `If-None-Match` to get 304 when
  nothing changed. The server still reads the workspace for each request;
  the ETag saves the transfer and the client's work.
- **Lists are whole.** There is no pagination yet.

## Authentication

The token is the same one that guards `/mcp`: the trimmed contents of
`--http-token-file`, else `$INTENTIONS_HTTP_TOKEN`. When one is set, every
request under `/api/` needs `Authorization: Bearer <token>`, or it gets 401
`unauthorized`. `/healthz` never needs the token.

Without a token, the server listens only on loopback, and answers `/api/`
only when the request's `Host` is `127.0.0.1`, `::1` or `localhost`. Anything
else gets 403 `forbidden`, which stops a web page using DNS rebinding to read
the workspace through the person's browser. The MCP SDK applies the same
check to `/mcp`.

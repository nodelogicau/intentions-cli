## MODIFIED Requirements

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

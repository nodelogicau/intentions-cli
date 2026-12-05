## MODIFIED Requirements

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

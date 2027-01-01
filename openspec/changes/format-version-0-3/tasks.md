## 1. Format and layout

- [x] 1.1 `Format03`, its projection sets, `Derives`, and `MonthOf`
- [x] 1.2 Paths by format; the loader walks month directories and records misplaced files; the index follows
- [x] 1.3 Writes move a misplaced file and never remove a second copy

## 2. Occurrences

- [x] 2.1 Expand an anchored cadence from its start, whatever the horizon
- [x] 2.2 `Derive`, addresses, the view, and lookup by address
- [x] 2.3 Every act that writes an instance, in the CLI and over MCP
- [x] 2.4 The `occurrences` verb, tool and REST view; `generate` refused under 0.3

## 3. Validation and migration

- [x] 3.1 `misplaced_file`, `duplicate_file`, `id_no_month`, `cadence_open_start`, `occurrence_not_yielded`
- [x] 3.2 `migrate` to 0.3 from 0.1 and 0.2, `--prune`, and the two-call prune over MCP
- [x] 3.3 Trial on a copy of a real 0.2 workspace: flags unchanged, no errors

## 4. Tests and documentation

- [x] 4.1 Tests for each of the above; older tests set to the format they exercise
- [x] 4.2 Skill and its installed copy, README, docs/mcp.md, docs/rest.md, openapi.json, CHANGELOG, SPEC-FEEDBACK

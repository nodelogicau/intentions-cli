## MODIFIED Requirements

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

### Requirement: Migrate tool
`migrate` SHALL take `check?` and `prune?` and SHALL do what `intentions migrate [--check] [--prune]` does with the same result and refusals, so that a harness can report what a migration would change and the person can run it. Because a tool has one result, a call with `prune` and without `check` SHALL be refused, writing nothing, unless an earlier call in the same server with both listed exactly the instances it would delete.

#### Scenario: Migrate check over MCP
- **WHEN** a client calls `migrate{check: true}` on a 0.1 workspace
- **THEN** the result lists what would change and no file is modified

#### Scenario: Prune before its list
- **WHEN** a client calls `migrate{prune: true}` without having called it with `check`
- **THEN** the result is an error with code `refused` and no file is modified

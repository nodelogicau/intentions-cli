## 1. Server plumbing

- [x] 1.1 Add a helper reporting whether a session can show the view: stdio, `io.modelcontextprotocol/ui` declared with `text/html;profile=mcp-app`, no `elicitation`, and not `--no-ask`. Read the extension from `InitializeParams` (and from `_meta["io.modelcontextprotocol/clientCapabilities"]` for a `server/discover` client).
- [x] 1.2 Add `Purpose` to `firmState`, set it to `elicitation` on the elicitation path, and refuse a mismatched purpose there and in the view path.
- [x] 1.3 Embed `internal/mcp/terminus_ask.html` and register it as the resource `ui://intentions/terminus-ask.html` with MIME type `text/html;profile=mcp-app`.
- [x] 1.4 Add receiving middleware that, for `tools/list`, removes `terminus_ask_open` and `terminus_ask_answer` for sessions that can't show the view and marks the result `cacheScope: "private"`.

## 2. Tools

- [x] 2.1 `terminus_ask{id}`: model-visible, `_meta.ui.resourceUri` naming the view; checks the session, terminus (tentative, unretired, a terminus) and author; returns the "shown, wait for their answer" result; writes nothing.
- [x] 2.2 `terminus_ask_open{id}`: app-only; same checks under the lock; returns `{message, state}` using `firmMessage` and `signState` with purpose `view`; reports an already-firm terminus with no state.
- [x] 2.3 `terminus_ask_answer{state, firm}`: app-only; verifies the state and purpose; `firm` not `true` → not confirmed; otherwise reload, re-check version and message digest, and `writeFirm` with `source: {author}`; adds `confirmed_by: view`.
- [x] 2.4 Refusals for sessions that can't show the view name `intention_firm` (client can elicit) or the CLI command (otherwise). Over HTTP, refuse all three.
- [x] 2.5 In `intention_firm`, when the session can show the view, name `terminus_ask{id}` in the refusal instead of the CLI command. Update its description.

## 3. The view

- [x] 3.1 Write `terminus_ask.html`: `ui/initialize`, `ui/notifications/initialized`, read the id from `ui/notifications/tool-input`, call `terminus_ask_open`, show the message with **Firm** and **Not now**, call `terminus_ask_answer`, show the outcome, and send `ui/update-model-context`. Use the host's theme variables when `hostContext` provides them; report its size with `ui/notifications/size-changed`. No external requests.
- [x] 3.2 Handle the cases the server reports: already firm, refused, changed after it opened, not confirmed. After an answer, the buttons stay disabled.

## 4. Tests

- [x] 4.1 MCP tests with an in-memory client declaring the UI extension, calling the three tools as the view would. Cover every scenario in `specs/mcp-server/spec.md` for *A terminus is firmed in an app view*, and the new scenarios for *Tool surface*, *The harness boundary holds* and *A remote session is never the person*.
- [x] 4.2 A test that an elicitation state is refused by `terminus_ask_answer` and a view state by the elicitation retry.
- [x] 4.3 A test that the resource serves the embedded HTML with the MIME type, and that the HTML makes no external requests (no `http` URLs in `src`/`href`).
- [x] 4.4 Check that the elicitation tests and the existing harness-boundary tests pass unchanged.

## 5. Verify in Claude Desktop

- [x] 5.1 Build the `.mcpb` bundle from HEAD, install it in Desktop, and, end to end on a scratch workspace: draft a terminus, ask to firm it, click **Firm**, then check the file and `intentions validate`. Also check **Not now**.
- [x] 5.2 Check that the model sees neither app-only tool and cannot call either, including through "App view tool list", and whether `ui/update-model-context` reaches the model.
- [x] 5.3 Record the results in the README clients table and as claims in `intentions-knowledge`, alongside the spike results of 2026-12-07.

## 6. Skill, docs and checks

- [x] 6.1 Update the skill: when `intention_firm`'s refusal names `terminus_ask`, call it once the person has asked to firm the terminus, then wait for them. Regenerate the installed copy from a HEAD build and run `skill install --check`.
- [x] 6.2 Update the README (*Firming a terminus from a client*), `docs/mcp.md` (the tools, the view, stdio only), and the CHANGELOG Unreleased entry.
- [x] 6.3 Run `go test ./...`, `golangci-lint run ./...`, `gofmt -l .` and `openspec validate firm-terminus-by-app-view`.

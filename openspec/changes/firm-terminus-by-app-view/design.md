## Context

`firm-terminus-by-elicitation` lets the person firm a terminus by answering a form the client puts to them. It depends on the client declaring `elicitation`, and Claude Desktop in local agent mode, which is how the `.mcpb` bundle runs, declares none. It does declare the MCP Apps extension, `io.modelcontextprotocol/ui`.

Under MCP Apps:
- a tool whose `_meta.ui.resourceUri` names a `ui://` resource makes the host render that resource's HTML in a sandboxed frame when the tool is called;
- the view talks to the host over `postMessage` JSON-RPC: `ui/initialize`, `ui/notifications/tool-input` and `tool-result`, `tools/call`, `ui/update-model-context`, `ui/message`;
- a tool whose `_meta.ui.visibility` is `["app"]` is for views only, and the host keeps it out of the model's tool list.

The spike (scratch server `firm-spike`, 2026-12-07, Desktop local agent mode, protocol 2025-11-25, stdio) found:

| Check | Result |
|---|---|
| Model lists an app-only tool | No, after two searches |
| Model calls an app-only tool | Refused in the host; nothing reached the server |
| View rendered on calling a `resourceUri` tool | Yes |
| View calls an app-only tool | Yes, and the click reached the server 9 s after the view opened |
| Tool result `_meta` passed to the view | No (`content`, `structuredContent`, `isError` only) |
| Host capabilities offered to the view | `openLinks`, `downloadFile`, `updateModelContext`, `message`, `serverTools`, `serverResources` |
| Model reaches a view's tools ("App view tool list") | Refused for the local connector |

## Goals / Non-Goals

**Goals:**
- A person using only Claude Desktop can firm a terminus, by their own act, with one click in the conversation.
- The model can't firm a terminus: it can't see or call the tools that write, supply the answer or the author, or choose what the person is shown.
- The written record is the person's act, the same in kind as the CLI's and the elicitation path's.

**Non-Goals:**
- **A termini manager.** Listing, editing, retiring and superseding termini in a view is the natural next step, and the view is built so it can grow there, but this change only firms.
- **Remote sessions.** HTTP keeps today's refusal (decision 6).
- **Any format change.** As with elicitation, the channel goes in the tool result, not the file.

## Decisions

### 1. A separate tool carries the view; `intention_firm` doesn't

A host renders the view whenever a tool declaring `resourceUri` is called, whatever its result. If `intention_firm` declared it, every policy firm of an ordinary intention would put a confirmation view in the conversation. So the view hangs on its own tool, `terminus_ask{id}`. `intention_firm` on a terminus, from a session that can show the view but not be asked by elicitation, refuses and names `terminus_ask`.

*Alternative rejected:* the view inspects the result and shows nothing for non-termini. The host still reserves space for it, and an empty frame on every firm is noise.

### 2. The view fetches its state from an app-only tool

The spike showed Desktop doesn't pass a result's `_meta` to the view, and anything in `content` or `structuredContent` the model can read. So the signed state travels only between app-only tools and the view:

1. The model calls `terminus_ask{id}`. The server checks the terminus is tentative and unretired and that an author is configured, and returns "The person has been shown whether to firm <title>; wait for their answer." It writes nothing and issues no state.
2. The view opens, reads the `id` from `ui/notifications/tool-input`, and calls `terminus_ask_open{id}`. Under the lock the server re-checks, builds the message with `firmMessage`, and returns `{message, state}`. The state is the elicitation path's signed state with `purpose: "view"`.
3. The view shows the message. **Firm** calls `terminus_ask_answer{state, firm: true}`; **Not now** calls it with `firm: false`.
4. Under the lock the server verifies the state, refuses a `purpose` other than `view`, reloads, and writes only if the terminus is still tentative, unretired, at the same version, and shown with the same message. The write is `writeFirm` with `source: {author}`, and the result carries `confirmed_by: "view"`.

The message shown is the one `terminus_ask_open` built from the file when the view opened. The model's call contributes only the id.

*Why `purpose`:* an elicitation state is accepted with an answer the client supplies, and a view state with one the view supplies. Neither should stand in for the other if one leaks.

### 3. App-only tools are hidden per session, as well as by visibility

Visibility is advice to the host. A client that ignores `_meta.ui`, Claude Code for instance, would list `terminus_ask_open` and `terminus_ask_answer` to its model, which could then call one and then the other. So:
- `tools/list` leaves out the two app-only tools for a session that didn't declare `io.modelcontextprotocol/ui` with `text/html;profile=mcp-app`, and returns `cacheScope: "private"` so a client doesn't reuse one session's list for another;
- a call to either from such a session is refused with `refused`.

A host that declares the extension takes on its contract to keep app-only tools from the model, as a client declaring `elicitation` takes on showing the form to its user.

### 4. The view tells the model what happened

After an answer the view sends `ui/update-model-context` with one sentence: "The person firmed the terminus <title> (<id>)" or "The person chose not to firm <title> now." The model learns the outcome without being able to produce it. If the host doesn't support it, the model can read the terminus with `intention_show`.

*Alternative:* `ui/message`, which posts as the person and starts a turn. It's louder, and a message posted on the person's behalf blurs what they actually said.

### 5. When both channels exist, elicitation wins

A client declaring `elicitation` is asked by `intention_firm` as before, and `terminus_ask` refuses, naming `intention_firm`. One way to ask per client keeps the skill simple: call `intention_firm`; if the refusal names `terminus_ask`, call that.

### 6. Stdio only

The spike showed Desktop's "App view tool list" lets the model reach a view's tools, refused only "for local connectors". For a remote connector the model may be able to call an app-only tool, so over HTTP the three tools refuse and `intention_firm`'s refusal is unchanged. The `.mcpb` bundle runs over stdio, so the Desktop user this is for is covered.

### 7. The view is plain HTML embedded in the binary

`go:embed` serves one file with inline script, which speaks the `postMessage` protocol directly (about 60 lines in the spike). No build step or npm dependency, and the binary stays self-contained. Its look follows the host's theme variables where `hostContext` provides them.

## Risks / Trade-offs

- **A host that doesn't keep app-only tools from the model.** → Hidden per session for clients that don't declare the extension, refused over HTTP, `--no-ask` turns it off, and the README names the hosts checked.
- **The model reaches the view's tools in a later Desktop.** "App view tool list" exists and is gated only for local connectors today. → Recheck on each Desktop release in the checked-clients table. The state is single-purpose and only goes to the view, so a model that could call `terminus_ask_answer` would still need a state from `terminus_ask_open`. If it can call that too, the guarantee is gone, and the tools should be switched off for that host.
- **A view re-rendered from history.** Reopening an old conversation may re-run the view, which calls `terminus_ask_open` again and shows the current message. A click then firms what the person sees now, which is their act. A terminus already firm makes `terminus_ask_open` show "already firm" with no buttons.
- **The model calls `terminus_ask` unprompted.** It can only put a question in front of the person. The tool description says to call it only when the person asks to firm a terminus, as for `intention_firm`.
- **`cacheScope: "private"` on `tools/list`** costs a client a shared cache across sessions. Only `serve --mcp` over stdio is affected, with one session per process.

## Open Questions

- **Remote connectors.** Does claude.ai or Desktop with a remote connector keep app-only tools from the model? If one is shown to, HTTP sessions from that host could be allowed, perhaps behind a flag.
- **Does `ui/update-model-context` reach the model in Desktop?** Still unsettled after task 5.2: in the check the model read the outcome with `intention_show` rather than relying on it, and it was not asked to answer without looking. The skill's fallback, `intention_show`, works either way.
- **Grow into a termini manager?** If the view proves out, listing and retiring termini there is the "traditional app" path the person can also open outside a conversation.

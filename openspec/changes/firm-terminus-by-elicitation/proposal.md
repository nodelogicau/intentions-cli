## Why

Over MCP, a terminus can't be firmed at all. *The harness boundary holds* refuses any terminus firm whose source carries a harness, and every call through the server carries the connected client as harness. The spec says so: "a terminus is never firmed through it". The tool description sends the person to the CLI.

That leaves a person with no shell, using only Claude Desktop or claude.ai, with no way to firm a terminus. Under the grounding rule, everything an agent drafts should serve a firm terminus, and `migrate` to intentions/0.2 is refused while any intention reaches none. Such a person collects drafts and `unserved` warnings they can't act on.

The rule exists because a terminus is the person's word, and a model must never firm one because the person sounds sure. Auto-firming can't help: a policy is carried by a firm terminus, so letting policies firm termini would let a harness grow its own authority. Its conditions test a duration and a window, which a terminus doesn't have.

MCP elicitation offers a channel that isn't the model. The server asks the person directly, through the client's own UI, and the model neither writes nor sees the answer.

## What Changes

- **`intention_firm` on a tentative terminus, from a client that declares the elicitation capability:**
  - The server sends a confirmation request. The server builds its message from the terminus's own file: title, description, subject and id. Nothing the model passed goes into it.
  - **The person accepts:** the server writes `stability: firm` as the person's act, with `source.author` taken from the server's own configuration (`--author`, `INTENTIONS_AUTHOR`, `intentions.yaml`), and no harness and no model. That is exactly what `intentions intention firm` writes from the CLI.
  - **The person declines or cancels, or the request fails:** nothing is written, and the result says so.
- **Unchanged refusals:**
  - A client without the capability gets today's refusal, with the message adding that this client cannot ask the person directly.
  - A call naming a `policy` is still refused.
  - When no author is configured, the call is refused: the call's own `source.author` is never used, because the model writes the call.
- **Re-checking after the prompt.** The prompt is sent outside the write lock. After it, the server reloads the workspace and writes only if the terminus is still the same version, still tentative and not retired.
- **`serve --mcp --no-elicit`** turns the behaviour off, restoring today's refusal for every client.
- **Descriptions and skill:** `intention_firm`'s description and the skill say that the person can firm a terminus in the client when it can ask them, and in the CLI otherwise. The finding messages are shared with the CLI and stay as they are.
- **Unchanged:**
  - the format (`intentions/0.1`, `intentions/0.2`);
  - `validate`;
  - the CLI;
  - firming non-terminus intentions, which still needs a policy from a harness.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `mcp-server`:
  - *The harness boundary holds* gains the elicitation path for termini, keeping every other refusal.
  - *A remote session is never the person* states that elicitation is the only way a remote session reaches the person's act.

  *Write tools report what they accepted with a warning* already says that a terminus is firmed only by the person, which stays true, so it doesn't change.

## Impact

- **Code:**
  - `internal/mcp/tools_intention.go` (`intentionFirm`): the capability check, the prompt, re-validation, and the write;
  - `internal/mcp/server.go`: the server's author without the call's, and the `NoElicit` option;
  - `internal/cli/cmd_serve.go`: the `--no-elicit` flag.
- **Model:** `model.CheckFirm` is unchanged. The elicited write is an act with no harness, so the existing rule admits it. `validate` sees a firm terminus with an author and no harness, which it already accepts.
- **Dependencies:** `go-sdk` v1.7.0 already provides input requests (multi round-trip requests, SEP-2322), `elicitation/create` for older clients, and the client capability. No new dependency.
- **Clients:** whether Claude Desktop and claude.ai send the capability and show the form needs checking. Where they don't, behaviour is unchanged.
- **Docs:** the skill and its installed copy, README, `docs/` for MCP, and CHANGELOG.
- **Other repos:** particulars-cli and episodes-cli have no firm act. Nothing changes there.

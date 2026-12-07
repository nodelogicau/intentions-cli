## Context

`model.CheckFirm` refuses a terminus firm when the act's source carries a harness, or when it names a policy. Over MCP, `Server.source` always sets a harness: the client's handshake name, or `http` for a nameless remote session. So `intention_firm` can never firm a terminus. The format spec (intentions README, *Stability*) allows `firm` "only by an act whose `source` carries no `harness`, or by a harness acting under a policy". `validate` flags a firm intention with a harness and no `firmed_under`.

`go-sdk` v1.7.0 lets a server ask a client that declared `capabilities.elicitation` to put a form to its user. The client shows the person the form and returns `accept` with content, `decline` or `cancel`. In the protocol's design the client application renders the form, not the model.

How the question travels depends on the negotiated protocol version. From `2026-07-28`, a server may not send `elicitation/create` while serving a request; the tool result instead carries `inputRequests` and an opaque `requestState`, and the client retries the call with `inputResponses` (multi round-trip requests, SEP-2322). For an older client, the SDK's server middleware sends `elicitation/create` itself and re-invokes the handler once with the answer. One handler shape serves both.

## Goals / Non-Goals

**Goals:**
- A person using only an MCP client can firm a terminus, by their own act.
- The model can't firm a terminus. It can't supply the answer, the author, or what the person is shown.
- The written record is indistinguishable in kind from the CLI's: the person's act, valid under the existing format and `validate`.

**Non-Goals:**
- **Retiring or superseding a firm terminus by elicitation.** The same approach would work, but retirement has more cases (split supersession, dependents), so it's a follow-up.
- **Elicitation for anything else.** Non-terminus intentions keep the policy path. A person who wants to firm one by hand uses a terminus policy or the CLI.
- **Format changes.** Recording the channel (elicitation) in the file would need a new `source` field in the intentions format. See decision 3.

## Decisions

### 1. Elicitation is the person's act; the model only triggers it

The model calls `intention_firm{id}` and the server asks. The model doesn't see the form, choose its wording, or supply the answer. It gets back only the outcome.

The boundary the format draws is between the person's act and a harness's act. A form rendered by the client and answered by its user is on the person's side, as a terminal running `intentions intention firm` is. The client app is the conduit, as the terminal is.

*Alternative rejected:* a confirmation phrase the person types into the chat. The phrase passes through the model, so the model can produce it.

### 2. The author comes only from the server's configuration

The call's `source.author` is written by the model. Using it would let the model choose whose act this is. The server's author (`--author`, `INTENTIONS_AUTHOR`, `intentions.yaml`) is set by whoever configured the server: the person, in the Desktop bundle's settings or the workspace file. With none configured there is no person to attribute the act to, so the call is refused before asking.

### 3. The record carries no harness; the result carries `confirmed_by`

The file gets `source: {author}`, exactly what the CLI writes, so `CheckFirm`, `validate`, grounding and `migrate` need no change.

The channel goes in the tool result (`confirmed_by: elicitation`), not in the file. Recording it durably would need a format field such as `source.via`. That is a change to the intentions format, not to this CLI, and it can follow if the channel turns out to matter after the fact. The file's `timestamp` and the workspace's git history already date the act.

*Alternative:* keep `source.harness` and add a "confirmed" marker that `CheckFirm` and `validate` accept. This is rejected because it changes the format's rule: "no harness" would stop meaning "the person's act".

### 4. Ask with an input request; re-check on the retry

An elicitation waits on a human, possibly for minutes. Holding `s.mu` that long would stall every other session's writes. Input requests make the wait fall between two calls:

1. The first call loads and checks under the lock and, when elicitation applies, returns the form as an input request with a request state carrying the terminus's id, its version, and a digest of the message shown. Nothing is written.
2. The retry carries the person's answer. Under the lock, the server verifies the state, reloads, and writes only if the terminus is still tentative, unretired, at the same version, and would be shown with the same message.

The person confirmed what they were shown, so a changed terminus is refused rather than firmed. The message is compared as well as the version because a prose edit, such as a new title, leaves the version unchanged but changes what the person read.

The request state is signed with HMAC-SHA256 under a key the process generates at startup. A client therefore cannot present a confirmation for a question this server never asked, and a state does not outlive the server that issued it. The answer itself still comes from the client, as it would for `elicitation/create`.

*Trade-off:* for an older client, a failed elicitation (a timeout, say) fails inside the SDK's middleware and reaches the client as a protocol error rather than a `refused` tool result. Nothing is written either way.

### 5. The server writes the message

The message is built from the file: "Firm the terminus "<title>" for <subject>? <description> (id <id>)". Firming makes it something every intention of the subject can rest on, and only the person can make it so. Nothing from the call except the id is used, so the model can't misdescribe what is being firmed. When the terminus is a policy, the message also states its `auto_firm` or `auto_select` terms, since firming it gives a harness that authority.

The schema is one required boolean, `firm`. A client that accepts with `firm: false` (some render a checkbox) counts as not confirmed.

### 6. On unless `--no-ask`

The behaviour applies whenever the client declares the capability. A person who wants the CLI-only rule back, for example for a hosted server shared by automated clients, starts the server with `--no-ask`.

The flag is named for what it stops, the server asking the person through the client, not for the mechanism. Any later channel for asking, such as an MCP App view, falls under the same flag.

*Alternative:* make it opt-in. This is rejected because the person who needs it most is the Desktop user, who configures nothing beyond the bundle. A server-side opt-in would leave them where they are.

### 7. The capability check

The server reads `req.Session.InitializeParams().Capabilities.Elicitation`. If it is nil, the server returns today's refusal with an added sentence: "this client cannot ask you directly; firm it with `intentions intention firm <id>`".

## Risks / Trade-offs

- **A client that answers elicitations itself.** A client could auto-accept, or route the form to the model. The guarantee is only as strong as the client. Mitigations:
  - the capability is declared by the client, which takes on the protocol's contract to show the form to its user;
  - `--no-ask` exists;
  - the README names the clients that have been checked.
- **Client support is unverified.** Claude Code supports elicitation; Claude Desktop and claude.ai need checking (task 5.1). Where a client doesn't declare it, nothing changes.
- **Remote sessions.** Over HTTP, the person answering is whoever is at the connected client, admitted by the bearer token. That is the person's grant, as for every other write. *A remote session is never the person* stays true for every call except this confirmed act.
- **A long wait.** For an older client, the tool call stays open while the person decides, and clients may time out. A timeout is a failed elicitation and writes nothing. With input requests, the wait falls between calls.

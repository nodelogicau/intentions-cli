## MODIFIED Requirements

### Requirement: The harness boundary holds
`intention_firm` and `select` with `policy` SHALL require, for a source carrying a harness, an active, firm terminus of the subject carrying the matching condition that the intention satisfies, exactly as the CLI does. A tentative policy SHALL be an error result naming the draft and the command by which the person firms it.

A client identifying itself in `initialize` is a harness unless the call names an author with no harness. `intention_firm` without `policy` from a harness SHALL be an error result, except for a terminus confirmed by the person as below.

**Refusals on a terminus.** When the intention is a terminus, `intention_firm` SHALL refuse:
- any call naming a `policy`;
- any call whose source carries a harness, except by elicitation as below.

**Firming a terminus by elicitation.** The server SHALL ask the person to confirm only when all of the following hold:
- the session's client declared the `elicitation` capability in `initialize`;
- the server was not started with `--no-elicit`;
- the terminus exists, is tentative and is not retired;
- the call names no `policy`.

Before asking, the server SHALL resolve the person's author from its own configuration only: `--author`, then `INTENTIONS_AUTHOR`, then `intentions.yaml` `defaults.source.author`. It SHALL NOT use the call's `source.author`. With no author configured, it SHALL refuse without asking.

**The request:**
- It SHALL be a form elicitation: an input request in the tool result, with a request state, for a client on a protocol version with multi round-trip requests, and `elicitation/create` otherwise. Its message SHALL be built by the server from the terminus's file: its title, its description if any, its subject, its id, and its `auto_firm` and `auto_select` terms if any. It SHALL contain nothing taken from the call apart from the id.
- Its schema SHALL be a single required boolean property, `firm`.
- It SHALL be sent without holding the write lock.
- The request state SHALL be signed by the server, and a retry whose state the server did not issue for that id SHALL be refused with code `refused`, writing nothing.

**The outcome:**
- **Accepted with `firm: true`:** under the write lock, the server SHALL reload the workspace. It SHALL write `stability: firm`, a fresh `timestamp`, and `source` carrying only the resolved author: no harness, no model, and no `firmed_under`. It writes only when the terminus still exists, is still tentative, is not retired, and its version and the message built from it equal those shown to the person. Otherwise it SHALL write nothing and return an error result with code `refused` saying the terminus changed while the person was asked.
- **Declined, cancelled, or accepted with `firm` not `true`:** the result SHALL be an error result with code `refused` saying the person did not confirm, and nothing SHALL be written.
- **The request fails:** the call SHALL fail, and nothing SHALL be written.

A successful result SHALL equal the CLI's `intentions intention firm --json` for the same act, plus `"confirmed_by": "elicitation"`.

When elicitation does not apply, every refusal SHALL be as before. A refusal for a client without the capability SHALL say that this client cannot ask the person, and name the CLI command.

**Descriptions.** The tool's description SHALL say that a terminus is firmed only by the person: in the client, when it can ask them, which the call triggers; otherwise in the CLI. It SHALL also say never to call it because the person sounds sure, but only when they have asked for it.

#### Scenario: Client firms without a policy
- **WHEN** a client identifying as `claude-ai` calls `intention_firm{id}` with no `policy` on an intention that is not a terminus
- **THEN** the result is an error with code `refused`, and the file is unchanged

#### Scenario: Client firms under a policy
- **WHEN** the same client calls `intention_firm{id, policy: <firm terminus id>}` and the condition holds
- **THEN** the file carries `stability: firm`, `firmed_under: <terminus id>`, and `source.harness: claude-ai`

#### Scenario: Client firms under a draft
- **WHEN** the same client calls `intention_firm{id, policy: <tentative terminus id>}`
- **THEN** the result is an error with code `refused` naming the draft and the person's command, and the file is unchanged

#### Scenario: Client selects under a draft
- **WHEN** the same client calls `select{id, policy: <tentative terminus id>}`
- **THEN** the result is an error with code `refused`, and nothing is written

#### Scenario: Client firms a terminus under a policy
- **WHEN** the same client calls `intention_firm{id: <terminus id>, policy: <policy id>}`
- **THEN** the result is an error with code `refused` saying no policy applies to a terminus, no elicitation is sent, and the file is unchanged

#### Scenario: A client that cannot ask the person
- **WHEN** a client that did not declare `elicitation` calls `intention_firm{id: <terminus id>, source: {author: <uri>}}`
- **THEN** the result is an error with code `refused` saying this client cannot ask the person and naming the CLI command, and the file is unchanged

#### Scenario: The person confirms
- **WHEN** a client declaring `elicitation` calls `intention_firm{id: <tentative terminus id>}` on a server with `--author <person>`, and the person accepts with `firm: true`
- **THEN** the file carries `stability: firm`, `source.author: <person>`, and no `source.harness`, `source.model` or `firmed_under`; the result carries `confirmed_by: elicitation`; and `validate` reports nothing about it

#### Scenario: The person declines
- **WHEN** the same call is made and the person declines or cancels
- **THEN** the result is an error with code `refused` saying the person did not confirm, and the file is unchanged

#### Scenario: The call's author is not used
- **WHEN** a client declaring `elicitation` calls `intention_firm{id: <terminus id>, source: {author: <someone>}}` on a server with no author configured
- **THEN** the result is an error with code `refused` naming the missing author, no elicitation is sent, and the file is unchanged

#### Scenario: The terminus changes while the person is asked
- **WHEN** the terminus is edited or firmed by another session between the request and the person's acceptance
- **THEN** nothing is written, and the result is an error with code `refused` saying the terminus changed

#### Scenario: A confirmation the server never asked for
- **WHEN** a client retries `intention_firm{id: <terminus id>}` with an accepting answer and a request state the server did not issue
- **THEN** the result is an error with code `refused`, and the file is unchanged

#### Scenario: A policy's terms are shown
- **WHEN** a client declaring `elicitation` calls `intention_firm{id}` on a tentative terminus carrying `auto_firm: {max_duration: PT30M}`
- **THEN** the message states those terms

#### Scenario: Elicitation turned off
- **WHEN** the server runs with `--no-elicit` and a client declaring `elicitation` calls `intention_firm{id: <terminus id>}`
- **THEN** no elicitation is sent, and the result is today's refusal

#### Scenario: The message comes from the file
- **WHEN** a client calls `intention_firm{id: <terminus id>}` while its other arguments carry arbitrary text
- **THEN** the elicitation message contains the terminus's title, subject and id from its file, and none of that text

### Requirement: A remote session is never the person
Over HTTP, when no harness is supplied by the call, server flags, environment or `intentions.yaml`, and the session's `initialize` carries no `clientInfo.name`, `source.harness` SHALL default to `http`. A name that is blank or an unsubstituted `${…}` placeholder SHALL count as none. Every call through such a session SHALL therefore carry a harness for *The harness boundary holds*. Over stdio the existing default SHALL be unchanged.

The only way a session, stdio or HTTP, reaches the person's act SHALL be the elicitation that *The harness boundary holds* defines. The answer then comes from the client's user, and the author from the server's configuration.

#### Scenario: Nameless remote client adds
- **WHEN** an HTTP session whose `initialize` has an empty `clientInfo.name` calls `intention_add` with no `source`, in a workspace with no default harness
- **THEN** the intention is written with `source.harness: http`

#### Scenario: Blank client name
- **WHEN** an HTTP session whose `initialize` has `clientInfo.name` `"   "` calls `intention_add` with no `source`, in a workspace with no default harness
- **THEN** the intention is written with `source.harness: http`

#### Scenario: Nameless remote client cannot firm a terminus without asking
- **WHEN** the same session, which declared no `elicitation`, calls `intention_firm{id: <terminus id>, source: {author: <uri>}}`
- **THEN** the result is an error with code `refused`, because the session carries the harness `http`, and the file is unchanged

## 1. Server plumbing

- [x] 1.1 Add `NoElicit` to the MCP server options and `--no-elicit` to `serve --mcp`. Update the flag help and the README `serve` section.
- [x] 1.2 Add a helper that resolves the person's author from the server's configuration only: `opts.Author`, then `INTENTIONS_AUTHOR`, then `intentions.yaml` `defaults.source.author`, with placeholders counting as none. Never use the call's `source`.
- [x] 1.3 Add a helper that reports whether the request's session declared `capabilities.elicitation`.

## 2. intention_firm on a terminus

- [x] 2.1 In `intentionFirm`, when the target is a tentative, unretired terminus, the call names no policy, and elicitation applies:
  - resolve the author, and refuse if there is none;
  - return the form (one required boolean, `firm`) as an input request, its message built from the file, with a signed request state holding the id, version and message digest (the SDK sends `elicitation/create` to an older client and re-invokes the handler);
  - on the retry with `accept` and `firm: true`, lock, verify the state, reload, re-check (still tentative, unretired, same version and message), and write `stability: firm` with `source: {author}` and a fresh timestamp;
  - return the CLI-equal result plus `confirmed_by: elicitation`.
- [x] 2.2 Refusals:
  - declined, cancelled, `firm` not `true`, or an error: `refused`, "the person did not confirm";
  - changed while asked: `refused`;
  - a client without the capability, or `--no-elicit`: today's refusal, plus the "this client cannot ask you directly" sentence when the capability is missing.
- [x] 2.3 Update `intention_firm`'s tool description: a terminus is firmed only by the person, in the client when it can ask them (the call triggers the question), otherwise in the CLI; call it only when the person has asked to firm it, never because they sound sure.

## 3. Tests

- [x] 3.1 MCP tests with an in-memory client that declares elicitation and scripts its answer. Cover every scenario in `specs/mcp-server/spec.md`:
  - confirm, then validate clean;
  - decline, cancel, and `firm: false`;
  - no capability;
  - `--no-elicit`;
  - the call's author ignored and no server author;
  - a policy named;
  - the message comes from the file and not from the call;
  - the terminus changes while the person is asked (the elicitation handler edits it first);
  - a nameless HTTP session without the capability.
- [x] 3.2 Check that the existing harness-boundary tests still pass unchanged for clients without the capability.

## 4. Skill and docs

- [x] 4.1 Update the skill: where it tells the agent to give the person the firm command, add that over MCP with a client that can ask, calling `intention_firm` puts the question to the person. Regenerate the installed copy from a HEAD build and run `skill install --check`.
- [x] 4.2 Update the README (MCP section: firming a terminus, `--no-elicit`, the clients checked), the MCP docs, and the CHANGELOG Unreleased entry.

## 5. Verify

- [x] 5.1 Check which clients declare `elicitation` and show the form: Claude Code, Claude Desktop with the `.mcpb`, and claude.ai over HTTP if one is reachable. Record the results in the README and as a claim in `intentions-knowledge`. (Claude Code: yes; Claude Desktop local agent mode: no; claude.ai: not checked, no reachable HTTP deployment.)
- [x] 5.2 End to end in Claude Code on a scratch workspace: draft a terminus, ask to firm it, confirm in the form, and check the file and `intentions validate`.
- [x] 5.3 Run `go test ./...`, `golangci-lint run ./...`, `gofmt -l .` and `openspec validate firm-terminus-by-elicitation`.

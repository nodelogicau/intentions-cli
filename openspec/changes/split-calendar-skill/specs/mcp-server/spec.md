## MODIFIED Requirements

### Requirement: Instructions, prompt, and conventions resource
The `initialize` response SHALL include `instructions`, consisting of:
- a header naming the bound workspace root and its default subject;
- a line saying tool names are this implementation's and results equal the CLI's `--json`;
- the body of every skill in the embedded skill set, in set order (`intentions` first, then `intentions-calendar`);
- when `intentions.md` exists, its content under a heading naming the file.

The conventions content SHALL be delivered to at least 16 KiB of UTF-8, cut only on a character boundary, and followed by a note when truncated. A prompt named `intentions-discipline` SHALL return the same text. When `intentions.md` is readable at startup it SHALL be listed as an MCP resource with a `file://` URI, `name` `intentions.md` and `mimeType` `text/markdown`, read from disk at request time.

#### Scenario: Instructions present
- **WHEN** a client initialises
- **THEN** `instructions` contains the workspace root and the phrase "List before you add"

#### Scenario: Every skill body is carried
- **WHEN** a client initialises
- **THEN** `instructions` contains the `intentions` body followed by the `intentions-calendar` body, both before any conventions heading

#### Scenario: Conventions delivered and readable
- **WHEN** the workspace root holds `intentions.md` and a client initialises, lists resources, and reads the one named `intentions.md`
- **THEN** `instructions` contains a heading naming `intentions.md` followed by its content after the skill bodies, the listing has exactly one resource, and its content equals the file's current bytes

#### Scenario: Truncation on a character boundary
- **WHEN** `intentions.md` is longer than 16 KiB and a multi-byte character straddles the mark
- **THEN** the delivered text is valid UTF-8, at least 16 KiB, contains the whole character, and ends with a note naming the file

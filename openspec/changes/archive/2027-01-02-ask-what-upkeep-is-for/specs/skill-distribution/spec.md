## ADDED Requirements

### Requirement: The skill asks what upkeep is for
The embedded skill SHALL state that something the person wants to keep up, such as keeping a garden alive, is recorded as a desire, and that the harness then asks what it is for unless they have said, and never drafts it as a terminus before they answer. It SHALL state that the person's answer decides, so that upkeep kept up for its own sake is a terminus; that where they cannot say the desire is left as it is; and that other wants need no such question. It SHALL state that once the person has taken the upkeep on and its terminus is firm it is an intention, which what is done for it serves `in-order-to`. The descriptions of `desire_add` and `desire_edit` SHALL say to ask and to link, for a client that reads no skill.

#### Scenario: Skill states the upkeep rule
- **WHEN** the embedded skill is read
- **THEN** it says upkeep is recorded as a desire, to ask what it is for, and that the person's answer decides whether it is a terminus

#### Scenario: Tool descriptions carry it
- **WHEN** a client lists the tools
- **THEN** `desire_add` says to ask what upkeep is for, and `desire_edit` says the terminus may be a draft

## MODIFIED Requirements

### Requirement: The skill walks a workspace up to its termini by asking
The embedded skill SHALL state that every intention that is not a terminus reaches a firm terminus of the person's own, that a harness's first question in a workspace with no firm terminus is what the person means to keep doing, for its own sake, and that an `unserved` finding from `validate` or from a write is answered one intention at a time by asking what it is for and linking it, never by inventing a terminus. It SHALL state that a terminus the harness drafts is tentative and grounds nothing, that only the person firms a terminus with an author and no harness, and SHALL give the person that one command rather than run it. It SHALL state that a terminus is titled as a practice the person chooses to keep doing, not as who they are and not as a task, and that it is tested by whether the title could ever be done and by what it is for. The `init` conventions stub's Termini section SHALL say the same. Both SHALL say that an intention reaching no firm terminus is refused; the skill SHALL add that a 0.1 workspace warns instead.

#### Scenario: Skill states the walk-up
- **WHEN** the embedded skill is read
- **THEN** it contains a section on reaching a terminus that names the `unserved` code, says to ask rather than invent, and says a harness does not firm a terminus

#### Scenario: Conventions stub names firming
- **WHEN** `intentions init` writes `intentions.md`
- **THEN** its Termini section says a terminus grounds nothing until the person firms it

#### Scenario: Skill states the titling test
- **WHEN** the embedded skill is read
- **THEN** it says a terminus is titled as a practice, gives *following through* rather than *being someone who follows through*, and says the test is whether the title could ever be done

#### Scenario: Conventions stub states the practice convention
- **WHEN** `intentions init` writes `intentions.md`
- **THEN** its Termini section says a terminus is titled as a practice the person chooses to keep doing, and asks both whether it could ever be done and what it is for

### Requirement: The skill keeps an inbox of desires
The embedded skill SHALL state that a passing remark is recorded with `desire add`, not `intention add`; that the inbox is read each session; that a desire is adopted when it has a why or a when, with `desire adopt`; that a bare adoption is refused; and that a desire is something the person said they wanted, never something the harness inferred. It SHALL state that when the person says what a want is for the harness links it then, with `desire edit --serves`, to a firm terminus or to a draft, without waiting for the draft to be firm. The verbs table SHALL carry the desire verbs.

#### Scenario: Skill states the inbox
- **WHEN** the embedded skill is read
- **THEN** it names `desire add`, `desire adopt`, and says a desire is the person's word and not an inference

#### Scenario: Skill links a want to a draft
- **WHEN** the embedded skill is read
- **THEN** its rules on desires say to link a desire as soon as the person says what it is for, and that the terminus may be a draft

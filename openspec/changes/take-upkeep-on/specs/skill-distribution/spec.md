## MODIFIED Requirements

### Requirement: The skill keeps an inbox of desires
The embedded skill SHALL state that a passing remark is recorded with `desire add`, not `intention add`; that the inbox is read each session; that a desire is adopted when it has a why or a when, with `desire adopt`; that a bare adoption is refused; and that a desire is something the person said they wanted, never something the harness inferred. It SHALL state that when the person says what a want is for the harness links it then, with `desire edit --serves`, to a firm terminus or to a draft, without waiting for the draft to be firm. It SHALL state that what calls for adoption is the person taking the want on, by deciding or promising to do it; that where the want then serves a firm terminus it is adopted at once, without asking for a duration or a window first; and that a reason alone is not a commitment, so the desire is linked and left. The description of `desire_adopt` SHALL say the same, for a client that reads no skill. The verbs table SHALL carry the desire verbs.

#### Scenario: Skill states the inbox
- **WHEN** the embedded skill is read
- **THEN** it names `desire add`, `desire adopt`, and says a desire is the person's word and not an inference

#### Scenario: Skill links a want to a draft
- **WHEN** the embedded skill is read
- **THEN** its rules on desires say to link a desire as soon as the person says what it is for, and that the terminus may be a draft

#### Scenario: Skill adopts on a commitment without a time
- **WHEN** the embedded skill is read
- **THEN** its adoption rule says a want the person has taken on, serving a firm terminus, is adopted without a duration or a window, and that a reason alone does not adopt it

#### Scenario: desire_adopt says so too
- **WHEN** a client lists the tools
- **THEN** the description of `desire_adopt` says that a firm terminus is enough without a time once the person has taken the want on

### Requirement: The skill asks what upkeep is for
The embedded skill SHALL state that something the person wants to keep up, such as keeping a garden alive, is recorded as a desire, and that the harness then asks what it is for unless they have said, and never drafts it as a terminus before they answer. It SHALL state that the person's answer decides, so that upkeep kept up for its own sake is a terminus; that where they cannot say the desire is left as it is; and that other wants need no such question. It SHALL state that once the person has taken the upkeep on and its terminus is firm it is an intention, which what is done for it serves `in-order-to`. It SHALL state that what is done for an intention already held is added as an intention of its own, and that its duration, window and cadence are never written onto the one it serves. The descriptions of `desire_add` and `desire_edit` SHALL say to ask and to link, and those of `intention_add` and `intention_edit` to add what is done for an intention rather than write it over that intention, for a client that reads no skill.

#### Scenario: Skill states the upkeep rule
- **WHEN** the embedded skill is read
- **THEN** it says upkeep is recorded as a desire, to ask what it is for, and that the person's answer decides whether it is a terminus

#### Scenario: Tool descriptions carry it
- **WHEN** a client lists the tools
- **THEN** `desire_add` says to ask what upkeep is for, and `desire_edit` says the terminus may be a draft

#### Scenario: What is done for upkeep is its own intention
- **WHEN** the embedded skill or the descriptions of `intention_add` and `intention_edit` are read
- **THEN** each says that what is done for an intention already held is added serving it, and not written over it

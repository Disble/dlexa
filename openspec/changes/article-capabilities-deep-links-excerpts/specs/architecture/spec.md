# Delta for Architecture — article-capabilities-deep-links-excerpts

## ADDED Requirements

### Requirement: Reusable Article Capability Boundaries

Deep-link resolution and excerpt retrieval MUST be designed as reusable article capabilities rather than permanent DPD-only command hacks.

#### Scenario: Capability debuts on DPD but preserves extraction path

- GIVEN V1 introduces deep-link resolution and excerpt retrieval on the `dpd` surface
- WHEN the runtime and module boundaries are designed
- THEN the implementation MUST preserve a clear extraction path into shared article/core behavior
- AND the command layer MUST NOT own the domain logic for resolving fragments or selecting excerpt subsections

#### Scenario: Capability semantics remain distinct

- GIVEN both article capabilities operate on the same structured article model
- WHEN architecture and internal contracts are defined
- THEN the system MUST preserve distinct semantics for exact fragment navigation versus best-subsection excerpt retrieval
- AND it MUST NOT collapse them into one generic article-filter mode that hides the contract differences

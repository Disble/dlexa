# Delta for Render — article-capabilities-deep-links-excerpts

## ADDED Requirements

### Requirement: Distinct Markdown Rendering for Article Capabilities

The Markdown renderer MUST distinguish between full-article lookup, deep-link fragment responses, and excerpt subsection responses.

#### Scenario: Deep-link success renders mandatory footer

- GIVEN a successful deep-link lookup result
- WHEN the output format is Markdown
- THEN the renderer MUST output only the resolved fragment content
- AND it MUST append the mandatory full-article footer

#### Scenario: Excerpt success omits footer

- GIVEN a successful excerpt lookup result
- WHEN the output format is Markdown
- THEN the renderer MUST output only the selected subsection content
- AND it MUST NOT append the deep-link footer or a full-article command

### Requirement: Markdown-First Rollout for Article Capabilities

The new article capabilities MUST be supported in Markdown in V1, while JSON support remains deferred.

#### Scenario: JSON request for article capability is not treated as an implemented V1 surface

- GIVEN a request targets deep-link resolution or excerpt retrieval
- WHEN the requested output format is JSON
- THEN the system MUST NOT claim JSON parity for the new capability in V1
- AND the active specification MUST treat JSON support as deferred work rather than an already-supported contract

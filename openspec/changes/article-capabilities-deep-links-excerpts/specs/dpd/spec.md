# Delta for DPD — article-capabilities-deep-links-excerpts

## ADDED Requirements

### Requirement: Deep-Link Resolution

The DPD lookup surface MUST support exact deep-link resolution from `dlexa dpd <lemma>#<fragment>`.

#### Scenario: Successful deep-link returns only the exact fragment

- GIVEN the base lemma resolves to a DPD article
- AND the requested fragment exists within that article
- WHEN the deep-link lookup completes
- THEN the system MUST return only the exact resolved fragment
- AND the system MUST NOT expand to the parent section by default

#### Scenario: Successful deep-link always includes full-article footer

- GIVEN a deep-link lookup resolves successfully
- WHEN the Markdown response is rendered
- THEN the output MUST include a generated footer clarifying that the result is a fragment
- AND the footer MUST include the full-article command `dlexa dpd <lemma>`

#### Scenario: Deep-link fragment miss on an existing article suggests full article

- GIVEN the base lemma resolves to a DPD article
- AND the requested fragment does not exist within that article
- WHEN the deep-link lookup completes
- THEN the system MUST return an explicit fragment-miss response
- AND the response MUST guide the user to `dlexa dpd <lemma>`

### Requirement: Excerpt Retrieval

The DPD lookup surface MUST support excerpt retrieval from `dlexa dpd <lemma> --excerpt <texto>`.

#### Scenario: Successful excerpt returns one best useful subsection

- GIVEN the base lemma resolves to a DPD article
- AND one or more structured subsections plausibly match the excerpt cue
- WHEN excerpt retrieval completes
- THEN the system MUST return exactly one best useful subsection
- AND the selected unit MUST be the most specific useful subsection node rather than an isolated paragraph

#### Scenario: Successful excerpt returns only the excerpt body

- GIVEN excerpt retrieval resolves successfully
- WHEN the Markdown response is rendered
- THEN the output MUST contain only the selected subsection content
- AND the output MUST NOT include a generated footer
- AND the output MUST NOT include a full-article command

#### Scenario: Excerpt miss on an existing article suggests full article

- GIVEN the base lemma resolves to a DPD article
- AND no sufficiently useful subsection is found for the excerpt cue
- WHEN excerpt retrieval completes
- THEN the system MUST return an explicit excerpt-miss response
- AND the response MUST guide the user to `dlexa dpd <lemma>`

### Requirement: Excerpt Output Preserves Internal Links

Excerpt retrieval MUST preserve internal DPD links exactly as rendered today.

#### Scenario: Selected excerpt contains intra-article references

- GIVEN the selected excerpt subsection contains internal links or references
- WHEN the Markdown output is rendered
- THEN those links MUST be preserved as rendered
- AND the system MUST NOT neutralize or simplify them away

## MODIFIED Requirements

### Requirement: Citation and Reference Structure Remains Explicit

The system MUST preserve citation and reference structure strongly enough that a terminal or LLM reader can distinguish article body content, intra-article references, canonical source identity, canonical URL, edition marker, and consultation metadata. The system MUST NOT flatten those elements into a single opaque blob when the source distinguishes them.

#### Scenario: Intra-article references remain reusable as navigation targets

- GIVEN the article contains intra-article references rendered as reusable targets such as `lemma#fragment`
- WHEN the output is rendered for terminal/Markdown use
- THEN those references MUST remain readable and reusable as CLI navigation affordances
- AND the runtime MUST NOT emit targets that the deep-link capability cannot recognize as supported public input

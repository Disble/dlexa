# Delta for CLI — article-capabilities-deep-links-excerpts

## ADDED Requirements

### Requirement: Native DPD Deep-Link Syntax

The CLI MUST accept native DPD deep-link lookups in the form `dlexa dpd <lemma>#<fragment>`.

#### Scenario: Deep-link syntax routes as DPD lookup intent

- GIVEN the CLI is invoked as `dlexa dpd llamada de nota#S138516001183900101`
- WHEN the command arguments are valid
- THEN the system MUST route execution to the `dpd` module
- AND the request MUST preserve both the base lemma (`llamada de nota`) and fragment target (`S138516001183900101`)

#### Scenario: Deep-link missing base lemma keeps normal discovery fallback

- GIVEN the CLI is invoked as `dlexa dpd termino-inexistente#S123`
- WHEN the base lemma does not resolve as a DPD entry
- THEN the system MUST preserve the normal lookup discovery fallback
- AND the fallback MUST suggest `dlexa search termino-inexistente`

### Requirement: Native DPD Excerpt Flag

The CLI MUST accept native DPD excerpt retrieval in the form `dlexa dpd <lemma> --excerpt <texto>`.

#### Scenario: Excerpt flag routes as DPD excerpt intent

- GIVEN the CLI is invoked as `dlexa dpd coma --excerpt relativo`
- WHEN the command arguments are valid
- THEN the system MUST route execution to the `dpd` module
- AND the request MUST preserve the base lemma (`coma`) and one excerpt cue (`relativo`)

#### Scenario: Repeated excerpt flags are rejected

- GIVEN the CLI is invoked with repeated `--excerpt` flags
- WHEN the command arguments are processed
- THEN the system MUST return a Nivel 1 (Syntax) fallback
- AND the fallback MUST indicate that V1 accepts exactly one `--excerpt` value

### Requirement: URL Input Is Rejected for Deep Links

The CLI MUST reject full canonical DPD URLs as deep-link input and MUST teach the canonical `lemma#fragment` form instead.

#### Scenario: Canonical DPD URL is rejected with corrective guidance

- GIVEN the CLI is invoked as `dlexa dpd https://www.rae.es/dpd/llamada%20de%20nota#S138516001183900101`
- WHEN the arguments are processed
- THEN the system MUST return a Nivel 1 (Syntax) fallback
- AND the fallback MUST reject the URL input form
- AND the fallback MUST show the canonical public syntax `dlexa dpd <lemma>#<fragment>` with an example

## MODIFIED Requirements

### Requirement: Agent-Optimized Markdown Help

The CLI MUST provide help documentation formatted in Markdown, tailored for LLM consumption, providing clear syntax, actionable examples, command capabilities, accepted input shapes, and next-step guidance.

#### Scenario: DPD help includes new article-capability input shapes

- GIVEN a user or agent reads `dlexa dpd --help`
- WHEN the help text is displayed
- THEN it MUST document full-article lookup, deep-link lookup, and excerpt retrieval as distinct input shapes
- AND it MUST keep the examples literal and copyable

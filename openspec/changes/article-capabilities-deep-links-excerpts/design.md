# Design: Article Capabilities — Deep Links and Excerpts

## Technical Approach

Add two explicit article-capability branches to the existing lookup flow for `dpd`, while keeping the current lookup pipeline and renderer boundaries intact:

1. **Deep-link resolution** parses `lemma#fragment`, resolves the base article normally, finds the exact target inside the structured article, and renders only that fragment with a mandatory footer.
2. **Excerpt retrieval** resolves the base article normally, evaluates structured subsections against one free-text cue, selects exactly one best useful subsection, and renders only that subsection with no footer.

Both capabilities should debut on `dpd`, but their internal abstractions must remain compatible with later reuse across other article-oriented modules.

## Architecture Decisions

### Decision: Keep public deep-link grammar singular and exact

**Choice**: Support only `dlexa dpd <lemma>#<fragment>` for public deep-link navigation.
**Alternatives considered**: Separate `--fragment` flag; full canonical URL support; separate navigation command.
**Rationale**: A single public grammar avoids teaching LLMs multiple equivalent forms and preserves the distinction between exact article navigation and textual excerpt retrieval.

### Decision: Model excerpt retrieval as subsection selection, not paragraph matching

**Choice**: Return the most specific useful subsection node as the excerpt unit.
**Alternatives considered**: Single paragraph; multiple paragraphs stitched ad hoc; all matching subsections.
**Rationale**: The current article model is already hierarchical, and subsection-level output preserves examples and guidance that paragraph-only output would amputate.

### Decision: Markdown-first rollout

**Choice**: Support both capabilities in Markdown only for V1.
**Alternatives considered**: Day-one Markdown + JSON parity.
**Rationale**: Markdown already renders structured sections recursively, while JSON currently projects full-article content and would need separate result-contract design.

### Decision: Keep capability design reusable beyond DPD

**Choice**: Introduce internal request/result semantics that describe article navigation and article excerpt intent generically enough for future reuse.
**Alternatives considered**: Hard-code DPD-only logic in `cmd/` or in the DPD module surface.
**Rationale**: The user explicitly wants both capabilities to remain extractable into shared article/core behavior later.

### Decision: Keep excerpt-ranking implementation open, but evaluate libraries first

**Choice**: Leave the PRD/spec implementation-neutral while explicitly requiring technical design to evaluate library support before defaulting to hand-rolled ranking heuristics.
**Alternatives considered**: Commit to custom ranking now; commit to a search library now.
**Rationale**: The product contract does not depend on a specific ranking engine, but scalability concerns justify evaluating existing help before reinventing ranking logic.

## Data Flow

### Deep-link resolution

`dlexa dpd <lemma>#<fragment>`
→ Cobra `dpd` command parses user input
→ request carries base lemma + fragment target
→ lookup resolves base article through normal DPD path
→ article capability resolver finds exact fragment in structured article
→ Markdown renderer emits only that fragment + mandatory full-article footer

Failure split:

- base lemma missing → normal lookup discovery fallback (`dlexa search <lemma>`)
- base article resolved but fragment missing → article-navigation fallback (`dlexa dpd <lemma>`)

### Excerpt retrieval

`dlexa dpd <lemma> --excerpt <texto>`
→ Cobra `dpd` command parses one excerpt cue
→ request carries base lemma + excerpt intent
→ lookup resolves base article through normal DPD path
→ article capability resolver evaluates structured subsections
→ exactly one best useful subsection is selected
→ Markdown renderer emits only that subsection, preserving links as rendered

Failure split:

- base lemma missing → normal lookup discovery fallback (`dlexa search <lemma>`)
- base article resolved but no useful subsection found → excerpt miss fallback (`dlexa dpd <lemma>`)

## File Changes

| File | Action | Description |
|------|--------|-------------|
| `cmd/dlexa/dpd.go` | Modify | Parse deep-link input and add `--excerpt` flag with one-value semantics and URL rejection guidance |
| `internal/modules/interfaces.go` | Modify | Extend request contracts with article-capability intent fields |
| `internal/modules/lookup_helpers.go` | Modify | Preserve default lookup/search fallback split and route article-internal misses to full-article guidance |
| `internal/model/types.go` | Modify | Add capability intent/result metadata needed to render fragments versus excerpts cleanly |
| `internal/modules/dpd/module.go` | Modify | Integrate article-capability resolution into the DPD lookup flow |
| `internal/render/markdown.go` | Modify | Render exact fragment-only responses, excerpt subsection responses, and mandatory deep-link footer |
| `cmd/dlexa/dpd_test.go` | Modify | Add black-box CLI tests for grammar, `--excerpt`, and URL rejection |
| `internal/modules/dpd/module_test.go` | Modify | Add capability behavior coverage and miss-split tests |
| `internal/render/markdown_test.go` | Modify | Verify fragment-only rendering, excerpt subsection rendering, footer behavior, and link preservation |

## Interfaces / Contracts

The lookup request boundary will need explicit article-capability semantics. Exact field names remain a design choice, but the contract must distinguish at least:

```go
type LookupRequest struct {
    Query string
    Format string
    Sources []string
    NoCache bool

    ArticleTarget *ArticleTarget
}

type ArticleTarget struct {
    Mode string // full_article | deep_link | excerpt
    Lemma string
    Fragment string
    Excerpt string
}
```

The result contract must also let the renderer know whether it is rendering:

- a normal full article
- an exact fragment response
- an excerpt subsection response

without forcing Markdown or JSON-specific hacks into the command layer.

## Testing Strategy

| Layer | What to Test | Approach |
|-------|-------------|----------|
| CLI | Public grammar and rejection rules | Add black-box tests in `cmd/dlexa/dpd_test.go` for `lemma#fragment`, `--excerpt`, repeated `--excerpt` rejection, and full-URL rejection |
| Module | Capability resolution and miss split | Add DPD module tests for missing lemma vs missing fragment vs missing excerpt behavior |
| Renderer | Fragment vs excerpt output shape | Add Markdown tests proving deep-link footer presence, excerpt footer absence, exact-fragment scope, subsection scope, and preserved internal links |
| Integration-ish unit | Capability flow over structured article fixtures | Use structured article fixtures to prove navigation and excerpt selection operate before flat text rendering |

## Migration / Rollout

No migration is required. This is a CLI/request/model/render contract extension over the existing DPD article flow.

## Open Questions

- [ ] Exact internal field names for article-capability intent/result metadata.
- [ ] Exact deterministic ranking rule for choosing the best excerpt subsection.
- [ ] Whether capability resolution lives in a shared helper immediately or first in the DPD module with a clear extraction seam.

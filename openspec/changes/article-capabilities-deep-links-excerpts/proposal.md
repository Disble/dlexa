# Proposal: Article Capabilities — Deep Links and Excerpts

## Intent

Adopt two native article capabilities in `dlexa` that formalize emergent LLM behavior over DPD articles without depending on shell post-processing: exact deep-link resolution (`<lemma>#<fragment>`) and best-subsection excerpt retrieval (`--excerpt <texto>`).

## Scope

### In Scope
- Extend the `dpd` CLI surface to support `dlexa dpd <lemma>#<fragment>`.
- Extend the `dpd` CLI surface to support `dlexa dpd <lemma> --excerpt <texto>`.
- Define distinct success and miss contracts for deep-link resolution versus excerpt retrieval.
- Keep the initial rollout Markdown-only.
- Preserve future extraction paths so both capabilities can evolve into reusable article/core behavior beyond DPD.
- Reject full canonical URL input and steer users toward `lemma#fragment`.

### Out of Scope
- JSON support for these capabilities in V1.
- Multi-result excerpt retrieval.
- Repeated `--excerpt` flags or any mini query language.
- A separate navigation command such as `--goto`.
- Accepting full canonical DPD URLs as a supported public input form.

## Approach

1. Extend the CLI and lookup request contract so `dpd` can express either plain article lookup, exact fragment resolution, or excerpt retrieval explicitly.
2. Reuse the existing structured article model to resolve either an exact fragment or the single best useful subsection before rendering.
3. Keep Markdown as the only supported transport for V1 article-capability responses.
4. Preserve the normal lookup fallback for missing lemmas, while using full-article guidance for navigation/excerpt misses inside already-resolved articles.

## Affected Areas

| Area | Impact | Description |
|------|--------|-------------|
| `cmd/dlexa/dpd.go` | Modified | Add public grammar for deep links and `--excerpt` |
| `internal/modules/interfaces.go` | Modified | Express article-capability intent in module requests |
| `internal/modules/lookup_helpers.go` | Modified | Preserve lookup fallback split between lemma discovery and article-internal misses |
| `internal/model/types.go` | Modified | Carry deep-link/excerpt intent and result semantics over structured articles |
| `internal/render/markdown.go` | Modified | Render exact fragments, excerpt subsections, and mandatory deep-link footers |
| `openspec/specs/cli/spec.md` | Modified via delta | Formalize new CLI grammar and public constraints |
| `openspec/specs/dpd/spec.md` | Modified via delta | Formalize deep-link and excerpt product behavior |
| `openspec/specs/render/spec.md` | Modified via delta | Formalize Markdown-only rollout and distinct rendering contracts |
| `openspec/specs/architecture/spec.md` | Modified via delta | Require reusable article-capability design beyond DPD |

## Risks

| Risk | Likelihood | Mitigation |
|------|------------|------------|
| Deep links accidentally behave like fuzzy lookup | Medium | Keep public syntax singular and exact: `lemma#fragment` only |
| Excerpt retrieval drifts into mini-search results | Medium | Lock V1 to one `--excerpt` value and one winning subsection |
| JSON scope inflates implementation cost | High | Make Markdown-only V1 explicit in spec and tasks |
| DPD-only implementation blocks reuse later | Medium | Add explicit architecture requirement for reusable article capabilities |

## Rollback Plan

Revert the new CLI grammar, request-model additions, and rendering branches for fragment/excerpt responses, restoring `dpd` to full-article lookup only.

## Dependencies

- Existing structured article model in `internal/model/types.go`
- Existing recursive Markdown article rendering in `internal/render/markdown.go`
- Existing DPD lookup pipeline (`fetch -> parse -> normalize -> render`)

## Success Criteria

- [ ] `dlexa dpd <lemma>#<fragment>` returns only the exact fragment plus a mandatory full-article footer.
- [ ] Missing lemma in deep-link syntax falls back to `dlexa search <lemma>`.
- [ ] Existing lemma plus missing fragment falls back to `dlexa dpd <lemma>`.
- [ ] Full canonical URL input is rejected with corrective guidance toward `lemma#fragment`.
- [ ] `dlexa dpd <lemma> --excerpt <texto>` returns exactly one best useful subsection, with no footer.
- [ ] Excerpt misses on existing articles guide to `dlexa dpd <lemma>`.
- [ ] V1 ships in Markdown only.

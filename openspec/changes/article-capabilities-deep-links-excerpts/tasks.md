# Tasks: Article Capabilities — Deep Links and Excerpts

## SDD 1: CLI grammar scaffold

- [ ] 1.1 Add failing CLI tests in `cmd/dlexa/dpd_test.go` for `dlexa dpd <lemma>#<fragment>`, single `--excerpt`, repeated `--excerpt` rejection, URL rejection, and updated help examples.
- [ ] 1.2 Implement Cobra parsing in `cmd/dlexa/dpd.go` for deep-link and `--excerpt` syntax only, without alternate public forms.
- [ ] 1.3 Self-evaluate SDD 1 with `go test ./cmd/dlexa`.

## SDD 2: Request and fallback contract

- [ ] 2.1 Add failing tests in `internal/modules/dpd/module_test.go` and/or `internal/modules/lookup_helpers_test.go` for article-target metadata and miss split between lemma discovery and article-internal misses.
- [ ] 2.2 Extend `internal/modules/interfaces.go`, `internal/modules/lookup_helpers.go`, and `internal/model/types.go` to carry explicit deep-link/excerpt intent and preserve fallback rules.
- [ ] 2.3 Self-evaluate SDD 2 with `go test ./internal/modules/...`.

## SDD 3: Exact deep-link resolution

- [ ] 3.1 Add failing tests for exact fragment selection, fragment-miss fallback to `dlexa dpd <lemma>`, and mandatory footer rendering in `internal/modules/dpd/module_test.go` and `internal/render/markdown_test.go`.
- [ ] 3.2 Implement deep-link resolution over structured DPD sections in `internal/modules/dpd/module.go` and `internal/render/markdown.go`.
- [ ] 3.3 Self-evaluate SDD 3 with `go test ./internal/modules/dpd ./internal/render`.

## SDD 4: Excerpt subsection retrieval

- [ ] 4.1 Add failing tests for one winning subsection, subsection-not-paragraph scope, preserved internal links, and excerpt-miss fallback to `dlexa dpd <lemma>`.
- [ ] 4.2 Implement deterministic best-subsection selection and excerpt-only Markdown rendering in `internal/modules/dpd/module.go` and `internal/render/markdown.go`.
- [ ] 4.3 Self-evaluate SDD 4 with `go test ./internal/modules/dpd ./internal/render`.

## SDD 5: Reusable article-capability seam

- [ ] 5.1 Extract shared helpers/types so deep-link and excerpt logic stop looking DPD-only and preserve a future reusable article/core seam.
- [ ] 5.2 Add regression tests proving refactor preserved deep-link and excerpt behavior unchanged.
- [ ] 5.3 Self-evaluate SDD 5 with `go test ./internal/modules/... ./internal/render/... ./internal/app/...`.

## SDD 6: Final verification

- [ ] 6.1 Run full regression suite with `go test ./...`.
- [ ] 6.2 Run repo lint with `go tool --modfile=golangci-lint.mod golangci-lint run ./...`.
- [ ] 6.3 Verify the implemented behavior still matches the OpenSpec deltas in `openspec/changes/article-capabilities-deep-links-excerpts/specs/`.

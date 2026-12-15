// Package gtg adapts Glosario de términos gramaticales lookup behavior to the shared module contract.
package gtg

import (
	"context"
	"fmt"
	"strings"

	"github.com/Disble/dlexa/internal/fetch"
	"github.com/Disble/dlexa/internal/model"
	"github.com/Disble/dlexa/internal/modules"
	"github.com/Disble/dlexa/internal/query"
	"github.com/Disble/dlexa/internal/render"
	searchsvc "github.com/Disble/dlexa/internal/search"
)

const (
	moduleName   = "gtg"
	moduleSource = "Glosario de términos gramaticales"
)

// Module adapts the GTG lookup service to the shared module contract.
type Module struct {
	lookup    query.Looker
	searcher  searchsvc.Searcher
	renderers render.RendererResolver
}

// New creates a GTG module. The searcher finds the numbered homonyms of a missing entry.
func New(lookup query.Looker, searcher searchsvc.Searcher, renderers render.RendererResolver) *Module {
	return &Module{lookup: lookup, searcher: searcher, renderers: renderers}
}

// LookupForTesting exposes the wired lookup service for app wiring tests.
func (m *Module) LookupForTesting() query.Looker { return m.lookup }

// Name returns the semantic module name.
func (m *Module) Name() string { return moduleName }

// Command returns the public CLI command for this module.
func (m *Module) Command() string { return moduleName }

// Execute resolves the lookup and renders a structured lookup response.
func (m *Module) Execute(ctx context.Context, req modules.Request) (modules.Response, error) {
	return modules.ExecuteLookupModule(ctx, req, m.lookup, m.renderers, modules.LookupModuleOptions{
		ModuleName:      moduleName,
		ModuleSource:    moduleSource,
		MissingFallback: modules.DefaultLookupMissingFallback(moduleName),
		ResultFallback: func(lookupReq model.LookupRequest, result model.LookupResult) *model.FallbackEnvelope {
			return m.missingEntryFallback(ctx, lookupReq, result)
		},
	})
}

// missingEntryFallback turns the not-found problem reported by the source into the shared fallback,
// or into the list of numbered homonyms when the term has them.
func (m *Module) missingEntryFallback(ctx context.Context, req model.LookupRequest, result model.LookupResult) *model.FallbackEnvelope {
	for _, problem := range result.Problems {
		if problem.Code != model.ProblemCodeArticleNotFound {
			continue
		}
		if homonyms := m.homonymLines(ctx, req); homonyms != "" {
			fallback := modules.NotFoundFallbackWithSuggestion(moduleName, req.Query, "Elegí una entrada:"+homonyms, "")
			fallback.Message = fmt.Sprintf("«%s» tiene varias entradas numeradas en el GTG.", req.Query)
			return fallback
		}
		return modules.DefaultLookupMissingFallback(moduleName)(req, result)
	}
	return nil
}

// homonymLines lists the numbered entries that share the requested term, such as tema1 and tema2 for "tema".
func (m *Module) homonymLines(ctx context.Context, req model.LookupRequest) string {
	result, err := m.searcher.Search(ctx, model.SearchRequest{Query: req.Query, Format: req.Format, Sources: []string{moduleName}, NoCache: req.NoCache})
	if err != nil {
		return "" // The entry is missing either way; only the extra help is lost.
	}
	var lines strings.Builder
	for _, candidate := range result.Candidates {
		// Only homonyms carry a title: their label plus the number.
		if candidate.Title != "" && fetch.GTGEntrySlug(candidate.DisplayText) == fetch.GTGEntrySlug(req.Query) {
			fmt.Fprintf(&lines, "\n  - %s: `dlexa gtg %s`", candidate.Title, candidate.ID)
		}
	}
	return lines.String()
}

// Package dpd adapts DPD lookup behavior to the shared module contract.
package dpd

import (
	"context"
	"strings"

	"github.com/Disble/dlexa/internal/model"
	"github.com/Disble/dlexa/internal/modules"
	"github.com/Disble/dlexa/internal/query"
	"github.com/Disble/dlexa/internal/render"
)

const (
	moduleName   = "dpd"
	moduleSource = "Diccionario panhispánico de dudas"
)

// Module adapts the lookup service to the shared module contract.
type Module struct {
	lookup    query.Looker
	renderers render.RendererResolver
}

// New creates a DPD module.
func New(lookup query.Looker, renderers render.RendererResolver) *Module {
	return &Module{lookup: lookup, renderers: renderers}
}

// LookupForTesting exposes the wired lookup service for app wiring tests.
func (m *Module) LookupForTesting() query.Looker { return m.lookup }

// Name returns the semantic module name.
func (m *Module) Name() string { return moduleName }

// Command returns the public CLI command for this module.
func (m *Module) Command() string { return moduleName }

// Execute resolves the lookup, preserving JSON compatibility while offloading final envelope rendering.
func (m *Module) Execute(ctx context.Context, req modules.Request) (modules.Response, error) {
	lookupReq := modules.BuildLookupRequest(req, moduleName)
	result, err := m.lookup.Lookup(ctx, lookupReq)
	if err != nil {
		return modules.Response{
			Title:      lookupReq.Query,
			Source:     moduleSource,
			CacheState: modules.CacheState(false),
			Format:     lookupReq.Format,
			Fallback:   modules.FallbackFromError(moduleName, lookupReq.Query, lookupReq.Format, err),
		}, nil
	}

	modules.ApplyArticleTargetResult(&result, lookupReq)

	renderer, err := m.renderers.Renderer(lookupReq.Format)
	if err != nil {
		return modules.Response{}, err
	}
	body, err := renderer.Render(ctx, result)
	if err != nil {
		return modules.Response{}, err
	}
	response := modules.Response{
		Title:      lookupReq.Query,
		Source:     moduleSource,
		CacheState: modules.CacheState(result.CacheHit),
		Format:     lookupReq.Format,
		Body:       body,
	}
	if len(result.Entries) == 0 && len(result.Misses) > 0 {
		response.Fallback = fallbackFromMiss(lookupReq, result.Misses[0])
	}
	return response, nil
}

func fallbackFromMiss(req model.LookupRequest, miss model.LookupMiss) *model.FallbackEnvelope {
	nextCommand := "dlexa search " + strings.TrimSpace(req.Query)
	suggestion := "Probá con `dlexa search <consulta>` para descubrir la ruta correcta."
	if miss.NextAction != nil && strings.TrimSpace(miss.NextAction.Command) != "" {
		nextCommand = strings.TrimSpace(miss.NextAction.Command)
		if miss.NextAction.Kind == model.LookupNextActionKindLookup {
			suggestion = "Probá con `dlexa dpd <termino>` para abrir la entrada completa."
		}
	}
	return modules.NotFoundFallbackWithSuggestion(moduleName, miss.Query, suggestion, nextCommand)
}

package gtg

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/Disble/dlexa/internal/model"
	"github.com/Disble/dlexa/internal/modules"
	modtest "github.com/Disble/dlexa/internal/modules/testsupport"
)

func TestModuleLooksUpTheGTGSource(t *testing.T) {
	lookup := &modtest.LookupStub{Result: model.LookupResult{Entries: []model.Entry{{Headword: "adverbio"}}}}
	module := New(lookup, nil, &modtest.RenderersStub{RendererValue: &modtest.RendererStub{Payload: []byte("# adverbio")}})

	response, err := module.Execute(context.Background(), modules.Request{Query: "adverbio", Format: "markdown"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if got := lookup.Request.Sources; len(got) != 1 || got[0] != "gtg" {
		t.Fatalf("lookup sources = %q, want [gtg]", got)
	}
	if response.Source != "Glosario de términos gramaticales" || string(response.Body) != "# adverbio" || response.Fallback != nil {
		t.Fatalf("response = %#v", response)
	}
}

type searcherStub struct {
	requests []model.SearchRequest
	result   model.SearchResult
	err      error
}

func (s *searcherStub) Search(_ context.Context, request model.SearchRequest) (model.SearchResult, error) {
	s.requests = append(s.requests, request)
	return s.result, s.err
}

func TestModuleResolvesMissingEntries(t *testing.T) {
	homonyms := []model.SearchCandidate{
		{Title: "tema (1)", DisplayText: "tema", ID: "tema1"},
		{Title: "tema (2)", DisplayText: "tema", ID: "tema2"},
		{DisplayText: "tema verbal", ID: "tema-verbal"},
		{Title: "tema verbal (1)", DisplayText: "tema verbal", ID: "tema-verbal1"},
	}
	tests := []struct {
		name            string
		query           string
		searcher        *searcherStub
		wantSuggestion  string
		wantNextCommand string
	}{
		{"homonyms are listed", "Tema", &searcherStub{result: model.SearchResult{Candidates: homonyms}}, "Elegí una entrada:\n  - tema (1): `dlexa gtg tema1`\n  - tema (2): `dlexa gtg tema2`", ""},
		{"similar terms are not homonyms", "tem", &searcherStub{result: model.SearchResult{Candidates: homonyms}}, "Probá con `dlexa search <consulta>` para descubrir la ruta correcta.", "dlexa search tem"},
		{"failed index", "tema", &searcherStub{err: errors.New("blocked")}, "Probá con `dlexa search <consulta>` para descubrir la ruta correcta.", "dlexa search tema"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// The lookup service reports a source failure inside the result, not as an error.
			notFound := model.Problem{Code: model.ProblemCodeArticleNotFound, Message: "article not found", Source: "gtg", Severity: model.ProblemSeverityError}
			module := New(&modtest.LookupStub{Result: model.LookupResult{Problems: []model.Problem{notFound}}}, tt.searcher, &modtest.RenderersStub{RendererValue: &modtest.RendererStub{}})

			response, err := module.Execute(context.Background(), modules.Request{Query: tt.query, Format: "markdown", NoCache: true})
			if err != nil {
				t.Fatalf("Execute() error = %v", err)
			}
			fallback := response.Fallback
			if fallback == nil || fallback.Kind != model.FallbackKindNotFound || fallback.Suggestion != tt.wantSuggestion || fallback.NextCommand != tt.wantNextCommand {
				t.Fatalf("fallback = %#v", fallback)
			}
			if len(tt.searcher.requests) != 1 {
				t.Fatalf("index requests = %d, want 1", len(tt.searcher.requests))
			}
			if got := tt.searcher.requests[0]; got.Query != tt.query || !slices.Equal(got.Sources, []string{"gtg"}) || !got.NoCache {
				t.Errorf("index request = %#v", got)
			}
		})
	}
}

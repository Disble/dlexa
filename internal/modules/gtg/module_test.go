package gtg

import (
	"context"
	"testing"

	"github.com/Disble/dlexa/internal/model"
	"github.com/Disble/dlexa/internal/modules"
	modtest "github.com/Disble/dlexa/internal/modules/testsupport"
)

func TestModuleLooksUpTheGTGSource(t *testing.T) {
	lookup := &modtest.LookupStub{Result: model.LookupResult{Entries: []model.Entry{{Headword: "adverbio"}}}}
	module := New(lookup, &modtest.RenderersStub{RendererValue: &modtest.RendererStub{Payload: []byte("# adverbio")}})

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

func TestModuleMapsMissingEntryIntoNotFoundFallback(t *testing.T) {
	// The lookup service reports a source failure inside the result, not as an error.
	notFound := model.Problem{Code: model.ProblemCodeArticleNotFound, Message: "article not found", Source: "gtg", Severity: model.ProblemSeverityError}
	module := New(&modtest.LookupStub{Result: model.LookupResult{Problems: []model.Problem{notFound}}}, &modtest.RenderersStub{RendererValue: &modtest.RendererStub{}})

	response, err := module.Execute(context.Background(), modules.Request{Query: "inexistente", Format: "markdown"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if response.Fallback == nil || response.Fallback.Kind != model.FallbackKindNotFound || response.Fallback.NextCommand != "dlexa search inexistente" {
		t.Fatalf("fallback = %#v", response.Fallback)
	}
}

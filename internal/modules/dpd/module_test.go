package dpd

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Disble/dlexa/internal/model"
	"github.com/Disble/dlexa/internal/modules"
	"github.com/Disble/dlexa/internal/render"
)

func TestModuleTranslatesRequestsAndReturnsStructuredFallbacks(t *testing.T) {
	lookup := &dpdLookupStub{result: model.LookupResult{Request: model.LookupRequest{Query: "solo", Format: "markdown"}, CacheHit: true, Entries: []model.Entry{{Headword: "solo", Content: "contenido"}}}}
	renderers := &dpdRenderersStub{renderer: &dpdRendererStub{payload: []byte("## DPD\ncontenido")}}
	module := New(lookup, renderers)

	response, err := module.Execute(context.Background(), modules.Request{Query: "solo", Format: "markdown", NoCache: true, Sources: []string{"dpd"}, ArticleTarget: model.ArticleTarget{Kind: model.ArticleTargetKindDeepLink, Fragment: "S138516001942700104"}})
	if err != nil {
		t.Fatalf("Execute() success error = %v", err)
	}
	if lookup.request.Query != "solo" || lookup.request.Format != "markdown" || !lookup.request.NoCache {
		t.Fatalf("lookup request = %#v", lookup.request)
	}
	if lookup.request.ArticleTarget == nil || lookup.request.ArticleTarget.Kind != model.ArticleTargetKindDeepLink || lookup.request.ArticleTarget.Fragment != "S138516001942700104" {
		t.Fatalf("lookup article target = %#v", lookup.request.ArticleTarget)
	}
	if renderers.renderer.(*dpdRendererStub).result.Request.ArticleTarget == nil || renderers.renderer.(*dpdRendererStub).result.Request.ArticleTarget.Kind != model.ArticleTargetKindDeepLink {
		t.Fatalf("render request article target = %#v", renderers.renderer.(*dpdRendererStub).result.Request.ArticleTarget)
	}
	if response.Title != "solo" || response.CacheState != modules.CacheState(true) {
		t.Fatalf("response = %#v", response)
	}
	if string(response.Body) != "## DPD\ncontenido" || response.Fallback != nil {
		t.Fatalf("response = %#v", response)
	}

	lookup.result = model.LookupResult{Request: model.LookupRequest{Query: "llamada de nota", Format: "markdown", ArticleTarget: &model.ArticleTarget{Kind: model.ArticleTargetKindDeepLink, Fragment: "ESTONOEXISTE"}}, Misses: []model.LookupMiss{{Kind: model.LookupMissKindFragmentNotFound, Query: "llamada de nota#ESTONOEXISTE", NextAction: &model.LookupNextAction{Kind: model.LookupNextActionKindLookup, Query: "llamada de nota", Command: "dlexa dpd llamada de nota"}}}}
	renderers.renderer = &dpdRendererStub{payload: []byte("json-compatible-body")}
	response, err = module.Execute(context.Background(), modules.Request{Query: "llamada de nota", Format: "json", Sources: []string{"dpd"}, ArticleTarget: model.ArticleTarget{Kind: model.ArticleTargetKindDeepLink, Fragment: "ESTONOEXISTE"}})
	if err != nil {
		t.Fatalf("Execute() miss error = %v", err)
	}
	if response.Fallback == nil || response.Fallback.Kind != model.FallbackKindNotFound || response.Fallback.NextCommand != "dlexa dpd llamada de nota" {
		t.Fatalf("fallback = %#v", response.Fallback)
	}
	if response.Fallback.Suggestion != "Probá con `dlexa dpd <termino>` para abrir la entrada completa." {
		t.Fatalf("fallback suggestion = %q", response.Fallback.Suggestion)
	}
	if string(response.Body) != "json-compatible-body" {
		t.Fatalf("body = %q, want rendered json-compatible payload", string(response.Body))
	}
}

func TestModuleResolvesDeepLinkToMatchedSectionOnly(t *testing.T) {
	lookup := &dpdLookupStub{result: model.LookupResult{
		Entries: []model.Entry{{
			Headword: "bien",
			Article: &model.Article{
				Lemma: "bien",
				Sections: []model.Section{
					{Label: "1.", Fragment: "S1", Blocks: []model.Block{{Kind: model.ArticleBlockKindParagraph, Paragraph: &model.Paragraph{Markdown: "Uno"}}}, Paragraphs: []model.Paragraph{{Markdown: "Uno"}}},
					{Label: "6.", Title: "más bien.", Fragment: "S1590507271213267522", Blocks: []model.Block{{Kind: model.ArticleBlockKindParagraph, Paragraph: &model.Paragraph{Markdown: "Seis"}}}, Paragraphs: []model.Paragraph{{Markdown: "Seis"}}},
				},
			},
		}},
	}}
	renderer := &dpdRendererStub{payload: []byte("fragment-body")}
	module := New(lookup, &dpdRenderersStub{renderer: renderer})

	response, err := module.Execute(context.Background(), modules.Request{Query: "bien", Format: "markdown", Sources: []string{"dpd"}, ArticleTarget: model.ArticleTarget{Kind: model.ArticleTargetKindDeepLink, Fragment: "S1590507271213267522"}})
	if err != nil {
		t.Fatalf("Execute() deep-link error = %v", err)
	}
	if response.Fallback != nil {
		t.Fatalf("fallback = %#v, want nil", response.Fallback)
	}
	if got := renderer.result.Request.ArticleTarget; got == nil || got.Kind != model.ArticleTargetKindDeepLink || got.Fragment != "S1590507271213267522" {
		t.Fatalf("render request article target = %#v", got)
	}
	if got := renderer.result.Request.Query; got != "bien" {
		t.Fatalf("render query = %q, want bien", got)
	}
	if got := len(renderer.result.Entries); got != 1 {
		t.Fatalf("render entries = %d, want 1", got)
	}
	article := renderer.result.Entries[0].Article
	if article == nil {
		t.Fatal("render article = nil")
	}
	if got := len(article.Sections); got != 1 {
		t.Fatalf("render sections = %d, want 1", got)
	}
	if article.Sections[0].Fragment != "S1590507271213267522" || article.Sections[0].Label != "6." {
		t.Fatalf("render section = %#v", article.Sections[0])
	}
}

func TestModuleSelectsBestExcerptSubsectionOnly(t *testing.T) {
	lookup := &dpdLookupStub{result: model.LookupResult{
		Entries: []model.Entry{{
			Headword: "bien",
			Article: &model.Article{
				Lemma: "bien",
				Sections: []model.Section{
					{Label: "5.", Title: "bien que.", Fragment: "S5", Blocks: []model.Block{{Kind: model.ArticleBlockKindParagraph, Paragraph: &model.Paragraph{Markdown: "Locución conjuntiva concesiva equivalente a aunque."}}}, Paragraphs: []model.Paragraph{{Markdown: "Locución conjuntiva concesiva equivalente a aunque."}}},
					{Label: "6.", Title: "más bien.", Fragment: "S6", Blocks: []model.Block{{Kind: model.ArticleBlockKindParagraph, Paragraph: &model.Paragraph{Markdown: "Locución adverbial que se usa con distintos valores:"}}}, Paragraphs: []model.Paragraph{{Markdown: "Locución adverbial que se usa con distintos valores:"}}, Children: []model.Section{
						{Label: "a)", Fragment: "Sa", Blocks: []model.Block{{Kind: model.ArticleBlockKindParagraph, Paragraph: &model.Paragraph{Markdown: "Para introducir una rectificación o una matización."}}}, Paragraphs: []model.Paragraph{{Markdown: "Para introducir una rectificación o una matización."}}},
						{Label: "b)", Fragment: "Sb", Blocks: []model.Block{{Kind: model.ArticleBlockKindParagraph, Paragraph: &model.Paragraph{Markdown: "Con el sentido de en cierto modo, de alguna manera."}}}, Paragraphs: []model.Paragraph{{Markdown: "Con el sentido de en cierto modo, de alguna manera."}}},
					}},
				},
			},
		}},
	}}
	renderer := &dpdRendererStub{payload: []byte("excerpt-body")}
	module := New(lookup, &dpdRenderersStub{renderer: renderer})

	response, err := module.Execute(context.Background(), modules.Request{Query: "bien", Format: "markdown", Sources: []string{"dpd"}, ArticleTarget: model.ArticleTarget{Kind: model.ArticleTargetKindExcerpt, ExcerptQuery: "rectificacion"}})
	if err != nil {
		t.Fatalf("Execute() excerpt error = %v", err)
	}
	if response.Fallback != nil {
		t.Fatalf("fallback = %#v, want nil", response.Fallback)
	}
	if got := renderer.result.Request.ArticleTarget; got == nil || got.Kind != model.ArticleTargetKindExcerpt || got.ExcerptQuery != "rectificacion" {
		t.Fatalf("render request article target = %#v", got)
	}
	article := renderer.result.Entries[0].Article
	if article == nil {
		t.Fatal("render article = nil")
	}
	if got := len(article.Sections); got != 1 {
		t.Fatalf("render sections = %d, want 1", got)
	}
	if article.Sections[0].Label != "a)" || article.Sections[0].Fragment != "Sa" {
		t.Fatalf("selected section = %#v", article.Sections[0])
	}
	if strings.Contains(article.Sections[0].Paragraphs[0].Markdown, "Locución adverbial que se usa") {
		t.Fatalf("selected section should be most specific child, got %#v", article.Sections[0])
	}
}

func TestModuleReturnsExcerptMissGuidingToFullArticle(t *testing.T) {
	lookup := &dpdLookupStub{result: model.LookupResult{
		Entries: []model.Entry{{
			Headword: "bien",
			Article: &model.Article{
				Lemma:    "bien",
				Sections: []model.Section{{Label: "1.", Fragment: "S1", Blocks: []model.Block{{Kind: model.ArticleBlockKindParagraph, Paragraph: &model.Paragraph{Markdown: "Uno"}}}, Paragraphs: []model.Paragraph{{Markdown: "Uno"}}}},
			},
		}},
	}}
	renderers := &dpdRenderersStub{renderer: &dpdRendererStub{payload: []byte("excerpt-miss-body")}}
	module := New(lookup, renderers)

	response, err := module.Execute(context.Background(), modules.Request{Query: "bien", Format: "markdown", Sources: []string{"dpd"}, ArticleTarget: model.ArticleTarget{Kind: model.ArticleTargetKindExcerpt, ExcerptQuery: "inexistente total"}})
	if err != nil {
		t.Fatalf("Execute() excerpt miss error = %v", err)
	}
	if response.Fallback == nil {
		t.Fatal("fallback = nil, want not_found fallback")
	}
	if response.Fallback.Kind != model.FallbackKindNotFound || response.Fallback.NextCommand != "dlexa dpd bien" {
		t.Fatalf("fallback = %#v", response.Fallback)
	}
	if response.Fallback.Suggestion != "Probá con `dlexa dpd <termino>` para abrir la entrada completa." {
		t.Fatalf("fallback suggestion = %q", response.Fallback.Suggestion)
	}
	if got := renderers.renderer.(*dpdRendererStub).result.Misses; len(got) != 1 || got[0].Kind != model.LookupMissKindExcerptNotFound {
		t.Fatalf("render misses = %#v", got)
	}
}

type dpdLookupStub struct {
	request model.LookupRequest
	result  model.LookupResult
	err     error
}

func (s *dpdLookupStub) Lookup(_ context.Context, request model.LookupRequest) (model.LookupResult, error) {
	s.request = request
	return s.result, s.err
}

type dpdRenderersStub struct{ renderer render.Renderer }

func (s *dpdRenderersStub) Renderer(string) (render.Renderer, error) { return s.renderer, nil }

type dpdRendererStub struct {
	payload []byte
	result  model.LookupResult
}

func (s *dpdRendererStub) Format() string { return "markdown" }
func (s *dpdRendererStub) Render(_ context.Context, result model.LookupResult) ([]byte, error) {
	s.result = result
	return s.payload, nil
}

func TestModulePreservesJSONLookupSchema(t *testing.T) {
	lookup := &dpdLookupStub{result: model.LookupResult{Request: model.LookupRequest{Query: "solo", Format: "json"}, Entries: []model.Entry{{Headword: "solo", Content: "contenido"}}}}
	jsonBody, _ := json.Marshal(lookup.result)
	module := New(lookup, &dpdRenderersStub{renderer: &dpdRendererStub{payload: jsonBody}})

	response, err := module.Execute(context.Background(), modules.Request{Query: "solo", Format: "json", Sources: []string{"dpd"}})
	if err != nil {
		t.Fatalf("Execute() json error = %v", err)
	}
	if response.Fallback != nil {
		t.Fatalf("fallback = %#v, want nil on successful json response", response.Fallback)
	}
	if !strings.Contains(string(response.Body), `"Entries"`) {
		t.Fatalf("body = %s, want legacy lookup JSON schema", string(response.Body))
	}
}

package modules

import (
	"context"
	"reflect"
	"testing"

	"github.com/Disble/dlexa/internal/model"
	modtest "github.com/Disble/dlexa/internal/modules/testsupport"
)

var buildLookupRequestCases = []struct {
	name          string
	request       Request
	defaultSource string
	want          model.LookupRequest
}{
	{
		name:          "trims fields and injects default source",
		request:       Request{Query: "  tilde  ", Format: " markdown ", NoCache: true},
		defaultSource: "duda-linguistica",
		want:          model.LookupRequest{Query: "tilde", Format: "markdown", Sources: []string{"duda-linguistica"}, NoCache: true},
	},
	{
		name:          "preserves provided sources",
		request:       Request{Query: "solo", Format: "json", Sources: []string{"espanol-al-dia"}, ArticleTarget: model.ArticleTarget{Kind: model.ArticleTargetKindDeepLink, Fragment: "S138"}},
		defaultSource: "ignored",
		want:          model.LookupRequest{Query: "solo", Format: "json", Sources: []string{"espanol-al-dia"}, ArticleTarget: &model.ArticleTarget{Kind: model.ArticleTargetKindDeepLink, Fragment: "S138"}},
	},
}

func TestBuildLookupRequest(t *testing.T) {
	for _, tt := range buildLookupRequestCases {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildLookupRequest(tt.request, tt.defaultSource)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("BuildLookupRequest() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestExecuteLookupModuleUsesDefaultNotFoundFallback(t *testing.T) {
	lookup := &modtest.LookupStub{Result: model.LookupResult{Misses: []model.LookupMiss{{Kind: model.LookupMissKindGenericNotFound, Query: "solo"}}}}
	renderer := &modtest.RendererStub{FormatValue: "markdown", Payload: []byte("unused")}

	response, err := ExecuteLookupModule(
		context.Background(),
		Request{Query: "solo", Format: "markdown"},
		lookup,
		&modtest.RenderersStub{RendererValue: renderer},
		LookupModuleOptions{ModuleName: "espanol-al-dia", ModuleSource: "Español al día"},
	)
	if err != nil {
		t.Fatalf("ExecuteLookupModule() error = %v", err)
	}
	if response.Fallback == nil || response.Fallback.Kind != model.FallbackKindNotFound {
		t.Fatalf("fallback = %#v, want not_found fallback", response.Fallback)
	}
	if response.Fallback.NextCommand != "dlexa search solo" {
		t.Fatalf("next command = %q, want dlexa search solo", response.Fallback.NextCommand)
	}
	if got := lookup.Request.Sources; len(got) != 1 || got[0] != "espanol-al-dia" {
		t.Fatalf("lookup sources = %#v, want [\"espanol-al-dia\"]", got)
	}
}

func TestApplyArticleTargetResultResolvesDeepLinkAndExcerptWithoutDPDSpecificModuleCode(t *testing.T) {
	t.Run("deep link", func(t *testing.T) {
		result := model.LookupResult{Entries: []model.Entry{{
			Headword: "bien",
			Article: &model.Article{
				Lemma: "bien",
				Sections: []model.Section{
					{
						Label:    "1.",
						Fragment: "S1",
						Blocks: []model.Block{{
							Kind:      model.ArticleBlockKindParagraph,
							Paragraph: &model.Paragraph{Markdown: "Uno"},
						}},
					},
					{
						Label:    "6.",
						Fragment: "S6",
						Blocks: []model.Block{{
							Kind:      model.ArticleBlockKindParagraph,
							Paragraph: &model.Paragraph{Markdown: "Seis"},
						}},
					},
				},
			},
		}}}
		lookupReq := model.LookupRequest{Query: "bien", Format: "markdown", ArticleTarget: &model.ArticleTarget{Kind: model.ArticleTargetKindDeepLink, Fragment: "S6"}}

		ok := ApplyArticleTargetResult(&result, lookupReq)
		if !ok {
			t.Fatal("ApplyArticleTargetResult() = false, want true")
		}
		if got := len(result.Entries[0].Article.Sections); got != 1 {
			t.Fatalf("selected sections = %d, want 1", got)
		}
		if got := result.Entries[0].Article.Sections[0].Fragment; got != "S6" {
			t.Fatalf("selected fragment = %q, want S6", got)
		}
	})

	t.Run("excerpt", func(t *testing.T) {
		result := model.LookupResult{Entries: []model.Entry{{
			Headword: "bien",
			Article: &model.Article{
				Lemma: "bien",
				Sections: []model.Section{{
					Label:    "6.",
					Title:    "más bien.",
					Fragment: "S6",
					Blocks: []model.Block{{
						Kind:      model.ArticleBlockKindParagraph,
						Paragraph: &model.Paragraph{Markdown: "Locución adverbial que se usa con distintos valores:"},
					}},
					Children: []model.Section{{
						Label:    "a)",
						Fragment: "Sa",
						Blocks: []model.Block{{
							Kind:      model.ArticleBlockKindParagraph,
							Paragraph: &model.Paragraph{Markdown: "Para introducir una rectificación o una matización."},
						}},
						Paragraphs: []model.Paragraph{{Markdown: "Para introducir una rectificación o una matización."}},
					}},
				}},
			},
		}}}
		lookupReq := model.LookupRequest{Query: "bien", Format: "markdown", ArticleTarget: &model.ArticleTarget{Kind: model.ArticleTargetKindExcerpt, ExcerptQuery: "rectificacion"}}

		ok := ApplyArticleTargetResult(&result, lookupReq)
		if !ok {
			t.Fatal("ApplyArticleTargetResult() = false, want true")
		}
		if got := len(result.Entries[0].Article.Sections); got != 1 {
			t.Fatalf("selected sections = %d, want 1", got)
		}
		if got := result.Entries[0].Article.Sections[0].Label; got != "a)" {
			t.Fatalf("selected label = %q, want a)", got)
		}
	})
}

func TestApplyArticleTargetResultCreatesArticleLocalMisses(t *testing.T) {
	t.Run("fragment miss", func(t *testing.T) {
		result := model.LookupResult{Entries: []model.Entry{{Headword: "bien", Article: &model.Article{Lemma: "bien", Sections: []model.Section{{Label: "1.", Fragment: "S1"}}}}}}
		lookupReq := model.LookupRequest{Query: "bien", Format: "markdown", ArticleTarget: &model.ArticleTarget{Kind: model.ArticleTargetKindDeepLink, Fragment: "S404"}}

		ok := ApplyArticleTargetResult(&result, lookupReq)
		if ok {
			t.Fatal("ApplyArticleTargetResult() = true, want false on miss")
		}
		if len(result.Misses) != 1 || result.Misses[0].Kind != model.LookupMissKindFragmentNotFound {
			t.Fatalf("misses = %#v", result.Misses)
		}
		if result.Misses[0].NextAction == nil || result.Misses[0].NextAction.Command != "dlexa dpd bien" {
			t.Fatalf("next action = %#v", result.Misses[0].NextAction)
		}
	})

	t.Run("excerpt miss", func(t *testing.T) {
		result := model.LookupResult{Entries: []model.Entry{{
			Headword: "bien",
			Article: &model.Article{
				Lemma: "bien",
				Sections: []model.Section{{
					Label:    "1.",
					Fragment: "S1",
					Blocks: []model.Block{{
						Kind:      model.ArticleBlockKindParagraph,
						Paragraph: &model.Paragraph{Markdown: "Uno"},
					}},
				}},
			},
		}}}
		lookupReq := model.LookupRequest{Query: "bien", Format: "markdown", ArticleTarget: &model.ArticleTarget{Kind: model.ArticleTargetKindExcerpt, ExcerptQuery: "inexistente"}}

		ok := ApplyArticleTargetResult(&result, lookupReq)
		if ok {
			t.Fatal("ApplyArticleTargetResult() = true, want false on miss")
		}
		if len(result.Misses) != 1 || result.Misses[0].Kind != model.LookupMissKindExcerptNotFound {
			t.Fatalf("misses = %#v", result.Misses)
		}
		if result.Misses[0].NextAction == nil || result.Misses[0].NextAction.Command != "dlexa dpd bien" {
			t.Fatalf("next action = %#v", result.Misses[0].NextAction)
		}
	})
}

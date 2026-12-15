package search

import (
	"reflect"
	"testing"

	"github.com/Disble/dlexa/internal/model"
)

const gtgAdverbioURL = "https://www.rae.es/gtg/adverbio"

func TestCurateCandidatesRanksGTGEntriesLikeDPDEntries(t *testing.T) {
	tests := []struct {
		name, query string
		candidates  []model.SearchCandidate
		want        []string
	}{
		{
			name:  "the closer GTG title wins over a looser DPD title",
			query: "complemento directo",
			candidates: []model.SearchCandidate{
				{DisplayText: "complemento", ArticleKey: "complemento"},
				{DisplayText: "complemento directo", URL: "https://www.rae.es/gtg/complemento-directo"},
			},
			want: []string{"dlexa gtg complemento-directo", "dlexa dpd complemento"},
		},
		{
			name:  "the closer DPD title wins over a looser GTG title",
			query: "solo",
			candidates: []model.SearchCandidate{
				{DisplayText: "adverbio", URL: gtgAdverbioURL},
				{DisplayText: "solo", ArticleKey: "solo"},
			},
			want: []string{"dlexa dpd solo", "dlexa gtg adverbio"},
		},
		{
			name:  "equal titles keep provider order and stay above articles",
			query: "adverbio",
			candidates: []model.SearchCandidate{
				{DisplayText: "adverbio", ArticleKey: "adverbio"},
				{DisplayText: "adverbio", URL: gtgAdverbioURL},
				{Title: "adverbio", URL: "https://www.rae.es/espanol-al-dia/adverbio"},
			},
			want: []string{"dlexa dpd adverbio", "dlexa gtg adverbio", "dlexa espanol-al-dia adverbio"},
		},
		{
			name:  "numbered homonyms match the query as well as the plain term",
			query: "tema",
			candidates: []model.SearchCandidate{
				{DisplayText: "tema", ArticleKey: "tema"},
				{DisplayText: "tema clásico", URL: "https://www.rae.es/gtg/tema-clásico"},
				{Title: "tema (1)", DisplayText: "tema", URL: "https://www.rae.es/gtg/tema1"},
				{Title: "tema (2)", DisplayText: "tema", URL: "https://www.rae.es/gtg/tema2"},
			},
			want: []string{"dlexa dpd tema", "dlexa gtg tema1", "dlexa gtg tema2", "dlexa gtg tema-clásico"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := make([]string, 0, len(tt.want))
			for _, candidate := range curateCandidates(tt.query, tt.candidates) {
				got = append(got, candidate.NextCommand)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("commands = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCurateCandidatesMergesGTGEntryFoundByTwoProviders(t *testing.T) {
	got := curateCandidates("función sintáctica", []model.SearchCandidate{
		{DisplayText: "función sintáctica", URL: "https://www.rae.es/gtg/funci%C3%B3n-sint%C3%A1ctica"},
		{Title: "función sintáctica", URL: "https://www.rae.es/gtg/función-sintáctica"},
	})
	if len(got) != 1 {
		t.Fatalf("candidates = %#v, want one", got)
	}
	candidate := got[0]
	if candidate.Module != "gtg" || candidate.ID != "función-sintáctica" || candidate.Classification != "gtg-entry" || candidate.Deferred {
		t.Fatalf("candidate = %#v", candidate)
	}
}

func TestCurateCandidatesDoesNotTreatGTGDocumentsAsEntries(t *testing.T) {
	got := curateCandidates("glosario", []model.SearchCandidate{{Title: "GTG prologo web", URL: "https://www.rae.es/gtg/docs/GTG_prologo_web.pdf"}})
	if len(got) != 1 || got[0].Module != moduleUnknown || got[0].Classification != moduleUnknown || got[0].NextCommand != "dlexa search glosario" {
		t.Fatalf("candidates = %#v", got)
	}
}

func TestSourceLabelNamesTheGTG(t *testing.T) {
	if got := sourceLabelForProviders([]string{"gtg"}); got != "Glosario de términos gramaticales" {
		t.Fatalf("label = %q", got)
	}
}

package normalize

import (
	"context"
	"slices"
	"testing"

	"github.com/Disble/dlexa/internal/model"
	"github.com/Disble/dlexa/internal/parse"
)

func TestGTGSearchNormalizerPointsCandidatesToEntryPages(t *testing.T) {
	records := []parse.ParsedSearchRecord{
		{RawLabelHTML: "<b>función</b> sintáctica", ArticleKey: "función sintáctica"},
	}
	candidates, warnings, err := NewGTGSearchNormalizer().Normalize(context.Background(), model.SourceDescriptor{Name: "gtg"}, records)
	if err != nil || len(warnings) != 0 || len(candidates) != 1 {
		t.Fatalf("candidates = %#v, warnings = %v, err = %v", candidates, warnings, err)
	}
	first := candidates[0]
	if first.DisplayText != "función sintáctica" || first.URL != "https://www.rae.es/gtg/funci%C3%B3n-sint%C3%A1ctica" || first.ArticleKey != "" || first.Title != "" {
		t.Fatalf("first = %#v", first)
	}
}

// The index answers "tema" with "tema|tema3" only, although tema1 and tema2 are entries too.
func TestGTGSearchNormalizerListsEveryHomonymUpToTheIndexedNumber(t *testing.T) {
	tests := []struct {
		name   string
		record parse.ParsedSearchRecord
		want   []string
	}{
		{"numbered key", parse.ParsedSearchRecord{RawLabelHTML: "tema", ArticleKey: "tema3"}, []string{"tema (1) tema1", "tema (2) tema2", "tema (3) tema3"}},
		{"number that belongs to the term", parse.ParsedSearchRecord{RawLabelHTML: "nivel 3", ArticleKey: "nivel-3"}, []string{" nivel-3"}},
		{"plain key", parse.ParsedSearchRecord{RawLabelHTML: "tema verbal", ArticleKey: "tema-verbal"}, []string{" tema-verbal"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			candidates, _, err := NewGTGSearchNormalizer().Normalize(context.Background(), model.SourceDescriptor{Name: "gtg"}, []parse.ParsedSearchRecord{tt.record})
			if err != nil {
				t.Fatal(err)
			}
			got := make([]string, 0, len(candidates))
			for _, candidate := range candidates {
				got = append(got, candidate.Title+" "+candidate.ID)
				if candidate.DisplayText != tt.record.RawLabelHTML || candidate.URL != "https://www.rae.es/gtg/"+candidate.ID {
					t.Errorf("candidate = %#v", candidate)
				}
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("candidates = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGTGSearchNormalizerReportsUnusableLabels(t *testing.T) {
	_, _, err := NewGTGSearchNormalizer().Normalize(context.Background(), model.SourceDescriptor{Name: "gtg"}, []parse.ParsedSearchRecord{{RawLabelHTML: "<b></b>", ArticleKey: "x"}})
	if problem, ok := model.AsProblem(err); !ok || problem.Code != model.ProblemCodeDPDSearchNormalizeFailed || problem.Source != "gtg" {
		t.Fatalf("err = %v", err)
	}
}

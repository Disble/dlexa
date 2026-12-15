package normalize

import (
	"context"
	"testing"

	"github.com/Disble/dlexa/internal/model"
	"github.com/Disble/dlexa/internal/parse"
)

func TestGTGSearchNormalizerPointsCandidatesToEntryPages(t *testing.T) {
	records := []parse.ParsedSearchRecord{
		{RawLabelHTML: "<b>función</b> sintáctica", ArticleKey: "función sintáctica"},
		{RawLabelHTML: "tema<sup>3</sup>", ArticleKey: "tema"},
	}
	candidates, warnings, err := NewGTGSearchNormalizer().Normalize(context.Background(), model.SourceDescriptor{Name: "gtg"}, records)
	if err != nil || len(warnings) != 0 || len(candidates) != 2 {
		t.Fatalf("candidates = %#v, warnings = %v, err = %v", candidates, warnings, err)
	}
	first := candidates[0]
	if first.DisplayText != "función sintáctica" || first.URL != "https://www.rae.es/gtg/funci%C3%B3n-sint%C3%A1ctica" || first.ArticleKey != "" {
		t.Fatalf("first = %#v", first)
	}
	if candidates[1].DisplayText != "tema3" {
		t.Fatalf("homonym label = %q", candidates[1].DisplayText)
	}
}

func TestGTGSearchNormalizerReportsUnusableLabels(t *testing.T) {
	_, _, err := NewGTGSearchNormalizer().Normalize(context.Background(), model.SourceDescriptor{Name: "gtg"}, []parse.ParsedSearchRecord{{RawLabelHTML: "<b></b>", ArticleKey: "x"}})
	if problem, ok := model.AsProblem(err); !ok || problem.Code != model.ProblemCodeDPDSearchNormalizeFailed || problem.Source != "gtg" {
		t.Fatalf("err = %v", err)
	}
}

package query

import (
	"context"
	"testing"

	"github.com/Disble/dlexa/internal/model"
	"github.com/Disble/dlexa/internal/source"
)

func TestLookupReusesOnlySettledResults(t *testing.T) {
	descriptor := model.SourceDescriptor{Name: "gtg"}
	tests := []struct {
		name     string
		problem  model.Problem
		reusable bool
	}{
		{"fetch failure", model.Problem{Code: model.ProblemCodeArticleFetchFailed, Severity: model.ProblemSeverityError}, false},
		{"extraction failure", model.Problem{Code: model.ProblemCodeDPDExtractFailed, Severity: model.ProblemSeverityError}, false},
		{"missing article", model.Problem{Code: model.ProblemCodeArticleNotFound, Severity: model.ProblemSeverityError}, true},
		{"missing DPD entry", model.Problem{Code: model.ProblemCodeDPDNotFound, Severity: model.ProblemSeverityError}, true},
		{"warning", model.Problem{Code: problemCode1, Severity: "warning"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			failing := &stubRegistry{sources: []source.Source{&stubSource{descriptor: descriptor, err: model.NewProblemError(tt.problem, nil)}}}
			store := &stubStore{}
			if _, err := NewService(failing, store).Lookup(context.Background(), model.LookupRequest{Query: "tema"}); err != nil {
				t.Fatalf(lookupErrFmt, err)
			}
			if stored := store.setCalls == 1; stored != tt.reusable {
				t.Errorf("stored = %v, want %v", stored, tt.reusable)
			}

			// Results stored by earlier versions follow the same rule.
			recovered := &stubRegistry{sources: []source.Source{&stubSource{descriptor: descriptor, result: model.SourceResult{Entries: []model.Entry{{ID: freshEntryID}}}}}}
			old := &stubStore{getOK: true, getResult: model.LookupResult{Problems: []model.Problem{tt.problem}}}
			result, err := NewService(recovered, old).Lookup(context.Background(), model.LookupRequest{Query: "tema"})
			if err != nil {
				t.Fatalf(lookupErrFmt, err)
			}
			if result.CacheHit != tt.reusable {
				t.Errorf("cache hit = %v, want %v", result.CacheHit, tt.reusable)
			}
		})
	}
}

package search

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/Disble/dlexa/internal/model"
)

// slowProvider answers after a delay so a later provider can finish first.
type slowProvider struct {
	name  string
	delay time.Duration
}

func (p slowProvider) Descriptor() model.SourceDescriptor {
	return model.SourceDescriptor{Name: p.name, Priority: 1}
}

func (p slowProvider) Search(context.Context, model.SearchRequest) (model.SearchResult, error) {
	time.Sleep(p.delay)
	return model.SearchResult{Candidates: []model.SearchCandidate{{Title: p.name}}}, nil
}

func TestServiceKeepsRegistrationOrderForProvidersWithEqualPriority(t *testing.T) {
	registry := NewStaticRegistry("dpd", slowProvider{name: "dpd", delay: 50 * time.Millisecond}, slowProvider{name: "gtg"})
	service := NewService(registry, nil, &stubSearchStore{}, 2, "dpd")

	result, err := service.Search(context.Background(), model.SearchRequest{Query: "adverbio", Sources: []string{"dpd", "gtg"}})
	if err != nil {
		t.Fatalf(searchErrFormat, err)
	}
	if got := candidateTitles(result.Candidates); !reflect.DeepEqual(got, []string{"dpd", "gtg"}) {
		t.Fatalf("order = %q, want registration order", got)
	}
}

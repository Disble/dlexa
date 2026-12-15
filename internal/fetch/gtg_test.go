package fetch

import (
	"context"
	"net/http"
	"testing"

	"github.com/Disble/dlexa/internal/model"
)

func TestGTGEntrySlug(t *testing.T) {
	tests := []struct{ name, term, want string }{
		{"single word", "adverbio", "adverbio"},
		{"spaces", "  Complemento   directo ", "complemento-directo"},
		{"already a slug", "función-sintáctica", "función-sintáctica"},
		{"optional words in parentheses", "oración (subordinada) de relativo", "oración-subordinada-de-relativo"},
		{"blank", "  ", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := GTGEntrySlug(tt.term); got != tt.want {
				t.Fatalf("GTGEntrySlug(%q) = %q, want %q", tt.term, got, tt.want)
			}
		})
	}
}

func TestGTGFetcherRequestsTheEntrySlug(t *testing.T) {
	fetcher := NewGTGFetcher(nil, testBaseURL, testUserAgent)
	var requested string
	ok := httpResponse(http.StatusOK, "<html>ok</html>")
	fetcher.Client = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		requested = req.URL.String()
		return ok.Do(req)
	})
	if _, err := fetcher.Fetch(context.Background(), Request{Query: "Función sintáctica", Source: model.SourceDescriptor{Name: "gtg"}}); err != nil {
		t.Fatalf("Fetch() error = %v", err)
	}
	if want := "https://example.invalid/gtg/funci%C3%B3n-sint%C3%A1ctica"; requested != want {
		t.Fatalf("requested = %q, want %q", requested, want)
	}
}

func TestGTGFetcherClassifiesNotFound(t *testing.T) {
	fetcher := NewGTGFetcher(nil, testBaseURL, testUserAgent)
	fetcher.Client = httpResponse(http.StatusNotFound, "missing")
	document, err := fetcher.Fetch(context.Background(), Request{Query: "inexistente", Source: model.SourceDescriptor{Name: "gtg"}})
	assertFetchProblem(t, err, document, &model.Problem{Code: model.ProblemCodeArticleNotFound, Message: "article not found for \"inexistente\"", Source: "gtg", Severity: model.ProblemSeverityError})
}

func TestEntrySearchFetcherNamesTheGTGInProblems(t *testing.T) {
	fetcher := NewDPDSearchFetcher(nil, "https://example.invalid/gtg", testUserAgent)
	fetcher.Client = NewGovernedDoer(httpResponse(http.StatusTooManyRequests, "slow down"), GovernanceConfig{})
	document, err := fetcher.Fetch(context.Background(), Request{Query: "adverbio", Source: model.SourceDescriptor{Name: "gtg"}})
	assertFetchProblem(t, err, document, &model.Problem{Code: model.ProblemCodeDPDSearchRateLimited, Message: "GTG entry search is rate-limited: requests to the RAE are paused after status 429; retry in 5s", Source: "gtg", Severity: model.ProblemSeverityError})
}

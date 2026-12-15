package fetch

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/Disble/dlexa/internal/model"
)

const moduleNameGTG = "gtg"

var gtgSlugReplacer = strings.NewReplacer("(", "", ")", "")

// GTGFetcher retrieves one entry page of the Glosario de términos gramaticales.
type GTGFetcher struct {
	BaseURL   string
	UserAgent string
	Client    Doer
	now       func() time.Time
}

// NewGTGFetcher creates an entry fetcher for the GTG surface.
func NewGTGFetcher(baseURL string, timeout time.Duration, userAgent string) *GTGFetcher {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	return &GTGFetcher{
		BaseURL:   strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		UserAgent: strings.TrimSpace(userAgent),
		Client:    &http.Client{Timeout: timeout},
		now: func() time.Time {
			return time.Now().UTC()
		},
	}
}

// Fetch retrieves one GTG entry document by term or slug.
func (f *GTGFetcher) Fetch(ctx context.Context, request Request) (Document, error) {
	if f == nil {
		return Document{}, newFetchProblem(model.ProblemCodeArticleFetchFailed, "gtg fetcher is not configured", request.Source, nil)
	}

	entryURL, err := buildArticleLookupURL(f.BaseURL, moduleNameGTG, GTGEntrySlug(request.Query))
	if err != nil {
		return Document{}, newFetchProblem(model.ProblemCodeArticleFetchFailed, err.Error(), request.Source, err)
	}

	return fetchArticleDocument(ctx, f.Client, f.now, f.UserAgent, entryURL, moduleNameGTG, request)
}

// GTGEntrySlug converts a grammatical term into the identifier used by GTG entry URLs.
// Accents are kept: "oración (subordinada) de relativo" is "oración-subordinada-de-relativo".
func GTGEntrySlug(term string) string {
	return strings.Join(strings.Fields(gtgSlugReplacer.Replace(strings.ToLower(term))), "-")
}

package fetch

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Disble/dlexa/internal/model"
)

// DPDSearchFetcher retrieves entry-search payloads from the keys endpoint shared by the DPD and the GTG.
type DPDSearchFetcher struct {
	BaseURL   string
	UserAgent string
	Client    Doer
	now       func() time.Time
}

// NewDPDSearchFetcher creates a DPDSearchFetcher with the given base URL, timeout, and user agent.
func NewDPDSearchFetcher(baseURL string, timeout time.Duration, userAgent string) *DPDSearchFetcher {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	return &DPDSearchFetcher{
		BaseURL:   strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		UserAgent: strings.TrimSpace(userAgent),
		Client:    &http.Client{Timeout: timeout},
		now: func() time.Time {
			return time.Now().UTC()
		},
	}
}

// NewGTGSearchFetcher creates an entry-search fetcher for the GTG surface next to the given DPD base URL.
func NewGTGSearchFetcher(baseURL string, timeout time.Duration, userAgent string) *DPDSearchFetcher {
	fetcher := NewDPDSearchFetcher(baseURL, timeout, userAgent)
	if gtgURL, err := url.JoinPath(fetcher.BaseURL, "..", moduleNameGTG); err == nil {
		fetcher.BaseURL = gtgURL
	}
	return fetcher
}

// Fetch retrieves a keys payload for the given request query.
func (f *DPDSearchFetcher) Fetch(ctx context.Context, request Request) (Document, error) {
	if f == nil {
		return Document{}, newFetchProblem(model.ProblemCodeDPDSearchFetchFailed, "dpd search fetcher is not configured", request.Source, nil)
	}

	label := entrySearchLabel(request.Source)
	searchURL, err := f.searchURL(request.Query)
	if err != nil {
		return Document{}, newFetchProblem(model.ProblemCodeDPDSearchFetchFailed, err.Error(), request.Source, err)
	}

	req, err := buildDPDRequest(ctx, http.MethodGet, searchURL, f.UserAgent, "application/json,text/plain,*/*")
	if err != nil {
		return Document{}, newFetchProblem(model.ProblemCodeDPDSearchFetchFailed, fmt.Sprintf("build %s entry search request: %v", label, err), request.Source, err)
	}

	resp, err := resolveClient(f.Client).Do(req)
	if err != nil {
		var cooldownErr *RateLimitCooldownError
		if errors.As(err, &cooldownErr) {
			return Document{}, newFetchProblem(model.ProblemCodeDPDSearchRateLimited, fmt.Sprintf("%s entry search temporarily rate-limited: %s transport cooling down for %s after upstream rate limiting", label, strings.ToLower(label), cooldownErr.Remaining.Round(time.Second)), request.Source, err)
		}
		return Document{}, newFetchProblem(model.ProblemCodeDPDSearchFetchFailed, fmt.Sprintf("fetch %s entry search payload: %v", label, err), request.Source, err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return Document{}, newFetchProblem(model.ProblemCodeDPDSearchFetchFailed, fmt.Sprintf("read %s entry search response body: %v", label, err), request.Source, err)
	}

	if isChallengeBody(body) {
		return Document{}, newFetchProblem(model.ProblemCodeDPDSearchFetchFailed, label+" entry search was challenged by upstream; browser-like profile still rejected", request.Source, nil)
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		if resp.StatusCode == http.StatusTooManyRequests {
			return Document{}, newFetchProblem(model.ProblemCodeDPDSearchRateLimited, label+" entry search was rate-limited by upstream (status 429)", request.Source, nil)
		}
		return Document{}, newFetchProblem(model.ProblemCodeDPDSearchFetchFailed, fmt.Sprintf("%s entry search request failed with status %d", label, resp.StatusCode), request.Source, nil)
	}

	return buildDocument(f.now, resp, body, searchURL), nil
}

func entrySearchLabel(source model.SourceDescriptor) string {
	if source.Name == moduleNameGTG {
		return "GTG"
	}
	return "DPD"
}

func (f *DPDSearchFetcher) searchURL(rawQuery string) (string, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(f.BaseURL), "/")
	if baseURL == "" {
		return "", fmt.Errorf("dpd base URL is empty")
	}

	term := normalizeQuery(rawQuery)
	if term == "" {
		return "", emptyQueryError("entry search")
	}

	base, err := url.Parse(baseURL + "/srv/keys")
	if err != nil {
		return "", fmt.Errorf("parse DPD base URL: %w", err)
	}
	query := base.Query()
	query.Set("q", term)
	base.RawQuery = query.Encode()

	return base.String(), nil
}

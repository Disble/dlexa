package normalize

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/Disble/dlexa/internal/fetch"
	"github.com/Disble/dlexa/internal/model"
	"github.com/Disble/dlexa/internal/parse"
)

const gtgEntryBaseURL = "https://www.rae.es/gtg/"

var reHomonymNumber = regexp.MustCompile(`[1-9][0-9]?$`)

// GTGSearchNormalizer converts GTG entry-search records into candidates identified by their entry URL.
type GTGSearchNormalizer struct{}

// NewGTGSearchNormalizer returns a ready-to-use GTG search normalizer.
func NewGTGSearchNormalizer() *GTGSearchNormalizer {
	return &GTGSearchNormalizer{}
}

// Normalize converts parsed search records into GTG candidates.
// ArticleKey stays empty because the search module reads it as a DPD entry key.
func (n *GTGSearchNormalizer) Normalize(_ context.Context, descriptor model.SourceDescriptor, records []parse.ParsedSearchRecord) ([]model.SearchCandidate, []model.Warning, error) {
	candidates := make([]model.SearchCandidate, 0, len(records))
	for _, record := range records {
		display, slug := flattenSearchLabel(record.RawLabelHTML), fetch.GTGEntrySlug(record.ArticleKey)
		if display == "" || slug == "" {
			continue
		}
		candidate := model.SearchCandidate{RawLabelHTML: record.RawLabelHTML, DisplayText: display, ID: slug, URL: gtgEntryBaseURL + url.PathEscape(slug)}
		base, last := splitHomonymSlug(display, slug)
		if last == 0 {
			candidates = append(candidates, candidate)
			continue
		}
		for number := 1; number <= last; number++ {
			homonym := base + strconv.Itoa(number)
			candidate.Title = fmt.Sprintf("%s (%d)", display, number)
			candidate.ID, candidate.URL = homonym, gtgEntryBaseURL+url.PathEscape(homonym)
			candidates = append(candidates, candidate)
		}
	}

	if len(records) > 0 && len(candidates) == 0 {
		return nil, nil, model.NewProblemError(model.Problem{Code: model.ProblemCodeDPDSearchNormalizeFailed, Message: fmt.Sprintf("normalize GTG entry search candidates for %q", descriptor.Name), Source: descriptor.Name, Severity: model.ProblemSeverityError}, nil)
	}

	return candidates, nil, nil
}

// splitHomonymSlug separates the homonym number that the slug adds to the label, or returns 0.
// The index only lists the highest one ("tema|tema3"), so the lower ones are deduced from it.
func splitHomonymSlug(display, slug string) (string, int) {
	number := reHomonymNumber.FindString(slug)
	base := strings.TrimSuffix(slug, number)
	if number == "" || base != fetch.GTGEntrySlug(display) {
		return slug, 0
	}
	last, _ := strconv.Atoi(number)
	return base, last
}

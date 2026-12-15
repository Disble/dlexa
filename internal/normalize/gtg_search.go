package normalize

import (
	"context"
	"fmt"
	"net/url"

	"github.com/Disble/dlexa/internal/fetch"
	"github.com/Disble/dlexa/internal/model"
	"github.com/Disble/dlexa/internal/parse"
)

const gtgEntryBaseURL = "https://www.rae.es/gtg/"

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
		candidates = append(candidates, model.SearchCandidate{RawLabelHTML: record.RawLabelHTML, DisplayText: display, URL: gtgEntryBaseURL + url.PathEscape(slug)})
	}

	if len(records) > 0 && len(candidates) == 0 {
		return nil, nil, model.NewProblemError(model.Problem{Code: model.ProblemCodeDPDSearchNormalizeFailed, Message: fmt.Sprintf("normalize GTG entry search candidates for %q", descriptor.Name), Source: descriptor.Name, Severity: model.ProblemSeverityError}, nil)
	}

	return candidates, nil, nil
}

package normalize

import (
	"context"
	"net/url"
	"strings"

	"github.com/Disble/dlexa/internal/model"
	"github.com/Disble/dlexa/internal/parse"
)

const gtgCommandPrefix = "dlexa gtg "

// GTGNormalizer converts parsed GTG entries into lookup entries.
type GTGNormalizer struct{}

// NewGTGNormalizer returns a new normalizer for GTG entries.
func NewGTGNormalizer() *GTGNormalizer {
	return &GTGNormalizer{}
}

// Normalize maps GTG links to commands and converts the entries into canonical lookup entries.
func (n *GTGNormalizer) Normalize(ctx context.Context, descriptor model.SourceDescriptor, result parse.Result) (Result, error) {
	_ = ctx
	entries := make([]model.Entry, 0, len(result.Articles))
	for _, article := range result.Articles {
		resolveGTGSectionReferences(article.Sections, article.CanonicalURL)
		entries = append(entries, normalizeArticleEntry(descriptor, article))
	}
	return Result{Entries: entries}, nil
}

func resolveGTGSectionReferences(sections []parse.ParsedSection, pageURL string) {
	for _, section := range sections {
		for _, block := range section.Blocks {
			if block.Paragraph != nil {
				resolveGTGReferences(block.Paragraph.Inlines, pageURL)
			}
		}
		resolveGTGSectionReferences(section.Children, pageURL)
	}
}

// resolveGTGReferences turns links to other entries into commands. Every other link,
// such as signed grammar URLs or diagram anchors, keeps only its text.
func resolveGTGReferences(inlines []model.Inline, pageURL string) {
	for idx := range inlines {
		if inlines[idx].Kind != model.InlineKindReference {
			resolveGTGReferences(inlines[idx].Children, pageURL)
			continue
		}
		if slug := gtgSlugFromHref(pageURL, inlines[idx].Target); slug != "" {
			inlines[idx].Target = gtgCommandPrefix + slug
			continue
		}
		inlines[idx] = model.Inline{Kind: model.InlineKindText, Text: inlines[idx].Text}
	}
}

// gtgSlugFromHref resolves an href against its page, because GTG links entries as "oración-compuesta".
func gtgSlugFromHref(pageURL, href string) string {
	if strings.HasPrefix(strings.TrimSpace(href), "#") {
		return "" // Diagrams, tables and empty references point inside the same page.
	}
	base, err := url.Parse(pageURL)
	if err != nil {
		return ""
	}
	parsed, err := base.Parse(strings.TrimSpace(href))
	if err != nil {
		return ""
	}
	slug, ok := strings.CutPrefix(strings.Trim(parsed.Path, "/"), "gtg/")
	if !ok || strings.Contains(slug, "/") {
		return ""
	}
	return slug
}

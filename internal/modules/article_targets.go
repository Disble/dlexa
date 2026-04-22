package modules

import (
	"strings"
	"unicode"

	"github.com/Disble/dlexa/internal/model"
)

// ApplyArticleTargetResult reshapes a successful lookup result according to article-target intent.
// It is transport-agnostic and can be reused by any article-capable module.
func ApplyArticleTargetResult(result *model.LookupResult, lookupReq model.LookupRequest) bool {
	if result == nil {
		return false
	}
	result.Request = lookupReq
	if lookupReq.ArticleTarget == nil {
		return false
	}
	switch lookupReq.ArticleTarget.Kind {
	case model.ArticleTargetKindDeepLink:
		return applyDeepLinkResult(result, lookupReq)
	case model.ArticleTargetKindExcerpt:
		return applyExcerptResult(result, lookupReq)
	default:
		return false
	}
}

func applyDeepLinkResult(result *model.LookupResult, lookupReq model.LookupRequest) bool {
	fragment := strings.TrimSpace(lookupReq.ArticleTarget.Fragment)
	if fragment == "" || len(result.Entries) == 0 {
		return false
	}
	entry := &result.Entries[0]
	if entry.Article == nil {
		return false
	}
	section, ok := findSectionByFragment(entry.Article.Sections, fragment)
	if !ok {
		result.Entries = nil
		result.Misses = []model.LookupMiss{{
			Kind:  model.LookupMissKindFragmentNotFound,
			Query: strings.TrimSpace(lookupReq.Query) + "#" + fragment,
			NextAction: &model.LookupNextAction{
				Kind:    model.LookupNextActionKindLookup,
				Query:   strings.TrimSpace(lookupReq.Query),
				Command: "dlexa dpd " + strings.TrimSpace(lookupReq.Query),
			},
		}}
		return false
	}
	entry.Article = &model.Article{
		Lemma:    entry.Article.Lemma,
		Sections: []model.Section{section},
	}
	entry.Content = ""
	result.Misses = nil
	return true
}

func applyExcerptResult(result *model.LookupResult, lookupReq model.LookupRequest) bool {
	query := strings.TrimSpace(lookupReq.ArticleTarget.ExcerptQuery)
	if query == "" || len(result.Entries) == 0 {
		return false
	}
	entry := &result.Entries[0]
	if entry.Article == nil {
		return false
	}
	section, ok := findBestExcerptSection(entry.Article.Sections, query)
	if !ok {
		result.Entries = nil
		result.Misses = []model.LookupMiss{{
			Kind:  model.LookupMissKindExcerptNotFound,
			Query: strings.TrimSpace(lookupReq.Query),
			NextAction: &model.LookupNextAction{
				Kind:    model.LookupNextActionKindLookup,
				Query:   strings.TrimSpace(lookupReq.Query),
				Command: "dlexa dpd " + strings.TrimSpace(lookupReq.Query),
			},
		}}
		return false
	}
	entry.Article = &model.Article{
		Lemma:    entry.Article.Lemma,
		Sections: []model.Section{section},
	}
	entry.Content = ""
	result.Misses = nil
	return true
}

func findSectionByFragment(sections []model.Section, fragment string) (model.Section, bool) {
	trimmed := strings.TrimSpace(fragment)
	for _, section := range sections {
		if strings.TrimSpace(section.Fragment) == trimmed {
			return section, true
		}
		if child, ok := findSectionByFragment(section.Children, trimmed); ok {
			return child, true
		}
	}
	return model.Section{}, false
}

func findBestExcerptSection(sections []model.Section, query string) (model.Section, bool) {
	type scoredSection struct {
		section model.Section
		score   int
		depth   int
	}
	var best scoredSection
	var found bool
	var visit func([]model.Section, int)
	visit = func(nodes []model.Section, depth int) {
		for _, section := range nodes {
			score := excerptSectionScore(section, query, depth)
			if score > 0 && (!found || score > best.score || (score == best.score && depth > best.depth)) {
				best = scoredSection{section: section, score: score, depth: depth}
				found = true
			}
			visit(section.Children, depth+1)
		}
	}
	visit(sections, 0)
	return best.section, found
}

func excerptSectionScore(section model.Section, query string, depth int) int {
	normalizedQuery := normalizeExcerptText(query)
	if normalizedQuery == "" {
		return 0
	}
	text := normalizeExcerptText(sectionSearchText(section))
	if text == "" {
		return 0
	}

	score := 0
	if strings.Contains(text, normalizedQuery) {
		score += 100
	}
	queryTokens := tokenizeExcerptText(query)
	if len(queryTokens) == 0 {
		return score
	}
	textSet := make(map[string]struct{}, len(tokenizeExcerptText(sectionSearchText(section))))
	for _, token := range tokenizeExcerptText(sectionSearchText(section)) {
		textSet[token] = struct{}{}
	}
	matched := 0
	for _, token := range queryTokens {
		if _, ok := textSet[token]; ok {
			matched++
		}
	}
	if matched == 0 {
		return score
	}
	score += matched * 20
	if matched == len(queryTokens) {
		score += 40
	}
	score += depth * 5
	return score
}

func sectionSearchText(section model.Section) string {
	parts := make([]string, 0, 1+len(section.Paragraphs)+len(section.Blocks))
	if heading := strings.TrimSpace(section.Label + " " + section.Title); heading != "" {
		parts = append(parts, heading)
	}
	for _, block := range sectionBlocksForSearch(section) {
		if block.Kind == model.ArticleBlockKindParagraph && block.Paragraph != nil {
			if text := strings.TrimSpace(block.Paragraph.Markdown); text != "" {
				parts = append(parts, text)
			}
		}
	}
	return strings.Join(parts, " ")
}

func sectionBlocksForSearch(section model.Section) []model.Block {
	if len(section.Blocks) > 0 {
		return section.Blocks
	}
	blocks := make([]model.Block, 0, len(section.Paragraphs))
	for _, paragraph := range section.Paragraphs {
		paragraphCopy := paragraph
		blocks = append(blocks, model.Block{Kind: model.ArticleBlockKindParagraph, Paragraph: &paragraphCopy})
	}
	return blocks
}

func tokenizeExcerptText(value string) []string {
	normalized := normalizeExcerptText(value)
	if normalized == "" {
		return nil
	}
	return strings.Fields(normalized)
}

func normalizeExcerptText(value string) string {
	value = strings.TrimSpace(strings.ToLower(value))
	if value == "" {
		return ""
	}
	var builder strings.Builder
	builder.Grow(len(value))
	for _, r := range value {
		switch {
		case unicode.IsLetter(r) || unicode.IsNumber(r):
			builder.WriteRune(stripExcerptAccent(r))
		case r == ' ' || r == '-' || r == '_' || r == '/':
			builder.WriteByte(' ')
		}
	}
	return strings.Join(strings.Fields(builder.String()), " ")
}

func stripExcerptAccent(r rune) rune {
	switch r {
	case 'á', 'à', 'ä', 'â':
		return 'a'
	case 'é', 'è', 'ë', 'ê':
		return 'e'
	case 'í', 'ì', 'ï', 'î':
		return 'i'
	case 'ó', 'ò', 'ö', 'ô':
		return 'o'
	case 'ú', 'ù', 'ü', 'û':
		return 'u'
	default:
		return r
	}
}

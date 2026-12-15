package parse

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/Disble/dlexa/internal/fetch"
	"github.com/Disble/dlexa/internal/model"
)

const (
	gtgDictionary         = "Glosario de términos gramaticales"
	gtgComplementaryTitle = "Información complementaria:"
	gtgResultsMarker      = `id="resultados"`
)

var (
	reGTGHeadword = regexp.MustCompile(`(?is)<h1\b([^>]*\bclass=["']entrada["'][^>]*)>(.*?)</h1>`)
	reGTGLevel    = regexp.MustCompile(`(?i)\bstars=["']([1-3])["']`)
	reGTGEntryEnd = regexp.MustCompile(`(?i)<div class=["'](?:esquemas|tablas|compartir)["']|<p class=["']o["']`)
	reGTGToken    = regexp.MustCompile(`(?is)<div\b[^>]*\bclass=["']sense["'][^>]*>|<section\b[^>]*\bclass=["']infoCompl["'][^>]*>|</section>|<p\b[^>]*>.*?</p>`)
	reGTGSense    = regexp.MustCompile(`(?i)\bn=["']([^"']*)["']`)
	reGTGBlock    = regexp.MustCompile(`(?is)^<p\b([^>]*)>(.*)</p>$`)
	reGTGClass    = regexp.MustCompile(`(?i)\bclass=["']([^"']*)["']`)
	reGTGDefined  = regexp.MustCompile(`(?i)<dfn\b[^>]*>`)
	reGTGCitation = regexp.MustCompile(`(?is)<p class=["']o["']>(.*?)(?:</p>|<div\b)`)
	reGTGEdition  = regexp.MustCompile(`\[(versión[^\]]*)\]`)
	reGTGConsult  = regexp.MustCompile(`<(https?://[^>]+)>\s*\[(\d{4}-\d{2}-\d{2})\]`)

	gtgLevels = map[string]string{"1": "básico (★☆☆)", "2": "intermedio (★★☆)", "3": "avanzado (★★★)"}

	// gtgFieldClasses lists the paragraph classes whose text starts with a field label.
	gtgFieldClasses = map[string]bool{
		"ejemplos": true, "sinonimos": true, "paradigma": true, "relacionados": true,
		"familialex": true, "esquema": true, "tabla": true, "referencias": true,
	}
)

// GTGParser extracts entries from the Glosario de términos gramaticales.
type GTGParser struct{}

// NewGTGParser returns a ready-to-use GTG entry parser.
func NewGTGParser() *GTGParser {
	return &GTGParser{}
}

// Parse extracts every entry of a GTG page with its fields, senses and main text.
func (p *GTGParser) Parse(ctx context.Context, descriptor model.SourceDescriptor, document fetch.Document) (Result, []model.Warning, error) {
	_ = ctx
	body := string(document.Body)
	heads := reGTGHeadword.FindAllStringSubmatchIndex(body, -1)
	if len(heads) == 0 {
		_, results, hasResults := strings.Cut(body, gtgResultsMarker)
		if hasResults && !strings.Contains(strings.ToLower(results), "<h1") {
			return Result{}, nil, gtgProblem(model.ProblemCodeArticleNotFound, "gtg page has no entry", descriptor)
		}
		return Result{}, nil, gtgProblem(model.ProblemCodeArticleExtractFailed, "extract gtg entry", descriptor)
	}

	citation, edition := gtgCitation(body)
	articles := make([]ParsedArticle, 0, len(heads))
	for idx, head := range heads {
		end := len(body)
		if idx+1 < len(heads) {
			end = heads[idx+1][0]
		}
		sections := gtgSections(body[head[1]:end])
		if len(sections) == 0 {
			return Result{}, nil, gtgProblem(model.ProblemCodeArticleExtractFailed, "extract gtg entry content", descriptor)
		}
		if level := gtgLevels[firstMatchGroup(reGTGLevel.FindStringSubmatch(body[head[2]:head[3]]), 1)]; level != "" {
			sections = append([]ParsedSection{gtgSection("Nivel:", level)}, sections...)
		}
		articles = append(articles, ParsedArticle{
			Dictionary:   gtgDictionary,
			Edition:      edition,
			Lemma:        normalizeInlinePlainText(body[head[4]:head[5]]),
			CanonicalURL: strings.TrimSpace(document.URL),
			Sections:     sections,
			Citation:     citation,
		})
	}
	return Result{Articles: articles}, nil, nil
}

func gtgProblem(code, message string, descriptor model.SourceDescriptor) error {
	return model.NewProblemError(model.Problem{Code: code, Message: fmt.Sprintf("%s for %q", message, descriptor.Name), Source: descriptor.Name, Severity: model.ProblemSeverityError}, nil)
}

// gtgSections splits entry markup into labelled fields, main text and numbered senses.
func gtgSections(entryHTML string) []ParsedSection {
	if end := reGTGEntryEnd.FindStringIndex(entryHTML); end != nil {
		entryHTML = entryHTML[:end[0]]
	}

	builder := gtgSectionBuilder{}
	for _, token := range reGTGToken.FindAllString(entryHTML, -1) {
		builder.add(token)
	}
	if len(builder.sections) == 0 && normalizeInlinePlainText(entryHTML) != "" {
		// Redirect-only entries may carry bare text instead of paragraphs.
		return []ParsedSection{gtgSection("", entryHTML)}
	}
	return builder.sections
}

// gtgSectionBuilder groups GTG blocks in document order. Once a numbered sense opens,
// later blocks belong to it until the next sense.
type gtgSectionBuilder struct {
	sections      []ParsedSection
	inSense       bool
	complementary bool
}

func (b *gtgSectionBuilder) add(token string) {
	lower := strings.ToLower(token)
	switch {
	case strings.HasPrefix(lower, "<div"):
		label := strings.TrimRight(strings.TrimSpace(firstMatchGroup(reGTGSense.FindStringSubmatch(token), 1)), ".") + "."
		b.sections = append(b.sections, ParsedSection{Label: label})
		b.inSense = true
	case strings.HasPrefix(lower, "<section"):
		b.complementary = true
		b.append(ParsedSection{Title: gtgComplementaryTitle})
	case strings.HasPrefix(lower, "</section"):
		b.complementary = false
	default:
		b.addParagraph(token)
	}
}

func (b *gtgSectionBuilder) addParagraph(token string) {
	parts := reGTGBlock.FindStringSubmatch(token)
	class, inner := firstMatchGroup(reGTGClass.FindStringSubmatch(parts[1]), 1), parts[2]
	if class == "tit7" || normalizeInlinePlainText(inner) == "" {
		return
	}
	if label, value, ok := strings.Cut(inner, ":"); ok && gtgFieldClasses[class] && !strings.Contains(label, "<") {
		b.append(gtgSection(strings.TrimSpace(label)+":", value))
		return
	}

	target := *b.target()
	if last := len(target) - 1; last >= 0 && (b.complementary || target[last].Label+target[last].Title == "") {
		target[last].Blocks = append(target[last].Blocks, gtgBlock(inner))
		return
	}
	b.append(gtgSection("", inner))
}

func (b *gtgSectionBuilder) append(section ParsedSection) {
	target := b.target()
	*target = append(*target, section)
}

func (b *gtgSectionBuilder) target() *[]ParsedSection {
	if b.inSense {
		return &b.sections[len(b.sections)-1].Children
	}
	return &b.sections
}

func gtgSection(label, contentHTML string) ParsedSection {
	return ParsedSection{Label: label, Blocks: []ParsedBlock{gtgBlock(contentHTML)}}
}

func gtgBlock(contentHTML string) ParsedBlock {
	paragraph := newParsedParagraph(reGTGDefined.ReplaceAllString(contentHTML, "<dfn>"))
	markDefinedTerms(paragraph.Inlines)
	return ParsedBlock{Kind: ParsedBlockKindParagraph, Paragraph: &paragraph}
}

// markDefinedTerms reinterprets <dfn>, which GTG uses for terms defined inside another
// entry and DPD uses for bracketed definitions.
func markDefinedTerms(inlines []model.Inline) {
	for idx := range inlines {
		if inlines[idx].Kind == model.InlineKindBracketDefinition {
			inlines[idx].Kind = model.InlineKindStrong
			inlines[idx].Variant = model.InlineVariantDefinedTerm
		}
		markDefinedTerms(inlines[idx].Children)
	}
}

// gtgCitation adapts the GTG citation to the shape shared with the DPD citation.
func gtgCitation(body string) (ParsedCitation, string) {
	raw := firstMatchGroup(reGTGCitation.FindStringSubmatch(body), 1)
	text := reGTGConsult.ReplaceAllString(cleanText(raw), "$1 [Consulta: $2]")
	return ParsedCitation{HTML: raw, Text: text}, firstMatchGroup(reGTGEdition.FindStringSubmatch(text), 1)
}

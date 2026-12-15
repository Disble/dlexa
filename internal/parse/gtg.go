package parse

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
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
	reGTGToken    = regexp.MustCompile(`(?is)<div\b[^>]*\bclass=["']sense["'][^>]*>|<section\b[^>]*\bclass=["']infoCompl["'][^>]*>|</section>|<[ou]l\b[^>]*>|<li\b[^>]*>.*?</li>|<p\b[^>]*>.*?</p>`)
	reGTGSense    = regexp.MustCompile(`(?i)\bn=["']([^"']*)["']`)
	reGTGBlock    = regexp.MustCompile(`(?is)^<(?:p|li)\b([^>]*)>(.*)</(?:p|li)>$`)
	reGTGClass    = regexp.MustCompile(`(?i)\bclass=["']([^"']*)["']`)
	reGTGListType = regexp.MustCompile(`(?i)\btype=["']a["']`)
	reGTGMarker   = regexp.MustCompile(`(?i)<a\s+name=[^>]*/>`)
	reGTGTagSpace = regexp.MustCompile(`((?:</[a-zA-Z]+>)+)\s+<`)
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
	pos := 0
	for _, token := range reGTGToken.FindAllStringIndex(entryHTML, -1) {
		// Text outside the known blocks is kept as a plain paragraph.
		builder.addContent("", entryHTML[pos:token[0]])
		builder.add(entryHTML[token[0]:token[1]])
		pos = token[1]
	}
	builder.addContent("", entryHTML[pos:])
	return builder.sections
}

// gtgSectionBuilder groups GTG blocks in document order. Once a numbered sense opens,
// later blocks belong to it until the next sense.
type gtgSectionBuilder struct {
	sections      []ParsedSection
	inSense       bool
	complementary bool
	listMarker    func(position int) string
	listLength    int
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
	case strings.HasPrefix(lower, "<ol"), strings.HasPrefix(lower, "<ul"):
		b.listMarker, b.listLength = gtgListMarker(token), 0
	case strings.HasPrefix(lower, "<li"):
		marker := "- "
		if b.listMarker != nil {
			marker = b.listMarker(b.listLength)
		}
		b.listLength++
		b.addContent("", marker+strings.TrimSpace(reGTGBlock.FindStringSubmatch(token)[2]))
	default:
		parts := reGTGBlock.FindStringSubmatch(token)
		b.addContent(firstMatchGroup(reGTGClass.FindStringSubmatch(parts[1]), 1), parts[2])
	}
}

// gtgListMarker returns the marker of each item for the list opened by tag.
func gtgListMarker(tag string) func(int) string {
	switch {
	case strings.HasPrefix(strings.ToLower(tag), "<ul"):
		return func(int) string { return "- " }
	case reGTGListType.MatchString(tag):
		return func(position int) string { return fmt.Sprintf("%c. ", 'a'+position) }
	default:
		return func(position int) string { return strconv.Itoa(position+1) + ". " }
	}
}

// addContent stores one block: a labelled field, or a paragraph of the open text section.
func (b *gtgSectionBuilder) addContent(class, inner string) {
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
	// Position markers have no target: the shared parser would read them as links.
	contentHTML = reGTGMarker.ReplaceAllString(contentHTML, "")
	// The shared inline parser drops text made only of spaces, so move the space
	// between two tags into the text that precedes it.
	contentHTML = reGTGTagSpace.ReplaceAllString(contentHTML, " $1<")
	paragraph := newParsedParagraph(reGTGDefined.ReplaceAllString(contentHTML, "<dfn>"))
	paragraph.SourceSpacing = true
	settleGTGInlines(paragraph.Inlines)
	return ParsedBlock{Kind: ParsedBlockKindParagraph, Paragraph: &paragraph}
}

// settleGTGInlines gives every container its exact source text and reinterprets <dfn>, which
// GTG uses for terms defined inside another entry and DPD uses for bracketed definitions.
func settleGTGInlines(inlines []model.Inline) {
	for idx := range inlines {
		settleGTGInlines(inlines[idx].Children)
		if len(inlines[idx].Children) > 0 {
			inlines[idx].Text = plainInlineText(inlines[idx].Children)
		}
		if inlines[idx].Kind == model.InlineKindBracketDefinition {
			inlines[idx].Kind = model.InlineKindStrong
		}
	}
}

// plainInlineText joins inline texts using only the spaces present in the source.
func plainInlineText(inlines []model.Inline) string {
	var builder strings.Builder
	for _, inline := range inlines {
		builder.WriteString(inline.Text)
	}
	return strings.ReplaceAll(builder.String(), "  ", " ")
}

// gtgCitation adapts the GTG citation to the shape shared with the DPD citation.
func gtgCitation(body string) (ParsedCitation, string) {
	raw := firstMatchGroup(reGTGCitation.FindStringSubmatch(body), 1)
	text := reGTGConsult.ReplaceAllString(cleanText(raw), "$1 [Consulta: $2]")
	return ParsedCitation{HTML: raw, Text: text}, firstMatchGroup(reGTGEdition.FindStringSubmatch(text), 1)
}

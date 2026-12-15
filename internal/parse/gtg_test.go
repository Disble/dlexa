package parse

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/Disble/dlexa/internal/fetch"
	"github.com/Disble/dlexa/internal/model"
)

var gtgDescriptor = model.SourceDescriptor{Name: "gtg"}

// gtgSyntheticPage wraps entry markup that no saved page covers yet. Its classes come
// from the site's stylesheet and its content from the official sample of GTG entries.
func gtgSyntheticPage(entry string) string {
	return `<div class="bloque-txt" id="resultados">` + entry + `<div class='esquemas'></div><div class='tablas'></div></div>`
}

func parseGTG(t *testing.T, body string) []ParsedArticle {
	t.Helper()
	result, warnings, err := NewGTGParser().Parse(context.Background(), gtgDescriptor, fetch.Document{URL: "https://www.rae.es/gtg/x", Body: []byte(body)})
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %#v, want none", warnings)
	}
	return result.Articles
}

func sectionText(section ParsedSection) string {
	texts := make([]string, 0, len(section.Blocks))
	for _, block := range section.Blocks {
		texts = append(texts, strings.TrimSpace(plainInlineText(block.Paragraph.Inlines)))
	}
	return strings.Join(texts, "\n")
}

func assertSectionHeads(t *testing.T, sections []ParsedSection, want ...string) {
	t.Helper()
	got := make([]string, 0, len(sections))
	for _, section := range sections {
		got = append(got, section.Label+section.Title)
	}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("section heads = %q, want %q", got, want)
	}
}

func TestGTGParserExtractsSavedEntry(t *testing.T) {
	page, err := os.ReadFile("testdata/gtg-oracion-yuxtapuesta.html")
	if err != nil {
		t.Fatal(err)
	}
	articles := parseGTG(t, string(page))
	if len(articles) != 1 {
		t.Fatalf("articles = %d, want 1", len(articles))
	}
	article := articles[0]
	if article.Lemma != "oración yuxtapuesta" || article.Dictionary != "Glosario de términos gramaticales" || article.Edition != "versión 1.0 en línea" {
		t.Fatalf("article = %q / %q / %q", article.Lemma, article.Dictionary, article.Edition)
	}
	assertSectionHeads(t, article.Sections, "Nivel:", "Ejemplos:", "Relacionados:", "Esquema:", "Referencias:", "", "Información complementaria:")

	for idx, want := range map[int]string{
		0: "básico (★☆☆)",
		2: "yuxtaposición, oración compuesta, oración coordinada, oración subordinada",
		3: "Ver esquema 23",
		4: "GDLE § 54.7, 55.2.1, 58.7-58.8",
	} {
		if got := sectionText(article.Sections[idx]); got != want {
			t.Errorf("section %d = %q, want %q", idx, got, want)
		}
	}
	if got := sectionText(article.Sections[5]); !strings.HasPrefix(got, "Cada una de las oraciones que forman una oración compuesta por yuxtaposición.") {
		t.Errorf("main text = %q", got)
	}
	if got := sectionText(article.Sections[6]); !strings.HasPrefix(got, "Pueden considerarse una variante") || strings.Contains(got, "Información complementaria") {
		t.Errorf("complementary text = %q", got)
	}
	if got := article.Citation.Text; !strings.Contains(got, "https://www.rae.es/gtg/oración-yuxtapuesta [Consulta: 2026-12-11]") {
		t.Errorf("citation = %q", got)
	}
}

func TestGTGParserDistinguishesUnderlineFromDefinedTerms(t *testing.T) {
	page := gtgSyntheticPage(`<h1 class='entrada' stars='1'>función semántica</h1>
<p class="ejemplos">Ejemplos: <i>El avión volaba <u class="r">bajo</u></i>.</p>
<p class="main">La función de <dfn id="receptor">receptor</dfn>.</p>`)
	sections := parseGTG(t, page)[0].Sections

	underlined := sections[1].Blocks[0].Paragraph.Inlines[0].Children[1]
	if underlined.Kind != model.InlineKindUnderline || underlined.Text != "bajo" {
		t.Errorf("underlined = %#v", underlined)
	}
	defined := sections[2].Blocks[0].Paragraph.Inlines[1]
	if defined.Kind != model.InlineKindStrong || defined.Text != "receptor" {
		t.Errorf("defined term = %#v", defined)
	}
}

func TestGTGParserReadsEveryLabelledFieldAndLevel(t *testing.T) {
	fields := []struct{ class, label string }{
		{"ejemplos", "Ejemplos"}, {"sinonimos", "Sinónimos"}, {"paradigma", "Paradigma"}, {"relacionados", "Relacionados"},
		{"familialex", "Familia léxica"}, {"esquema", "Esquema"}, {"tabla", "Tabla"}, {"referencias", "Referencias"},
	}
	var entry strings.Builder
	entry.WriteString(`<h1 stars='3' class='entrada'>adverbio</h1>`)
	want := make([]string, 0, len(fields)+1)
	want = append(want, "Nivel:")
	for _, field := range fields {
		entry.WriteString(`<p class="` + field.class + `">` + field.label + `: valor</p>`)
		want = append(want, field.label+":")
	}
	sections := parseGTG(t, gtgSyntheticPage(entry.String()))[0].Sections
	assertSectionHeads(t, sections, want...)
	if got := sectionText(sections[0]); got != "avanzado (★★★)" {
		t.Errorf("level = %q", got)
	}
}

func TestGTGParserNestsFieldsUnderNumberedSenses(t *testing.T) {
	page := gtgSyntheticPage(`<h1 class='entrada' stars='2'>paradigma</h1>
<p class="familialex">Familia: paradigmático.</p>
<div class="sense" n="1."><p class="relacionados">Relacionados: categoría léxica</p><p class="main">Primera.</p><p class="main">Sigue.</p></div>
<div class="sense" n="2"><p class="main">Segunda.</p><section class="infoCompl"><p class="tit7">Información complementaria</p><p class="adic">Nota.</p></section></div>`)
	sections := parseGTG(t, page)[0].Sections
	assertSectionHeads(t, sections, "Nivel:", "Familia:", "1.", "2.")
	assertSectionHeads(t, sections[2].Children, "Relacionados:", "")
	if got := sectionText(sections[2].Children[1]); got != "Primera.\nSigue." {
		t.Errorf("first sense = %q", got)
	}
	assertSectionHeads(t, sections[3].Children, "", "Información complementaria:")
}

func TestGTGParserKeepsListsAndUnwrappedText(t *testing.T) {
	sections := parseGTG(t, gtgSyntheticPage(`<h1 class='entrada'>pronombre relativo</h1>
<p class="main">Los dos paradigmas son los siguientes:</p>
<ol type="a">
<li><i>el cual, la cual.</i></li>
<li><i>el que, la que.</i> </li>
</ol>
<p class="main">Todos tienen antecedente.</p>
<ol><li>uno</li><li>dos</li></ol>
<ul><li>punto</li></ul>
<blockquote>Texto sin párrafo.</blockquote>`))[0].Sections
	assertSectionHeads(t, sections, "")
	want := "Los dos paradigmas son los siguientes:\na. el cual, la cual.\nb. el que, la que.\nTodos tienen antecedente.\n1. uno\n2. dos\n- punto\nTexto sin párrafo."
	if got := sectionText(sections[0]); got != want {
		t.Errorf("text = %q, want %q", got, want)
	}
}

func TestGTGParserKeepsRedirectEntriesAndHomonyms(t *testing.T) {
	articles := parseGTG(t, gtgSyntheticPage(`<h1 class='entrada'>papel temático</h1><?xml version="1.0"?>
<div>&gt; <a class="lnk.vers" href="/gtg/función-semántica">función semántica</a>.</div>
<h1 class='entrada'>tema<sup>3</sup></h1><p>V. en <a class="lnk.vers" href="/gtg/función-semántica">función semántica</a>.</p>`))
	if len(articles) != 2 {
		t.Fatalf("articles = %d, want 2", len(articles))
	}
	if articles[0].Lemma != "papel temático" || sectionText(articles[0].Sections[0]) != "> función semántica." {
		t.Errorf("redirect = %q %q", articles[0].Lemma, sectionText(articles[0].Sections[0]))
	}
	if articles[1].Lemma != "tema3" || sectionText(articles[1].Sections[0]) != "V. en función semántica." {
		t.Errorf("homonym = %q %q", articles[1].Lemma, sectionText(articles[1].Sections[0]))
	}
}

func TestGTGParserClassifiesPagesWithoutEntry(t *testing.T) {
	tests := []struct{ name, body, code string }{
		{"results block without headword", gtgSyntheticPage("<p>Sin resultados.</p>"), model.ProblemCodeArticleNotFound},
		{"results block with an unknown headword markup", gtgSyntheticPage("<h1 class='lema'>adverbio</h1><p>Texto.</p>"), model.ProblemCodeArticleExtractFailed},
		{"unrelated page", "<html><h1>Mantenimiento</h1></html>", model.ProblemCodeArticleExtractFailed},
		{"headword without content", gtgSyntheticPage(`<h1 class='entrada'>vacía</h1><div> </div>`), model.ProblemCodeArticleExtractFailed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := NewGTGParser().Parse(context.Background(), gtgDescriptor, fetch.Document{Body: []byte(tt.body)})
			problem, ok := model.AsProblem(err)
			if !ok || problem.Code != tt.code || problem.Source != "gtg" {
				t.Fatalf("problem = %#v (err %v), want code %q", problem, err, tt.code)
			}
		})
	}
}

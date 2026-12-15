package normalize

import (
	"bytes"
	"context"
	"os"
	"strings"
	"testing"

	"github.com/Disble/dlexa/internal/fetch"
	"github.com/Disble/dlexa/internal/model"
	"github.com/Disble/dlexa/internal/parse"
	"github.com/Disble/dlexa/internal/render"
)

func normalizeGTGPage(t *testing.T, page []byte) model.Entry {
	t.Helper()
	descriptor := model.SourceDescriptor{Name: "gtg"}
	parsed, _, err := parse.NewGTGParser().Parse(context.Background(), descriptor, fetch.Document{URL: "https://www.rae.es/gtg/oraci%C3%B3n-yuxtapuesta", Body: page})
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	result, err := NewGTGNormalizer().Normalize(context.Background(), descriptor, parsed)
	if err != nil {
		t.Fatalf("Normalize() error = %v", err)
	}
	return result.Entries[0]
}

func TestGTGNormalizerTurnsEntryReferencesIntoCommands(t *testing.T) {
	page, err := os.ReadFile("../parse/testdata/gtg-oracion-yuxtapuesta.html")
	if err != nil {
		t.Fatal(err)
	}
	entry := normalizeGTGPage(t, page)
	if entry.Headword != "oración yuxtapuesta" || entry.Source != "gtg" || entry.Article == nil {
		t.Fatalf("entry = %#v", entry)
	}
	for _, want := range []string{
		"→ [yuxtaposición](dlexa gtg yuxtaposición)",
		"→ [oración compuesta](dlexa gtg oración-compuesta)",
		"*GDLE* § 54.7, 55.2.1, 58.7-58.8",
		"Esquema: Ver esquema 23",
		"nuevo; <u>he abierto una cuenta en un banco</u>* cabría",
		"**oraciones correlativas**",
	} {
		if !strings.Contains(entry.Content, want) {
			t.Errorf("content misses %q\n%s", want, entry.Content)
		}
	}
	for _, noise := range []string{"https://www.rae.es", "facebook", "Rueda", "palabra-simple", "CLASIFICACIÓN"} {
		if strings.Contains(entry.Content, noise) {
			t.Errorf("content leaks %q", noise)
		}
	}
	citation := entry.Article.Citation
	if citation.ConsultedAt != "2026-12-11" || citation.CanonicalURL != "https://www.rae.es/gtg/oración-yuxtapuesta" || citation.Edition != "versión 1.0 en línea" {
		t.Errorf("citation = %#v", citation)
	}
}

func TestGTGNormalizerOnlyMapsEntryLinks(t *testing.T) {
	page := bytes.ReplaceAll([]byte(`<div id="resultados"><h1 class="entrada">x</h1><p class="main">LINK fin</p></div>`), []byte("LINK"),
		[]byte(`<a class="lnk.vers" href="per&#xED;odo">período</a>, <a class="lnk.vers" href="/gtg/palabra">palabra</a>, <a class="lnk.esq" href="#ESQ.8">esquema 8</a>, <a href="/gtg/docs/GTG_tablas_web.pdf">tablas</a> y <a href="/dpd/solo">solo</a>`))
	want := "→ [período](dlexa gtg período), → [palabra](dlexa gtg palabra), esquema 8, tablas y solo fin"
	if got := normalizeGTGPage(t, page).Content; got != want {
		t.Fatalf("content = %q, want %q", got, want)
	}
}

// The markup of these cases comes from the live entries named in each one.
func TestGTGNormalizerKeepsSourceSpacingAndStyles(t *testing.T) {
	tests := []struct{ name, markup, want string }{
		{"opening punctuation", `<i>¡<u class="r">Qué</u> bonito!; ¿<u class="r">Cuánto</u> cuesta?</i>`, "*¡<u>Qué</u> bonito!; ¿<u>Cuánto</u> cuesta?*"},
		{"pronombre recíproco: pronoun attached to the verb", `<i>Tr&#xE1;ten<u class="r">se</u> mejor</i>`, "*Tráten<u>se</u> mejor*"},
		{"pronombre recíproco: underlined word", `en <i>Marta y Carlos <u class="r">se</u> escriben cartas</i>, la`, "en *Marta y Carlos <u>se</u> escriben cartas*, la"},
		{"pronombre relativo: bracket after italics", `(<i>cuanto</i> [masculino o neutro]<i>, cuantas</i>)`, "(*cuanto* [masculino o neutro]*, cuantas*)"},
		{"queísmo: space between two styled words", `o <i>confiar:</i> <i>Me alegro</i>`, "o *confiar:* *Me alegro*"},
		{"space kept outside the markers", `<i>digas eso; </i>verbo`, "*digas eso;* verbo"},
		{"pronombre relativo: asterisk of an ungrammatical example", `la forma <i>*[con el que]</i>`, `la forma *\*[con el que]*`},
		{"pronombre tónico: position marker that is not a link", `los pronombres <a name="x"/>personales de <a class="lnk.vers" href="sujeto">sujeto</a>`, "los pronombres personales de → [sujeto](dlexa gtg sujeto)"},
		{"pronombre reasuntivo: reference without target", `<i>GDLE</i> § <a class="lnk.GD" href="#">7.1.2.4</a>, 34`, "*GDLE* § 7.1.2.4, 34"},
		{"tema3: term defined inside another entry", `V. en <a type="envNegr" href="funci&#xF3;n-sem&#xE1;ntica#tema&lt;sup&gt;3&lt;/sup&gt;">función semántica</a>.`, "V. en → [función semántica](dlexa gtg función-semántica)."},
		{"defined term", `los <dfn id="relativo_complejo">relativos complejos</dfn> son`, "los **relativos complejos** son"},
		{"link next to styled text", `<a class="lnk.vers" href="verbo-pronominal">verbo pronominal</a> <i>se</i>`, "→ [verbo pronominal](dlexa gtg verbo-pronominal) *se*"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry := normalizeGTGPage(t, []byte(`<div id="resultados"><h1 class='entrada'>x</h1><p class="main">`+tt.markup+`</p></div>`))
			if entry.Content != tt.want {
				t.Errorf("content = %q, want %q", entry.Content, tt.want)
			}
			rendered, err := render.NewMarkdownRenderer().Render(context.Background(), model.LookupResult{Entries: []model.Entry{entry}})
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(rendered), tt.want) {
				t.Errorf("rendered output misses %q:\n%s", tt.want, rendered)
			}
		})
	}
}

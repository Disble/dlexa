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
		"**he abierto una cuenta en un banco***", // closes together with the surrounding italics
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
		[]byte(`<a class="lnk.vers" href="per&#xED;odo">período</a>, <a class="lnk.vers" href="/gtg/palabra">palabra</a>, <a class="lnk.esq" href="#ESQ.8">esquema 8</a>, <a class="lnk.esq" href="/gtg/x#ESQ.9">esquema 9</a>, <a href="/gtg/docs/GTG_tablas_web.pdf">tablas</a> y <a href="/dpd/solo">solo</a>`))
	want := "→ [período](dlexa gtg período), → [palabra](dlexa gtg palabra), esquema 8, esquema 9, tablas y solo fin"
	if got := normalizeGTGPage(t, page).Content; got != want {
		t.Fatalf("content = %q, want %q", got, want)
	}
}

func TestGTGNormalizerKeepsOpeningPunctuationAttachedToUnderline(t *testing.T) {
	page := []byte(`<div id="resultados"><h1 class="entrada">adverbio exclamativo</h1><p class="ejemplos">Ejemplos: <i>¡<u class="r">Qué</u> bonito!; ¿<u class="r">Cuánto</u> cuesta?</i></p></div>`)
	want := "Ejemplos: *¡**Qué** bonito!; ¿**Cuánto** cuesta?*"
	if got := normalizeGTGPage(t, page).Content; got != want {
		t.Fatalf("content = %q, want %q", got, want)
	}
}

package app

import (
	"context"
	"io"
	"net/http"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Disble/dlexa/internal/config"
	"github.com/Disble/dlexa/internal/fetch"
	"github.com/Disble/dlexa/internal/model"
	"github.com/Disble/dlexa/internal/modules"
	modgtg "github.com/Disble/dlexa/internal/modules/gtg"
	"github.com/Disble/dlexa/internal/query"
	"github.com/Disble/dlexa/internal/render"
	"github.com/Disble/dlexa/internal/source"
)

type doerFunc func(*http.Request) (*http.Response, error)

func (fn doerFunc) Do(req *http.Request) (*http.Response, error) { return fn(req) }

// gtgPipelineSource returns the GTG source registered by the production wiring.
func gtgPipelineSource(t *testing.T, application *App) *source.PipelineSource {
	t.Helper()
	module, ok := application.registry.Module(commandGTG)
	if !ok {
		t.Fatal("gtg module not registered")
	}
	lookup := module.(*modgtg.Module).LookupForTesting().(*query.LookupService)
	resolved, err := lookup.RegistryForTesting().SourcesFor(model.LookupRequest{Query: "x", Sources: []string{commandGTG}})
	if err != nil || len(resolved) != 1 {
		t.Fatalf("resolved = %v, err = %v", resolved, err)
	}
	return resolved[0].(*source.PipelineSource)
}

func TestGTGLookupRendersEntryThroughProductionWiring(t *testing.T) {
	page, err := os.ReadFile("../parse/testdata/gtg-oracion-yuxtapuesta.html")
	if err != nil {
		t.Fatal(err)
	}
	cli := &fakeCLI{}
	application := New(cli)
	var requested string
	gtgPipelineSource(t, application).FetcherForTesting().(*fetch.GTGFetcher).Client = doerFunc(func(req *http.Request) (*http.Response, error) {
		requested = req.URL.String()
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(string(page))), Request: req}, nil
	})

	request := modules.Request{Query: "oración yuxtapuesta", Format: "markdown", NoCache: true}
	if err := application.ExecuteModule(context.Background(), commandGTG, request); err != nil {
		t.Fatalf(errExecuteModule, err)
	}
	if want := "https://www.rae.es/gtg/oraci%C3%B3n-yuxtapuesta"; requested != want {
		t.Errorf("requested = %q, want %q", requested, want)
	}
	output := cli.stdout.String()
	for _, want := range []string{
		"*Fuente: Glosario de términos gramaticales | Caché: MISS*",
		"Nivel: básico (★☆☆)",
		"→ [oración coordinada](dlexa gtg oración-coordinada)",
		"Información complementaria: Pueden considerarse",
		"Edition: versión 1.0 en línea",
	} {
		if !strings.Contains(output, want) {
			t.Errorf("output misses %q:\n%s", want, output)
		}
	}
}

func TestExecuteModuleUsesGTGSourceByDefault(t *testing.T) {
	loader := &appLoader{cfg: config.RuntimeConfig{DefaultFormat: "markdown", DefaultLookupSources: []string{"dpd"}, CacheEnabled: true}}
	module := &stubModule{command: commandGTG, response: modules.Response{Format: "markdown", Body: []byte("contenido")}}
	application := NewWithDependencies(&fakeCLI{}, loader, &appDoctor{}, modules.NewRegistry(module), render.NewEnvelopeRenderer())

	if err := application.ExecuteModule(context.Background(), commandGTG, modules.Request{Query: "adverbio"}); err != nil {
		t.Fatalf(errExecuteModule, err)
	}
	if got := module.lastRequest.Sources; !reflect.DeepEqual(got, []string{commandGTG}) {
		t.Fatalf("sources = %q, want [gtg]", got)
	}
}

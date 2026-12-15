package app

import (
	"context"
	"io"
	"net/http"
	"os"
	"reflect"
	"strings"
	"sync"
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

func TestGTGLookupListsHomonymsThroughProductionWiring(t *testing.T) {
	cli := &fakeCLI{}
	application := New(cli)
	requested := []string{}
	respond := func(body string) doerFunc {
		return func(req *http.Request) (*http.Response, error) {
			requested = append(requested, req.URL.String())
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
		}
	}
	gtgPipelineSource(t, application).FetcherForTesting().(*fetch.GTGFetcher).Client = respond(`<div class="bloque-txt" id="resultados"><p>No se ha encontrado el término introducido.</p></div>`)
	_, registry := requireSearchServiceAndRegistry(t, application)
	for _, registered := range registry.Providers() {
		if provider := requireSearchPipelineProvider(t, registered, "search"); provider.Descriptor().Name == commandGTG {
			provider.FetcherForTesting().(*fetch.DPDSearchFetcher).Client = respond(`["tema|tema3","tema clásico|tema-clásico"]`)
		}
	}

	if err := application.ExecuteModule(context.Background(), commandGTG, modules.Request{Query: "tema", Format: "markdown", NoCache: true}); err != nil {
		t.Fatalf(errExecuteModule, err)
	}
	if want := []string{"https://www.rae.es/gtg/tema", "https://www.rae.es/gtg/srv/keys?q=tema"}; !reflect.DeepEqual(requested, want) {
		t.Errorf("requested = %q, want %q", requested, want)
	}
	want := "- acción: Elegí una entrada:\n  - tema (1): `dlexa gtg tema1`\n  - tema (2): `dlexa gtg tema2`\n  - tema (3): `dlexa gtg tema3`"
	if got := cli.stdout.String(); !strings.Contains(got, want) || strings.Contains(got, "tema-clásico") {
		t.Errorf("output:\n%s", got)
	}
}

func TestFederatedSearchQueriesTheGTGWithDPDPriority(t *testing.T) {
	cli := &fakeCLI{}
	application := New(cli)
	_, registry := requireSearchServiceAndRegistry(t, application)
	payloads := map[string]string{"dpd": `[]`, "gtg": `["complemento directo|complemento directo"]`}
	requested := map[string]string{}
	priorities := map[string]int{}
	var mu sync.Mutex
	for _, registered := range registry.Providers() {
		provider := requireSearchPipelineProvider(t, registered, "search")
		name := provider.Descriptor().Name
		priorities[name] = provider.Descriptor().Priority
		client := doerFunc(func(req *http.Request) (*http.Response, error) {
			mu.Lock()
			defer mu.Unlock()
			requested[name] = req.URL.String()
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(payloads[name])), Request: req}, nil
		})
		switch fetcher := provider.FetcherForTesting().(type) {
		case *fetch.DPDSearchFetcher:
			if _, ok := fetcher.Client.(*fetch.GovernedDoer); !ok {
				t.Errorf("%s client = %T, want governed", name, fetcher.Client)
			}
			fetcher.Client = client
		case *fetch.LiveSearchFetcher:
			fetcher.Client = client
		}
	}

	if err := application.ExecuteModule(context.Background(), "search", modules.Request{Query: "complemento directo", Format: "markdown", NoCache: true}); err != nil {
		t.Fatalf(errExecuteModule, err)
	}
	if priorities["gtg"] != priorities["dpd"] || priorities["gtg"] >= priorities["search"] {
		t.Errorf("priorities = %v, want gtg tied with dpd above search", priorities)
	}
	if want := "https://www.rae.es/gtg/srv/keys?q=complemento+directo"; requested["gtg"] != want {
		t.Errorf("gtg request = %q, want %q", requested["gtg"], want)
	}
	for _, want := range []string{"clasificación: gtg-entry", "fuente: Glosario de términos gramaticales", "ver_contenido: `dlexa gtg complemento-directo`"} {
		if !strings.Contains(cli.stdout.String(), want) {
			t.Errorf("output misses %q:\n%s", want, cli.stdout.String())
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

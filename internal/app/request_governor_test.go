package app

import (
	"context"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Disble/dlexa/internal/modules"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (fn transportFunc) RoundTrip(req *http.Request) (*http.Response, error) { return fn(req) }

// Every command shares one governed client, so a block seen by one of them stops the rest.
func TestEveryCommandStopsAfterTheUpstreamBlocksOne(t *testing.T) {
	commands := []string{"dpd", "gtg", "espanol-al-dia", "duda-linguistica", "noticia", "search"}
	for _, first := range commands {
		t.Run(first, func(t *testing.T) {
			var requests atomic.Int32
			original := http.DefaultTransport
			t.Cleanup(func() { http.DefaultTransport = original })
			http.DefaultTransport = transportFunc(func(req *http.Request) (*http.Response, error) {
				requests.Add(1)
				return &http.Response{StatusCode: http.StatusForbidden, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("blocked")), Request: req}, nil
			})

			cli := &fakeCLI{}
			application := New(cli)
			run := func(command string) {
				t.Helper()
				request := modules.Request{Query: "tema", Format: "markdown", NoCache: true, Sources: []string{command}}
				if err := application.ExecuteModule(context.Background(), command, request); err != nil {
					t.Fatalf(errExecuteModule, err)
				}
			}
			run(first)
			if got := requests.Load(); got != 1 {
				t.Fatalf("requests of the first command = %d, want 1", got)
			}
			for _, command := range commands {
				cli.stdout.Reset()
				run(command)
				if output := cli.stdout.String(); !strings.Contains(output, "paused after status 403; retry in 10m0s") {
					t.Errorf("%s does not say when to retry:\n%s", command, output)
				}
			}
			if got := requests.Load(); got != 1 {
				t.Errorf("requests = %d, want 1: some command skips the shared governor", got)
			}
		})
	}
}

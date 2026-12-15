package fetch

import (
	"io/fs"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

// Fetchers only accept a governed client, but nothing stops new code from building its own.
func TestOnlyTheSharedClientReachesTheNetwork(t *testing.T) {
	ungoverned := regexp.MustCompile(`\bhttp\.(Client\b|DefaultClient\b|DefaultTransport\b|Transport\b|Get\(|Head\(|Post\(|PostForm\()`)
	root := os.DirFS("../..")
	found := 0
	for _, dir := range []string{"cmd", "internal", "scripts"} {
		err := fs.WalkDir(root, dir, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			content, err := fs.ReadFile(root, path)
			if err != nil {
				return err
			}
			if !ungoverned.Match(content) {
				return nil
			}
			found++
			if path != "internal/fetch/client.go" {
				t.Errorf("%s reaches the network without the shared client; receive a *fetch.GovernedDoer instead", path)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if found == 0 {
		t.Error("the shared client was not found; the pattern no longer detects anything")
	}
}

func TestMissingClientFailsInsteadOfReachingTheNetwork(t *testing.T) {
	resp, err := NewGTGFetcher(nil, testBaseURL, testUserAgent).Client.Do(mustRequest(t))
	closeResponse(resp)
	if err == nil {
		t.Fatal("Do() error = nil, want missing client error")
	}
}

func TestNewClientAppliesTheDefaultTimeout(t *testing.T) {
	for timeout, want := range map[time.Duration]time.Duration{0: 10 * time.Second, 3 * time.Second: 3 * time.Second} {
		if got := NewClient(timeout, GovernanceConfig{}).next.(*http.Client).Timeout; got != want {
			t.Errorf("NewClient(%s) timeout = %s, want %s", timeout, got, want)
		}
	}
}

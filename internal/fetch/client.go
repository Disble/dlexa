package fetch

import (
	"net/http"
	"time"
)

// NewClient creates the HTTP client shared by every fetcher that reaches the RAE.
// It is the only place that builds an http.Client, so no request skips the governor.
func NewClient(timeout time.Duration, cfg GovernanceConfig) *GovernedDoer {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	return NewGovernedDoer(&http.Client{Timeout: timeout}, cfg)
}

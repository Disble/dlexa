package fetch

import (
	"errors"
	"net/http"
	"testing"
	"time"
)

func TestGovernedDoerEntersCooldownOnFirst429AndFailsFast(t *testing.T) {
	now := time.Date(2026, time.April, 8, 19, 0, 0, 0, time.UTC)
	upstream := &countingDoer{response: httpResponse(http.StatusTooManyRequests, "limited")}
	governed := NewGovernedDoer(upstream, GovernanceConfig{CooldownBase: 5 * time.Second, CooldownMax: 30 * time.Second})
	governed.now = func() time.Time { return now }

	firstResp, err := governed.Do(mustRequest(t))
	defer closeResponse(firstResp)
	requirePause(t, err, http.StatusTooManyRequests, 5*time.Second)
	if upstream.calls != 1 {
		t.Fatalf("upstream calls after first 429 = %d, want 1", upstream.calls)
	}

	secondResp, err := governed.Do(mustRequest(t))
	defer closeResponse(secondResp)
	requirePause(t, err, http.StatusTooManyRequests, 5*time.Second)
	if upstream.calls != 1 {
		t.Fatalf("upstream calls during cooldown = %d, want 1", upstream.calls)
	}
}

func TestGovernedDoerUsesRetryAfterBeforeFallbackBackoff(t *testing.T) {
	now := time.Date(2026, time.April, 8, 19, 0, 0, 0, time.UTC)
	upstream := &countingDoer{response: func(req *http.Request) (*http.Response, error) {
		resp, err := httpResponse(http.StatusTooManyRequests, "limited")(req)
		if err != nil {
			return nil, err
		}
		if resp.Header == nil {
			resp.Header = make(http.Header)
		}
		resp.Header.Set("Retry-After", "17")
		return resp, nil
	}}
	governed := NewGovernedDoer(upstream, GovernanceConfig{CooldownBase: 5 * time.Second, CooldownMax: 30 * time.Second, RespectRetryAfter: true})
	governed.now = func() time.Time { return now }

	resp, err := governed.Do(mustRequest(t))
	defer closeResponse(resp)
	requirePause(t, err, http.StatusTooManyRequests, 17*time.Second)
	now = now.Add(10 * time.Second)
	secondResp, err := governed.Do(mustRequest(t))
	defer closeResponse(secondResp)
	requirePause(t, err, http.StatusTooManyRequests, 7*time.Second)
}

func TestGovernedDoerFallsBackToBoundedExponentialBackoff(t *testing.T) {
	now := time.Date(2026, time.April, 8, 19, 0, 0, 0, time.UTC)
	upstream := &countingDoer{response: httpResponse(http.StatusTooManyRequests, "limited")}
	governed := NewGovernedDoer(upstream, GovernanceConfig{CooldownBase: 5 * time.Second, CooldownMax: 12 * time.Second})
	governed.now = func() time.Time { return now }

	firstResp, err := governed.Do(mustRequest(t))
	defer closeResponse(firstResp)
	requirePause(t, err, http.StatusTooManyRequests, 5*time.Second)
	now = now.Add(6 * time.Second)
	secondResp, err := governed.Do(mustRequest(t))
	defer closeResponse(secondResp)
	requirePause(t, err, http.StatusTooManyRequests, 10*time.Second)
	now = now.Add(9 * time.Second)
	thirdResp, err := governed.Do(mustRequest(t))
	defer closeResponse(thirdResp)
	requirePause(t, err, http.StatusTooManyRequests, time.Second)
}

func TestGovernedDoerLeavesPlainTransportErrorsUngoverned(t *testing.T) {
	upstream := &countingDoer{response: func(*http.Request) (*http.Response, error) {
		return nil, errors.New("dial tcp refused")
	}}
	governed := NewGovernedDoer(upstream, GovernanceConfig{CooldownBase: 5 * time.Second, CooldownMax: 30 * time.Second})

	for range 2 {
		resp, err := governed.Do(mustRequest(t))
		closeResponse(resp)
		if err == nil {
			t.Fatal("Do() error = nil, want transport error")
		}
	}
	if upstream.calls != 2 {
		t.Fatalf("upstream calls = %d, want 2 without cooldown", upstream.calls)
	}
}

func TestGovernedDoerPausesAfterABlockAndResumesLater(t *testing.T) {
	now := time.Date(2026, time.April, 8, 19, 0, 0, 0, time.UTC)
	upstream := &countingDoer{response: httpResponse(http.StatusForbidden, "blocked")}
	governed := NewGovernedDoer(upstream, GovernanceConfig{BlockCooldown: 10 * time.Minute, CooldownBase: 5 * time.Second, CooldownMax: time.Minute})
	governed.now = func() time.Time { return now }

	resp, err := governed.Do(mustRequest(t))
	closeResponse(resp)
	requirePause(t, err, http.StatusForbidden, 10*time.Minute)

	now = now.Add(10 * time.Minute)
	upstream.response = httpResponse(http.StatusOK, "ok")
	resp, err = governed.Do(mustRequest(t))
	closeResponse(resp)
	if err != nil || upstream.calls != 2 {
		t.Fatalf("after the pause: err = %v, calls = %d", err, upstream.calls)
	}
}

// The search sends requests in parallel: one can succeed, or get a shorter pause, after another was blocked.
func TestGovernedDoerKeepsThePauseWhenAnEarlierRequestFinishes(t *testing.T) {
	for _, late := range []int{http.StatusOK, http.StatusTooManyRequests} {
		t.Run(http.StatusText(late), func(t *testing.T) {
			now := time.Date(2026, time.April, 8, 19, 0, 0, 0, time.UTC)
			var governed *GovernedDoer
			nested := false
			governed = NewGovernedDoer(roundTripFunc(func(req *http.Request) (*http.Response, error) {
				if nested {
					return httpResponse(http.StatusForbidden, "blocked")(req)
				}
				nested = true
				resp, err := governed.Do(req) // A second request is blocked while this one is in flight.
				closeResponse(resp)
				requirePause(t, err, http.StatusForbidden, 10*time.Minute)
				return httpResponse(late, "late")(req)
			}), GovernanceConfig{BlockCooldown: 10 * time.Minute, CooldownBase: 5 * time.Second, CooldownMax: time.Minute})
			governed.now = func() time.Time { return now }

			resp, _ := governed.Do(mustRequest(t))
			closeResponse(resp)
			resp, err := governed.Do(mustRequest(t))
			closeResponse(resp)
			requirePause(t, err, http.StatusForbidden, 10*time.Minute)
		})
	}
}

func requirePause(t *testing.T, err error, status int, remaining time.Duration) {
	t.Helper()
	var cooldownErr *RateLimitCooldownError
	if !errors.As(err, &cooldownErr) {
		t.Fatalf("Do() error = %v, want *RateLimitCooldownError", err)
	}
	if cooldownErr.Status != status || cooldownErr.Remaining != remaining {
		t.Fatalf("pause = %d for %s, want %d for %s", cooldownErr.Status, cooldownErr.Remaining, status, remaining)
	}
}

type countingDoer struct {
	response func(*http.Request) (*http.Response, error)
	calls    int
}

func (d *countingDoer) Do(req *http.Request) (*http.Response, error) {
	d.calls++
	return d.response(req)
}

func mustRequest(t *testing.T) *http.Request {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, "https://example.invalid/search/node?keys=tilde", nil)
	if err != nil {
		t.Fatalf("NewRequest() error = %v", err)
	}
	return req
}

func closeResponse(resp *http.Response) {
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}
}

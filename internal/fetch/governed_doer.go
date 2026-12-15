package fetch

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// GovernanceConfig configures how long requests stop after the upstream rejects one.
type GovernanceConfig struct {
	// BlockCooldown applies to 403, the usual answer of a block. The rest applies to 429.
	BlockCooldown     time.Duration
	CooldownBase      time.Duration
	CooldownMax       time.Duration
	RespectRetryAfter bool
}

// RateLimitCooldownError reports that requests are paused because the upstream answered 429 or 403.
type RateLimitCooldownError struct {
	Status    int
	Until     time.Time
	Remaining time.Duration
}

func (e *RateLimitCooldownError) Error() string {
	if e == nil {
		return "requests to the RAE are paused"
	}
	return fmt.Sprintf("requests to the RAE are paused after status %d; retry in %s", e.Status, e.Remaining.Round(time.Second))
}

// GovernedDoer decorates another Doer: after a 429 or a 403 it rejects every request until the pause ends.
type GovernedDoer struct {
	next Doer
	cfg  GovernanceConfig
	now  func() time.Time

	mu             sync.Mutex
	consecutive429 int
	cooldownUntil  time.Time
	cooldownStatus int
}

// NewGovernedDoer wraps a Doer with bounded 429 and 403 governance.
func NewGovernedDoer(next Doer, cfg GovernanceConfig) *GovernedDoer {
	base := cfg.CooldownBase
	if base <= 0 {
		base = 5 * time.Second
	}
	maxCooldown := cfg.CooldownMax
	if maxCooldown <= 0 || maxCooldown < base {
		maxCooldown = base
	}
	blockCooldown := cfg.BlockCooldown
	if blockCooldown <= 0 {
		blockCooldown = maxCooldown
	}
	return &GovernedDoer{
		next: next,
		cfg: GovernanceConfig{
			BlockCooldown:     blockCooldown,
			CooldownBase:      base,
			CooldownMax:       maxCooldown,
			RespectRetryAfter: cfg.RespectRetryAfter,
		},
		now: func() time.Time { return time.Now().UTC() },
	}
}

// Do executes the request, or returns a RateLimitCooldownError when the upstream rejects it or a pause is active.
func (g *GovernedDoer) Do(req *http.Request) (*http.Response, error) {
	if g == nil || g.next == nil {
		return nil, errors.New("http client is not configured")
	}
	if err := g.cooldownError(); err != nil {
		return nil, err
	}

	resp, err := g.next.Do(req)
	if err != nil || resp == nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusTooManyRequests && resp.StatusCode != http.StatusForbidden {
		g.resetCooldown()
		return resp, nil
	}

	_ = resp.Body.Close()
	g.enterCooldown(resp)
	return nil, g.cooldownError()
}

func (g *GovernedDoer) cooldownError() error {
	g.mu.Lock()
	defer g.mu.Unlock()
	remaining := g.cooldownUntil.Sub(g.now())
	if remaining <= 0 {
		return nil
	}
	return &RateLimitCooldownError{Status: g.cooldownStatus, Until: g.cooldownUntil, Remaining: remaining}
}

// resetCooldown forgets past rejections. A success that arrives during a pause belongs to a
// request sent before it, so it must not lift the pause.
func (g *GovernedDoer) resetCooldown() {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.now().Before(g.cooldownUntil) {
		return
	}
	g.consecutive429 = 0
	g.cooldownUntil = time.Time{}
}

func (g *GovernedDoer) enterCooldown(resp *http.Response) {
	now := g.now()
	g.mu.Lock()
	defer g.mu.Unlock()

	cooldown := g.cfg.BlockCooldown
	if resp.StatusCode == http.StatusTooManyRequests {
		g.consecutive429++
		cooldown = g.backoffDuration(now, resp)
	}
	// Concurrent requests can be rejected together: the longest pause wins.
	if until := now.Add(cooldown); until.After(g.cooldownUntil) {
		g.cooldownUntil, g.cooldownStatus = until, resp.StatusCode
	}
}

func (g *GovernedDoer) backoffDuration(now time.Time, resp *http.Response) time.Duration {
	if g.cfg.RespectRetryAfter {
		if retryAfter, ok := parseRetryAfter(now, resp); ok {
			return clampDuration(retryAfter, g.cfg.CooldownBase, g.cfg.CooldownMax)
		}
	}
	shift := g.consecutive429 - 1
	if shift < 0 {
		shift = 0
	}
	backoff := g.cfg.CooldownBase << shift
	return clampDuration(backoff, g.cfg.CooldownBase, g.cfg.CooldownMax)
}

func parseRetryAfter(now time.Time, resp *http.Response) (time.Duration, bool) {
	if resp == nil {
		return 0, false
	}
	raw := strings.TrimSpace(resp.Header.Get("Retry-After"))
	if raw == "" {
		return 0, false
	}
	if seconds, err := strconv.Atoi(raw); err == nil {
		return time.Duration(seconds) * time.Second, true
	}
	if when, err := http.ParseTime(raw); err == nil {
		return when.Sub(now), true
	}
	return 0, false
}

func clampDuration(value, minimum, maximum time.Duration) time.Duration {
	if value < minimum {
		return minimum
	}
	if value > maximum {
		return maximum
	}
	return value
}

// Package config defines configuration types and loaders for dlexa.
package config

import (
	"context"
	"time"
)

// DPDConfig holds connection settings for the RAE DPD source.
type DPDConfig struct {
	BaseURL   string
	Timeout   time.Duration
	UserAgent string
}

// RequestGovernanceConfig holds how long every request to the RAE stops after a rejection.
type RequestGovernanceConfig struct {
	BlockCooldown     time.Duration
	CooldownBase      time.Duration
	CooldownMax       time.Duration
	RespectRetryAfter bool
}

// SearchConfig holds search-specific runtime configuration.
type SearchConfig struct {
	DefaultProviders []string
	MaxConcurrent    int
}

// RuntimeConfig aggregates all runtime settings used by the application.
type RuntimeConfig struct {
	DefaultFormat        string
	DefaultLookupSources []string
	CacheEnabled         bool
	CacheTTL             time.Duration
	DPD                  DPDConfig
	Search               SearchConfig
	Governance           RequestGovernanceConfig
}

// Loader loads and returns the runtime configuration.
type Loader interface {
	Load(ctx context.Context) (RuntimeConfig, error)
}

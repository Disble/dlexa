package search

import (
	"strings"

	"github.com/Disble/dlexa/internal/model"
)

// QueryPlanner builds provider-specific execution variants for one search request.
type QueryPlanner interface {
	Plan(request model.SearchRequest, providers []Provider) ExecutionPlan
}

// ExecutionPlan describes the provider-specific requests to execute for one search call.
type ExecutionPlan struct {
	OriginalRequest model.SearchRequest
	ProviderPlans   []ProviderPlan
}

// ProviderPlan contains the ordered request variants to try for one provider.
type ProviderPlan struct {
	Provider Provider
	Requests []model.SearchRequest
}

// ProviderQueryStrategy creates ordered query variants for one named provider.
type ProviderQueryStrategy interface {
	ProviderName() string
	BuildQueries(raw string) []string
}

// ProviderAwarePlanner applies provider-specific query strategies while preserving request metadata.
type ProviderAwarePlanner struct {
	strategies map[string]ProviderQueryStrategy
}

// NewProviderAwarePlanner creates a planner with optional provider-specific strategies.
func NewProviderAwarePlanner(strategies ...ProviderQueryStrategy) *ProviderAwarePlanner {
	planner := &ProviderAwarePlanner{strategies: make(map[string]ProviderQueryStrategy, len(strategies))}
	for _, strategy := range strategies {
		if strategy == nil {
			continue
		}
		providerName := strings.TrimSpace(strategy.ProviderName())
		if providerName == "" {
			continue
		}
		planner.strategies[providerName] = strategy
	}
	return planner
}

// Plan builds provider-specific request variants, defaulting to the original query.
func (p *ProviderAwarePlanner) Plan(request model.SearchRequest, providers []Provider) ExecutionPlan {
	plan := ExecutionPlan{
		OriginalRequest: request,
		ProviderPlans:   make([]ProviderPlan, 0, len(providers)),
	}
	for _, provider := range providers {
		queries := p.queriesFor(provider, request.Query)
		requests := make([]model.SearchRequest, 0, len(queries))
		for _, query := range queries {
			variant := request
			variant.Query = query
			requests = append(requests, variant)
		}
		if len(requests) == 0 {
			requests = append(requests, request)
		}
		plan.ProviderPlans = append(plan.ProviderPlans, ProviderPlan{Provider: provider, Requests: requests})
	}
	return plan
}

func (p *ProviderAwarePlanner) queriesFor(provider Provider, raw string) []string {
	if p != nil {
		if strategy, ok := p.strategies[provider.Descriptor().Name]; ok {
			if queries := dedupeQueries(strategy.BuildQueries(raw)); len(queries) > 0 {
				return queries
			}
		}
	}
	return dedupeQueries([]string{raw})
}

func dedupeQueries(queries []string) []string {
	seen := make(map[string]struct{}, len(queries))
	unique := make([]string, 0, len(queries))
	for _, query := range queries {
		trimmed := strings.TrimSpace(query)
		if trimmed == "" {
			continue
		}
		key := strings.ToLower(trimmed)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		unique = append(unique, query)
	}
	return unique
}

// IdentityStrategy preserves the original query for one provider.
type IdentityStrategy struct{ providerName string }

// NewIdentityStrategy creates a strategy that keeps the original query untouched.
func NewIdentityStrategy(providerName string) IdentityStrategy {
	return IdentityStrategy{providerName: strings.TrimSpace(providerName)}
}

// ProviderName returns the provider handled by the identity strategy.
func (s IdentityStrategy) ProviderName() string { return s.providerName }

// BuildQueries returns the original query as the only variant.
func (s IdentityStrategy) BuildQueries(raw string) []string { return []string{raw} }

// DPDFirstTokenStrategy prioritizes the first lexical token for multi-token DPD queries.
type DPDFirstTokenStrategy struct{}

// NewDPDFirstTokenStrategy creates the MVP DPD strategy for compact LLM-issued queries.
func NewDPDFirstTokenStrategy() DPDFirstTokenStrategy { return DPDFirstTokenStrategy{} }

// ProviderName returns the provider handled by the strategy.
func (s DPDFirstTokenStrategy) ProviderName() string { return "dpd" }

// BuildQueries tries the first lexical token first, then the original query.
func (s DPDFirstTokenStrategy) BuildQueries(raw string) []string {
	firstToken := firstSearchToken(raw)
	if firstToken == "" {
		return []string{raw}
	}
	if len(strings.Fields(raw)) <= 1 {
		return []string{raw}
	}
	return []string{firstToken, raw}
}

func firstSearchToken(raw string) string {
	for _, token := range strings.Fields(raw) {
		cleaned := strings.Trim(token, `"'“”‘’.,;:!?¡¿()[]{}<>`)
		if cleaned != "" {
			return cleaned
		}
	}
	return ""
}

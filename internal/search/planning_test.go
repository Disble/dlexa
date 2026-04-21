package search

import (
	"reflect"
	"testing"

	"github.com/Disble/dlexa/internal/model"
)

func TestProviderAwarePlannerBuildsProviderSpecificVariants(t *testing.T) {
	planner := NewProviderAwarePlanner(NewIdentityStrategy("search"), NewDPDFirstTokenStrategy())
	providers := []Provider{
		&providerStub{descriptor: model.SourceDescriptor{Name: "search", Priority: 2}},
		&providerStub{descriptor: model.SourceDescriptor{Name: "dpd", Priority: 1}},
	}

	plan := planner.Plan(model.SearchRequest{Query: "coma que explicativa", Format: "markdown", NoCache: true}, providers)
	if len(plan.ProviderPlans) != 2 {
		t.Fatalf("provider plans len = %d, want 2", len(plan.ProviderPlans))
	}

	if got := plannedQueries(plan.ProviderPlans[0]); !reflect.DeepEqual(got, []string{"coma que explicativa"}) {
		t.Fatalf("search queries = %#v, want original query only", got)
	}
	if got := plannedQueries(plan.ProviderPlans[1]); !reflect.DeepEqual(got, []string{"coma", "coma que explicativa"}) {
		t.Fatalf("dpd queries = %#v, want first-token repair then original query", got)
	}
	if got := plan.ProviderPlans[1].Requests[0].Format; got != "markdown" {
		t.Fatalf("planned format = %q, want markdown", got)
	}
	if !plan.ProviderPlans[1].Requests[0].NoCache {
		t.Fatal("planned request should preserve NoCache=true")
	}
}

func TestDPDFirstTokenStrategyDedupesSingleTokenAndQuotes(t *testing.T) {
	strategy := NewDPDFirstTokenStrategy()
	for _, tc := range []struct {
		name string
		raw  string
		want []string
	}{
		{name: "single token stays untouched", raw: "coma", want: []string{"coma"}},
		{name: "quoted first token is cleaned", raw: `"coma" que explicativa`, want: []string{"coma", `"coma" que explicativa`}},
		{name: "blank query keeps fallback path", raw: "   ", want: []string{"   "}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := strategy.BuildQueries(tc.raw); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("BuildQueries(%q) = %#v, want %#v", tc.raw, got, tc.want)
			}
		})
	}
}

func plannedQueries(plan ProviderPlan) []string {
	queries := make([]string, 0, len(plan.Requests))
	for _, request := range plan.Requests {
		queries = append(queries, request.Query)
	}
	return queries
}

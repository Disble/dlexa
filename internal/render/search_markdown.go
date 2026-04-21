package render

import (
	"context"
	"fmt"
	"strings"

	"github.com/Disble/dlexa/internal/model"
)

// SearchMarkdownRenderer renders search results as human-readable markdown/text.
type SearchMarkdownRenderer struct{}

// NewSearchMarkdownRenderer creates a SearchMarkdownRenderer.
func NewSearchMarkdownRenderer() *SearchMarkdownRenderer {
	return &SearchMarkdownRenderer{}
}

// Format returns "markdown".
func (r *SearchMarkdownRenderer) Format() string {
	return "markdown"
}

// Render formats the search result as human-readable markdown/text.
func (r *SearchMarkdownRenderer) Render(ctx context.Context, result model.SearchResult) ([]byte, error) {
	_ = ctx
	var builder strings.Builder
	query := strings.TrimSpace(result.Request.Query)
	if result.Outcome == model.SearchOutcomeNoResults || len(result.Candidates) == 0 {
		fmt.Fprintf(&builder, "## Resultado semántico para %q\n\n", query)
		fmt.Fprintf(&builder, "No se encontraron resultados normativos útiles para %q.\n\n", query)
		appendSearchProblems(&builder, result.Problems)
		builder.WriteString("- siguiente_paso: `dlexa search <consulta más específica>`")
		return []byte(builder.String()), nil
	}

	fmt.Fprintf(&builder, "## Resultado semántico para %q\n\n", query)
	fmt.Fprintf(&builder, "- total_candidatos: %d\n", len(result.Candidates))
	fmt.Fprintf(&builder, "- siguiente_paso: `%s`\n", searchNextCommand(result.Candidates[0], query))

	for idx, candidate := range result.Candidates {
		fmt.Fprintf(&builder, "\n### %d. %s\n", idx+1, searchTitle(candidate))
		fmt.Fprintf(&builder, "- snippet: %s\n", searchSnippet(candidate))
		if classification := strings.TrimSpace(candidate.Classification); classification != "" {
			fmt.Fprintf(&builder, "- clasificación: %s\n", classification)
		}
		if sourceHint := strings.TrimSpace(candidate.SourceHint); sourceHint != "" {
			fmt.Fprintf(&builder, "- fuente: %s\n", sourceHint)
		}
		if strings.TrimSpace(candidate.Module) == "unknown" {
			if url := strings.TrimSpace(candidate.URL); url != "" {
				fmt.Fprintf(&builder, "- url: %s\n", url)
			}
			fmt.Fprintf(&builder, "- seguir_buscando: `%s`\n", searchNextCommand(candidate, query))
			continue
		}
		builder.WriteString(searchSuggestionLines(candidate, query))
	}
	for _, warning := range result.Warnings {
		if msg := strings.TrimSpace(warning.Message); msg != "" {
			fmt.Fprintf(&builder, "⚠️  %s\n", msg)
		}
	}
	appendSearchProblems(&builder, result.Problems)
	return []byte(strings.TrimRight(builder.String(), "\n")), nil
}

func appendSearchProblems(builder *strings.Builder, problems []model.Problem) {
	if len(problems) == 0 {
		return
	}
	builder.WriteString("\n\n## Problemas detectados\n")
	for _, problem := range problems {
		if source := strings.TrimSpace(problem.Source); source != "" {
			fmt.Fprintf(builder, "- [%s] %s\n", source, strings.TrimSpace(problem.Message))
			continue
		}
		fmt.Fprintf(builder, "- %s\n", strings.TrimSpace(problem.Message))
	}
}

func searchSuggestionLines(candidate model.SearchCandidate, query string) string {
	if candidate.Deferred {
		if block := renderDeferredAccessBlock(candidate, query); block != "" {
			return block + "\n"
		}
		return ""
	}
	return fmt.Sprintf("- ver_contenido: `%s`\n", searchNextCommand(candidate, query))
}

func renderDeferredAccessBlock(candidate model.SearchCandidate, query string) string {
	var parts []string
	if url := strings.TrimSpace(candidate.URL); url != "" {
		parts = append(parts, "  🌐 "+url)
	}
	if cmd := searchNextCommand(candidate, query); strings.TrimSpace(cmd) != "" {
		parts = append(parts, "- seguir_buscando: `"+cmd+"`")
	}
	return strings.Join(parts, "\n")
}

func searchTitle(candidate model.SearchCandidate) string {
	for _, value := range []string{candidate.Title, candidate.DisplayText, candidate.ArticleKey, candidate.ID} {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return "resultado"
}

func searchSnippet(candidate model.SearchCandidate) string {
	for _, value := range []string{candidate.Snippet, candidate.DisplayText, candidate.ArticleKey} {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return "Sin snippet disponible."
}

func searchNextCommand(candidate model.SearchCandidate, query string) string {
	if trimmed := strings.TrimSpace(candidate.NextCommand); trimmed != "" {
		return trimmed
	}
	if key := strings.TrimSpace(candidate.ArticleKey); key != "" {
		return fmt.Sprintf("dlexa dpd %s", key)
	}
	if trimmedQuery := strings.TrimSpace(query); trimmedQuery != "" {
		return fmt.Sprintf("dlexa search %s", trimmedQuery)
	}
	return "dlexa search <consulta>"
}

package engine

import (
	"context"

	"github.com/Disble/dlexa/internal/model"
	legacyparse "github.com/Disble/dlexa/internal/parse"
)

// GTGArticleParser is the engine-native wrapper for the GTG entry parser.
type GTGArticleParser struct {
	legacy *legacyparse.GTGParser
}

// NewGTGArticleParser creates an engine-native wrapper for GTG entry parsing.
func NewGTGArticleParser() *GTGArticleParser {
	return &GTGArticleParser{legacy: legacyparse.NewGTGParser()}
}

// ParseArticle delegates to the GTG parser implementation without behavior changes.
func (p *GTGArticleParser) ParseArticle(ctx context.Context, input ParseInput) (ArticleResult, []model.Warning, error) {
	return p.legacy.Parse(ctx, input.Descriptor, input.Document)
}

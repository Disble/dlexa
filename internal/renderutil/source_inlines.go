package renderutil

import (
	"strings"

	"github.com/Disble/dlexa/internal/model"
)

// RenderSourceInlines renders inlines whose texts keep the spaces of the source.
// Unlike RenderMarkdownInlines, it never infers a space between two inlines.
func RenderSourceInlines(inlines []model.Inline) string {
	return strings.Join(strings.Fields(renderSourceInlines(inlines)), " ")
}

func renderSourceInlines(inlines []model.Inline) string {
	var builder strings.Builder
	for _, inline := range inlines {
		text := strings.ReplaceAll(inline.Text, "*", `\*`)
		if len(inline.Children) > 0 {
			text = renderSourceInlines(inline.Children)
		}
		content := strings.TrimSpace(text)
		if content == "" {
			builder.WriteString(text)
			continue
		}
		// Markers must touch the text they style, so outer spaces stay outside.
		start := strings.Index(text, content)
		builder.WriteString(text[:start] + wrapSourceInline(inline, content) + text[start+len(content):])
	}
	return builder.String()
}

func wrapSourceInline(inline model.Inline, content string) string {
	switch inline.Kind {
	case model.InlineKindWorkTitle, model.InlineKindEmphasis:
		return "*" + content + "*"
	case model.InlineKindStrong:
		return "**" + content + "**"
	case model.InlineKindUnderline:
		return "<u>" + content + "</u>"
	case model.InlineKindReference:
		return "→ [" + content + "](" + inline.Target + ")"
	default:
		return content
	}
}

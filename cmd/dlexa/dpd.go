package main

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/Disble/dlexa/internal/model"
	"github.com/Disble/dlexa/internal/modules"
	"github.com/spf13/cobra"
)

func newDPDCommand(ctx context.Context, runtime runtimeRunner, format *string, noCache *bool) *cobra.Command {
	var excerpt []string
	cmd := &cobra.Command{
		Use:           "dpd <query>",
		Short:         "Consulta una entrada del Diccionario panhispánico de dudas.",
		SilenceErrors: true,
		SilenceUsage:  true,
		Args:          cobra.MinimumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return runtime.RunModule(ctx, commandDPD, buildDPDRequest(args, excerpt, strings.TrimSpace(*format), *noCache))
		},
	}
	cmd.AddCommand(newDPDSearchCommand(ctx, runtime, format, noCache))
	cmd.SetHelpFunc(func(*cobra.Command, []string) {
		_ = runtime.RenderHelp(ctx, model.HelpEnvelope{
			Command:      "dlexa dpd",
			Summary:      "Consulta una entrada concreta del Diccionario panhispánico de dudas, abrí un fragmento exacto o pedí un excerpto útil dentro del artículo.",
			Syntax:       syntaxDPD,
			Capabilities: []string{"Consultar una entrada puntual del DPD para dudas ortográficas, gramaticales o léxico-semánticas.", "Ir directo a un fragmento exacto con `#fragmento` cuando ya tenés un target intraartículo.", "Pedir un excerpto puntual con `--excerpt` cuando necesitás la subsección más útil de un artículo."},
			InputHints:   []string{"Recibe el término de entrada o una forma muy cercana.", "Para deep links usá `termino#fragmento`; no pegues la URL completa del DPD.", "`--excerpt` acepta exactamente un valor de texto libre.", "Si todavía estás explorando la superficie correcta, `dlexa search <consulta>` te ayuda a descubrirla."},
			Examples:     []string{"dlexa dpd basto", "dlexa dpd llamada de nota#S138516001942700104", "dlexa dpd coma --excerpt relativo"},
			AgentNotes:   []string{"La consulta se interpreta como término de entrada, no como instrucción conversacional larga.", "Si el término exacto cambia de forma o deriva en otra ruta, usá `search` para descubrir la superficie correcta.", "Usá `#fragmento` para navegación exacta y `--excerpt` para recuperar una subsección útil; no mezcles ambos formatos con URLs completas."},
			NextSteps:    []string{"Si querés descubrir variantes o superficies relacionadas, seguí con `dlexa search <consulta>`."},
		})
	})
	cmd.Flags().StringArrayVar(&excerpt, "excerpt", nil, "Recupera un excerpto útil dentro de la entrada DPD.")
	cmd.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return runtime.HandleSyntaxError(ctx, err, syntaxDPD)
	})
	cmd.Args = func(_ *cobra.Command, args []string) error {
		if len(args) == 0 {
			return runtime.HandleSyntaxError(ctx, fmt.Errorf("dpd command requires a query"), syntaxDPD)
		}
		if len(excerpt) > 1 {
			return runtime.HandleSyntaxError(ctx, fmt.Errorf("`--excerpt` acepta exactamente un valor"), syntaxDPD)
		}
		if len(excerpt) == 1 && strings.TrimSpace(excerpt[0]) == "" {
			return runtime.HandleSyntaxError(ctx, fmt.Errorf("`--excerpt` requiere un texto no vacío"), syntaxDPD)
		}
		query := strings.TrimSpace(strings.Join(args, " "))
		if isURLLikeQuery(query) {
			return runtime.HandleSyntaxError(ctx, fmt.Errorf("no pegues la URL completa del DPD; usá `dlexa dpd llamada de nota#S138516001942700104` como formato canónico"), syntaxDPD)
		}
		return nil
	}
	return cmd
}

func buildDPDRequest(args []string, excerpt []string, format string, noCache bool) modules.Request {
	rawQuery := strings.TrimSpace(strings.Join(args, " "))
	req := modules.Request{
		Query:   rawQuery,
		Format:  format,
		NoCache: noCache,
		Args:    append([]string(nil), args...),
		ArticleTarget: model.ArticleTarget{
			Kind: model.ArticleTargetKindFullArticle,
		},
	}
	if len(excerpt) == 1 {
		req.ArticleTarget = model.ArticleTarget{Kind: model.ArticleTargetKindExcerpt, ExcerptQuery: strings.TrimSpace(excerpt[0])}
		return req
	}
	lemma, fragment, ok := splitArticleFragment(rawQuery)
	if ok {
		req.Query = lemma
		req.ArticleTarget = model.ArticleTarget{Kind: model.ArticleTargetKindDeepLink, Fragment: fragment}
	}
	return req
}

func splitArticleFragment(raw string) (lemma string, fragment string, ok bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", "", false
	}
	parts := strings.SplitN(trimmed, "#", 2)
	if len(parts) != 2 {
		return "", "", false
	}
	lemma = strings.TrimSpace(parts[0])
	fragment = strings.TrimSpace(parts[1])
	if lemma == "" || fragment == "" {
		return "", "", false
	}
	return lemma, fragment, true
}

func isURLLikeQuery(raw string) bool {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return false
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return false
	}
	return parsed.Scheme != "" && parsed.Host != ""
}

func newDPDSearchCommand(ctx context.Context, runtime runtimeRunner, format *string, noCache *bool) *cobra.Command {
	cmd := &cobra.Command{
		Use:           "search <termino-de-busqueda>",
		Short:         "Busca términos del índice específico del DPD.",
		SilenceErrors: true,
		SilenceUsage:  true,
		Args:          cobra.MinimumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return runtime.RunModule(ctx, commandSearch, modules.Request{
				Query:   strings.TrimSpace(strings.Join(args, " ")),
				Format:  strings.TrimSpace(*format),
				NoCache: *noCache,
				Args:    append([]string(nil), args...),
				Sources: []string{"dpd"},
			})
		},
	}
	cmd.SetHelpFunc(func(*cobra.Command, []string) {
		_ = runtime.RenderHelp(ctx, model.HelpEnvelope{
			Command:      "dlexa dpd search",
			Summary:      "Busca en el índice específico del DPD cuando querés discovery acotado al propio DPD.",
			Syntax:       syntaxDPDSearch,
			Capabilities: []string{"Explorar coincidencias del índice DPD.", "Descubrir candidatos dentro del DPD antes de abrir una entrada final."},
			InputHints:   []string{"Recibe un término o fragmento para buscar coincidencias en el índice DPD.", "Mantiene el contrato de `search`, pero limitado al proveedor DPD."},
			Examples:     []string{"dlexa dpd search Abu Dhabi", "dlexa dpd search solo"},
			AgentNotes:   []string{"La salida puede incluir sugerencias ejecutables o guía para el siguiente paso.", "Si ya conocés el término exacto, podés ir directo a `dlexa dpd <termino>`."},
			NextSteps:    []string{"Si querés federación entre buscadores, seguí con `dlexa search <consulta>`.", "Si un candidato ya te da la entrada exacta, seguí con `dlexa dpd <termino>`."},
		})
	})
	cmd.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return runtime.HandleSyntaxError(ctx, err, syntaxDPDSearch)
	})
	cmd.Args = func(_ *cobra.Command, args []string) error {
		if len(args) == 0 {
			return runtime.HandleSyntaxError(ctx, fmt.Errorf("dpd search command requires a query"), syntaxDPDSearch)
		}
		return nil
	}
	return cmd
}

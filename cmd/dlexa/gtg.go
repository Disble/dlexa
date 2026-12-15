package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/Disble/dlexa/internal/model"
	"github.com/Disble/dlexa/internal/modules"
	"github.com/spf13/cobra"
)

func newGTGCommand(ctx context.Context, runtime runtimeRunner, format *string, noCache *bool) *cobra.Command {
	cmd := &cobra.Command{
		Use:           commandGTG + " <termino>",
		Short:         "Consulta un término del Glosario de términos gramaticales.",
		SilenceErrors: true,
		SilenceUsage:  true,
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) == 0 {
				return runtime.HandleSyntaxError(ctx, fmt.Errorf("gtg command requires a grammatical term"), syntaxGTG)
			}
			return nil
		},
		RunE: func(_ *cobra.Command, args []string) error {
			if len(args) == 0 {
				return nil // Args already reported the missing term.
			}
			return runtime.RunModule(ctx, commandGTG, modules.Request{Query: strings.TrimSpace(strings.Join(args, " ")), Format: strings.TrimSpace(*format), NoCache: *noCache, Args: append([]string(nil), args...), Sources: []string{commandGTG}})
		},
	}
	cmd.SetHelpFunc(func(*cobra.Command, []string) {
		_ = runtime.RenderHelp(ctx, model.HelpEnvelope{
			Command:      helpCommandGTG,
			Summary:      "Abre la entrada de un término en el Glosario de términos gramaticales (GTG) de la RAE y la ASALE.",
			Syntax:       syntaxGTG,
			Capabilities: []string{"Definir un concepto gramatical con sus ejemplos, sinónimos, términos relacionados y referencias.", "Saltar a otras entradas: cada referencia interna ya viene como `dlexa gtg <termino>`."},
			InputHints:   []string{"Recibe el término con sus tildes; los espacios y los guiones son equivalentes.", "Para un término aproximado, `dlexa search --source gtg <consulta>` descubre la entrada."},
			Examples:     []string{"dlexa gtg adverbio", "dlexa gtg complemento directo", "dlexa gtg función-sintáctica"},
			AgentNotes:   []string{"El GTG explica terminología gramatical; las dudas de uso se resuelven en `dlexa dpd` o `dlexa search`.", "En los ejemplos, el subrayado (`<u>`) marca la palabra que ilustra el concepto; la negrita, un término definido dentro de la entrada."},
			NextSteps:    []string{"Si el término tiene varias entradas numeradas, la respuesta lista el comando de cada una (`dlexa gtg tema` → `dlexa gtg tema1`…).", "Si la entrada no aparece, el siguiente paso es `dlexa search <consulta>`."},
		})
	})
	cmd.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return runtime.HandleSyntaxError(ctx, err, syntaxGTG)
	})
	return cmd
}

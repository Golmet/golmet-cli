// Package cli define os comandos cobra do golmet. Comandos são THIN —
// toda a lógica vive em internal/core.
package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/Golmet/golmet-cli/internal/core"
	"github.com/Golmet/golmet-cli/internal/core/methodology"
	"github.com/Golmet/golmet-cli/internal/core/scan"
	"github.com/Golmet/golmet-cli/internal/i18n"
	"github.com/spf13/cobra"
)

// exitError carrega o código de saída até o main (0 ok, 1 violações
// hard, 2 erro de uso/config).
type exitError int

func (e exitError) Error() string { return fmt.Sprintf("exit code %d", int(e)) }

// ExitCodeOf extrai o código de saída de um error do CLI.
func ExitCodeOf(err error) (int, bool) {
	var e exitError
	if errors.As(err, &e) {
		return int(e), true
	}
	return 0, false
}

// newRootCmd monta a árvore de comandos (exposta para os testes do CLI).
func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:     "golmet",
		Short:   "The stone guardian of your product's documented truth",
		Long:    i18n.T("cli.root.long"),
		Version: Version, // binVersion — ldflags no release; "dev" no build local
		CompletionOptions: cobra.CompletionOptions{
			DisableDefaultCmd: true,
		},
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	// --locale: locale de saída (vazio = auto — a cadeia de resolução do
	// package i18n cobre env/OS). A aplicação ANTES da construção da árvore
	// (Execute → applyLocaleFlag) é o que faz Short/Long/flags resolverem no
	// locale escolhido; a flag declarada aqui é a superfície de help/UX.
	root.PersistentFlags().String("locale", "", i18n.T("cli.root.flag_locale"))
	root.AddCommand(
		newValidateCmd(),
		newInitCmd(),
		newAdoptCmd(),
		newStatusCmd(),
		newDoctorCmd(),
		newLintCmd(),
		newInstallCmd(),
		newUpdateCmd(),
		newUpgradeCmd(),
		newPackCmd(),
		newToolsCmd(),
		newMcpCmd(),
		newIndexCmd(),
		newNextCmd(),
		newEvalCmd(),
		newGraphCmd(),
		newDBCmd(),
		newI18nCmd(),
		newTemplateCmd(),
		newUninstallCmd(),
	)
	return root
}

// Execute roda o comando raiz. O --locale é aplicado ANTES da construção
// da árvore: Short/Long/help resolvem via i18n.T na construção — depois do
// parse seria tarde (o help de --help imprime sem RunE).
func Execute() error {
	applyLocaleFlag(os.Args[1:])
	return newRootCmd().Execute()
}

// applyLocaleFlag — scan manual dos args pelo --locale (cobra só parseia
// depois da árvore existir). Valor presente → SetLocale explícito (a cadeia
// env/OS do package i18n cobre o default auto); vazio = auto. Cobre as duas
// formas (--locale en e --locale=en); sem valor a flag é erro do cobra.
func applyLocaleFlag(args []string) {
	for i, a := range args {
		var v string
		switch {
		case a == "--locale" && i+1 < len(args):
			v = args[i+1]
		case strings.HasPrefix(a, "--locale="):
			v = strings.TrimPrefix(a, "--locale=")
		default:
			continue
		}
		if strings.TrimSpace(v) != "" {
			i18n.SetLocale(v)
		}
		return
	}
}

// newValidateCmd — golmet validate [workspace] [--json] [--tolerant] [--strict] [--fix]
func newValidateCmd() *cobra.Command {
	var jsonOut, tolerant, strict, fix bool
	cmd := &cobra.Command{
		Use:   "validate [workspace]",
		Short: i18n.T("cli.validate.short"),
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if tolerant && strict && cmd.Flags().Changed("strict") {
				fmt.Fprintln(cmd.ErrOrStderr(), i18n.T("cli.err.exclusive_tolerant_strict"))
				return exitError(2)
			}
			ws := "."
			if len(args) == 1 {
				ws = args[0]
			}
			if fix {
				// --fix também renomeia a chave legada `format:` para
				// `methodology:` (só essa linha) antes de validar.
				if changed, merr := methodology.MigrateFile(filepath.Join(ws, "golmet.yaml")); merr == nil && changed {
					fmt.Fprintln(cmd.OutOrStdout(), i18n.T("cli.validate.methodology_key_migrated"))
				}
			}
			res, err := scan.Run(ws, scan.Options{Tolerant: tolerant, WriteIndex: true, ForceIndex: fix})
			if err != nil {
				fmt.Fprintln(cmd.ErrOrStderr(), "golmet: "+err.Error())
				return exitError(2)
			}
			out := cmd.OutOrStdout()
			if jsonOut {
				items := append(append([]core.GolmetError{}, res.Errors...), res.Warnings...)
				enc := newJSONEncoder(out)
				if err := enc.Encode(items); err != nil {
					fmt.Fprintln(cmd.ErrOrStderr(), i18n.T("cli.err.json_encode", err.Error()))
					return exitError(2)
				}
			} else {
				printHuman(out, res)
				if res.IndexWritten {
					fmt.Fprintln(out, i18n.T("cli.validate.index_updated"))
				}
			}
			if len(res.Errors) > 0 {
				return exitError(1)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&jsonOut, "json", false, i18n.T("cli.validate.flag_json"))
	cmd.Flags().BoolVar(&tolerant, "tolerant", false, i18n.T("cli.validate.flag_tolerant"))
	cmd.Flags().BoolVar(&strict, "strict", true, i18n.T("cli.validate.flag_strict"))
	cmd.Flags().BoolVar(&fix, "fix", false, i18n.T("cli.validate.flag_fix"))
	return cmd
}

func printHuman(w io.Writer, res *scan.Result) {
	ctx := res.Context
	if ctx == "" {
		ctx = scan.ContextWorkspace
	}
	fmt.Fprintf(w, i18n.T("cli.human.context_fmt"), ctx)
	for _, e := range res.Errors {
		printFinding(w, e, "")
	}
	for _, wn := range res.Warnings {
		printFinding(w, wn, i18n.T("cli.human.warn_prefix"))
	}
	if ctx == scan.ContextContainer && res.Container != nil {
		if len(res.Errors) == 0 && len(res.Warnings) == 0 {
			fmt.Fprintln(w, i18n.T("cli.human.container_ok"))
		}
		fmt.Fprintln(w, res.Container.Summary())
		return
	}
	if len(res.Errors) == 0 && len(res.Warnings) == 0 {
		fmt.Fprintln(w, i18n.T("cli.human.workspace_ok"))
	}
	fmt.Fprintf(w, i18n.T("cli.human.summary_fmt"),
		len(res.Errors), len(res.Warnings), res.Files,
		res.Counts["rn"], res.Counts["pend"], res.Counts["cr"], res.Counts["adr"],
		res.Counts["cand"], res.Counts["feature"], res.Counts["task"], res.Counts["spec"])
}

func printFinding(w io.Writer, e core.GolmetError, prefix string) {
	loc := e.File
	if e.Line > 0 {
		loc += ":" + itoa(e.Line)
	}
	id := ""
	if e.ID != "" {
		id = " " + e.ID
	}
	fmt.Fprintf(w, "%s[%s] %s%s [%s] %s\n", prefix, loc, e.Entity, id, e.Rule, e.Message)
	if e.Fix != "" {
		fmt.Fprintf(w, "  fix: %s\n", e.Fix)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

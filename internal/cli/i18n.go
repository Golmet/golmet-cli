// `golmet i18n` — wiring cobra do engine i18n (lint/status/diff/scaffold).
// Comando THIN: toda a lógica vive em internal/i18n; aqui só resolvo o
// diretório de locales (flag --dir > env GOLMET_EXTRA_LOCALES_DIR/
// GOLMET_LOCALES_DIR > i18n/cli dos packs instalados nos engines) e mapeio
// os códigos de saída (0 ok / 1 findings / 2 uso).
package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Golmet/golmet-cli/internal/core/install"
	"github.com/Golmet/golmet-cli/internal/i18n"
	"github.com/spf13/cobra"
)

func newI18nCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "i18n",
		Short: i18n.T("i18n.short"),
		Long:  i18n.T("i18n.long"),
	}
	cmd.AddCommand(newI18nLintCmd(), newI18nStatusCmd(), newI18nDiffCmd(), newI18nScaffoldCmd(), newI18nConfigCmd())
	return cmd
}

// resolveI18nDir — o diretório de locales padrão: flag --dir explícita >
// env GOLMET_EXTRA_LOCALES_DIR (alias GOLMET_LOCALES_DIR) > o primeiro
// i18n/cli existente nos packs instalados na config dos engines
// (descoberta por glob — sem nome de org hardcoded). "" = não resolvido.
func resolveI18nDir(flagDir string) string {
	if strings.TrimSpace(flagDir) != "" {
		return flagDir
	}
	for _, k := range []string{i18n.EnvExtraLocalesDir, i18n.EnvLocalesDir} {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	for _, engine := range install.Engines() {
		root, ok := install.EngineConfigRootFor(home, engine)
		if !ok {
			continue
		}
		matches, _ := filepath.Glob(filepath.Join(root, "packs", "*", "i18n", "cli"))
		for _, m := range matches {
			if fi, serr := os.Stat(m); serr == nil && fi.IsDir() {
				return m
			}
		}
	}
	return ""
}

// newI18nLintCmd — golmet i18n lint [--locale <lc>] [--dir <path>] [--json]
// Exit 0 sem erros / 1 com findings-error / 2 uso. Warnings são
// consultivos (marcadores ambíguos etc.) e não travam o gate.
func newI18nLintCmd() *cobra.Command {
	var jsonOut bool
	var locale, dir string
	cmd := &cobra.Command{
		Use:   "lint",
		Short: i18n.T("i18n.lint.short"),
		Long:  i18n.T("i18n.lint.long"),
		RunE: func(cmd *cobra.Command, args []string) error {
			dir = resolveI18nDir(dir)
			rep, err := i18n.RunLint(i18n.LintOptions{Dir: dir, Locale: locale})
			if err != nil {
				fmt.Fprintln(cmd.ErrOrStderr(), "golmet: "+err.Error())
				return exitError(2)
			}
			out := cmd.OutOrStdout()
			if jsonOut {
				if encErr := newJSONEncoder(out).Encode(rep); encErr != nil {
					fmt.Fprintln(cmd.ErrOrStderr(), i18n.T("cli.err.json_encode", encErr.Error()))
					return exitError(2)
				}
			} else {
				fmt.Fprint(out, rep.Human())
			}
			if rep.Errors > 0 {
				return exitError(1)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&locale, "locale", "", i18n.T("i18n.lint.flag_locale"))
	cmd.Flags().StringVar(&dir, "dir", "", i18n.T("i18n.lint.flag_dir"))
	cmd.Flags().BoolVar(&jsonOut, "json", false, i18n.T("i18n.lint.flag_json"))
	return cmd
}

// newI18nStatusCmd — golmet i18n status [locale] [--dir <path>] [--json]
func newI18nStatusCmd() *cobra.Command {
	var jsonOut bool
	var dir string
	cmd := &cobra.Command{
		Use:   "status [locale]",
		Short: i18n.T("i18n.status.short"),
		Long:  i18n.T("i18n.status.long"),
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			locale := ""
			if len(args) == 1 {
				locale = args[0]
			}
			dir = resolveI18nDir(dir)
			rep, err := i18n.RunStatus(dir, locale)
			if err != nil {
				fmt.Fprintln(cmd.ErrOrStderr(), "golmet: "+err.Error())
				return exitError(2)
			}
			out := cmd.OutOrStdout()
			if jsonOut {
				if encErr := newJSONEncoder(out).Encode(rep); encErr != nil {
					fmt.Fprintln(cmd.ErrOrStderr(), i18n.T("cli.err.json_encode", encErr.Error()))
					return exitError(2)
				}
			} else {
				fmt.Fprint(out, rep.Human())
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&dir, "dir", "", i18n.T("i18n.status.flag_dir"))
	cmd.Flags().BoolVar(&jsonOut, "json", false, i18n.T("i18n.status.flag_json"))
	return cmd
}

// newI18nDiffCmd — golmet i18n diff <locale> [--dir <path>] [--json]
func newI18nDiffCmd() *cobra.Command {
	var jsonOut bool
	var dir string
	cmd := &cobra.Command{
		Use:   "diff <locale>",
		Short: i18n.T("i18n.diff.short"),
		Long:  i18n.T("i18n.diff.long"),
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			dir = resolveI18nDir(dir)
			rep, err := i18n.RunDiff(dir, args[0])
			if err != nil {
				fmt.Fprintln(cmd.ErrOrStderr(), "golmet: "+err.Error())
				return exitError(2)
			}
			out := cmd.OutOrStdout()
			if jsonOut {
				if encErr := newJSONEncoder(out).Encode(rep); encErr != nil {
					fmt.Fprintln(cmd.ErrOrStderr(), i18n.T("cli.err.json_encode", encErr.Error()))
					return exitError(2)
				}
			} else {
				fmt.Fprint(out, rep.Human())
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&dir, "dir", "", i18n.T("i18n.diff.flag_dir"))
	cmd.Flags().BoolVar(&jsonOut, "json", false, i18n.T("i18n.diff.flag_json"))
	return cmd
}

// newI18nScaffoldCmd — golmet i18n scaffold <locale> [--dir <path>]
// [--force-confirm]. Recusa sobrescrever sem confirm (exit 2).
func newI18nScaffoldCmd() *cobra.Command {
	var dir string
	var force bool
	cmd := &cobra.Command{
		Use:   "scaffold <locale>",
		Short: i18n.T("i18n.scaffold.short"),
		Long:  i18n.T("i18n.scaffold.long"),
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			dir = resolveI18nDir(dir)
			rep, err := i18n.Scaffold(i18n.ScaffoldOptions{
				Dir:         dir,
				Locale:      args[0],
				Force:       force,
				CoreVersion: Version,
			})
			if err != nil {
				fmt.Fprintln(cmd.ErrOrStderr(), "golmet: "+err.Error())
				return exitError(2)
			}
			fmt.Fprint(cmd.OutOrStdout(), rep.Human())
			return nil
		},
	}
	cmd.Flags().StringVar(&dir, "dir", "", i18n.T("i18n.scaffold.flag_dir"))
	cmd.Flags().BoolVar(&force, "force-confirm", false, i18n.T("i18n.scaffold.flag_confirm"))
	return cmd
}

// newI18nConfigCmd — golmet i18n config [--locale <lc>] [--artifact-locale <lc>]
// [--source <dir>] [--clear] [--confirm]. Grava a seção i18n do golmet.yaml
// mais próximo do CWD (walk-up: produto se existir, senão container —
// DESIGN-GO-I18N-CONFIG §5) VALIDANDO antes: locale sem catálogo disponível
// é recusado com remediação (D3 na escrita). Recusas = exit 2 (uso/config);
// sucesso = exit 0. A âncora do walk-up é o CWD do operador (Dir vazio —
// o sticky do engine captura o CWD do processo, que não chdir).
func newI18nConfigCmd() *cobra.Command {
	var locale, artifact, source string
	var clear, confirm bool
	cmd := &cobra.Command{
		Use:   "config",
		Short: i18n.T("i18n.config.short"),
		Long:  i18n.T("i18n.config.long"),
		RunE: func(cmd *cobra.Command, args []string) error {
			rep, err := i18n.Config(i18n.ConfigOptions{
				Dir:            "", // CWD do operador — âncora de escrita
				Locale:         locale,
				ArtifactLocale: artifact,
				Source:         source,
				Clear:          clear,
				Confirm:        confirm,
				LocalesDir:     resolveI18nDir(""), // env > packs (mesma cadeia dos irmãos)
			})
			if err != nil {
				fmt.Fprintln(cmd.ErrOrStderr(), "golmet: "+err.Error())
				return exitError(2)
			}
			fmt.Fprint(cmd.OutOrStdout(), rep.Human())
			return nil
		},
	}
	cmd.Flags().StringVar(&locale, "locale", "", i18n.T("i18n.config.flag_locale"))
	cmd.Flags().StringVar(&artifact, "artifact-locale", "", i18n.T("i18n.config.flag_artifact"))
	cmd.Flags().StringVar(&source, "source", "", i18n.T("i18n.config.flag_source"))
	cmd.Flags().BoolVar(&clear, "clear", false, i18n.T("i18n.config.flag_clear"))
	cmd.Flags().BoolVar(&confirm, "confirm", false, i18n.T("i18n.config.flag_confirm"))
	return cmd
}

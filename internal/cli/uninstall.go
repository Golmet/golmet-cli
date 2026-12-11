package cli

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/Golmet/golmet-cli/internal/core/uninstall"
	"github.com/Golmet/golmet-cli/internal/i18n"
	"github.com/spf13/cobra"
)

// newUninstallCmd — golmet uninstall: remoção completa da estrutura global
// do Golmet na máquina com seleção por camadas. Tudo vem SELECIONADO por
// padrão MENOS o PACK — e o pack apaga APENAS o working copy local: o
// repositório remoto (ex.: github.com/<org>/<pack-repo>) NÃO é
// tocado — delete-o manualmente no GitHub se quiser remover de vez.
func newUninstallCmd() *cobra.Command {
	var only, home, workspace, engine string
	var dryRun, jsonOut, yes bool
	cmd := &cobra.Command{
		Use:   "uninstall",
		Short: i18n.T("cli.uninstall.short"),
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmd.OutOrStdout()
			plan, err := uninstall.Discover(uninstall.Options{
				EngineID: engine, Home: home,
			})
			if err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "golmet: %s\n", err.Error())
				return exitError(2)
			}
			if dryRun {
				// dry-run: só o plano — apaga nada (a descoberta é read-only)
				fmt.Fprint(out, plan.Human())
				return nil
			}

			// seleção
			var selected []string
			if only != "" {
				if !yes {
					fmt.Fprintln(cmd.ErrOrStderr(), i18n.T("cli.uninstall.only_requires_yes"))
					return exitError(2)
				}
				for _, part := range strings.Split(only, ",") {
					p := strings.TrimSpace(part)
					if p == "" {
						continue
					}
					if !slices.Contains(uninstall.ValidLayerIDs(), p) {
						fmt.Fprintf(cmd.ErrOrStderr(), i18n.T("cli.uninstall.layer_missing")+"\n",
							p, strings.Join(uninstall.ValidLayerIDs(), ", "))
						return exitError(2)
					}
					if !slices.Contains(selected, p) {
						selected = append(selected, p)
					}
				}
			} else {
				sel, err := uninstallWizardSelect(out, plan)
				if err != nil {
					if errors.Is(err, errWizardCancelled) {
						fmt.Fprintln(out, i18n.T("cli.uninstall.cancelled"))
						return nil
					}
					fmt.Fprintln(cmd.ErrOrStderr(), "golmet: "+err.Error())
					return exitError(2)
				}
				selected = sel
				// confirmação final (com aviso do pack, se presente)
				if !confirmUninstall(out, plan, selected) {
					fmt.Fprintln(out, i18n.T("cli.uninstall.cancelled"))
					return nil
				}
			}

			rep, err := uninstall.Run(plan, selected)
			if err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "golmet: %s\n", err.Error())
				return exitError(2)
			}
			if jsonOut {
				if encErr := newJSONEncoder(out).Encode(rep); encErr != nil {
					fmt.Fprintf(cmd.ErrOrStderr(), i18n.T("cli.err.json_encode")+"\n", encErr.Error())
				}
				return nil
			}
			fmt.Fprint(out, rep.Human())
			return nil
		},
	}
	cmd.Flags().StringVar(&engine, "engine", "opencode", i18n.T("cli.uninstall.flag_engine"))
	cmd.Flags().StringVar(&home, "home", "", i18n.T("cli.uninstall.flag_home"))
	cmd.Flags().StringVar(&workspace, "workspace", ".", i18n.T("cli.uninstall.flag_workspace"))
	cmd.Flags().StringVar(&only, "only", "", i18n.T("cli.uninstall.flag_only"))
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, i18n.T("cli.uninstall.flag_dry_run"))
	cmd.Flags().BoolVar(&jsonOut, "json", false, i18n.T("cli.uninstall.flag_json"))
	cmd.Flags().BoolVar(&yes, "yes", false, i18n.T("cli.uninstall.flag_yes"))
	return cmd
}

// uninstallWizardSelect — seleção numerada (padrão pickMCPs do install):
// todas as camadas com contagem real; seleção default = tudo MENOS packs
// (o pack vem DESELECIONADO e com o aviso do repo remoto).
func uninstallWizardSelect(out interface{ Write([]byte) (int, error) }, plan *uninstall.Plan) ([]string, error) {
	fmt.Fprintf(out, i18n.T("cli.uninstall.wizard_header"), plan.ConfigRoot)
	var catalog []uninstall.Layer
	for _, l := range plan.Layers {
		catalog = append(catalog, l)
		mark := "[ ]"
		if l.Default {
			mark = "[x]"
		}
		fmt.Fprintf(out, i18n.T("cli.uninstall.wizard_layer"), mark, len(catalog), l.Label, l.Count, l.Hint)
		if l.ID == "packs" {
			fmt.Fprint(out, i18n.T("cli.uninstall.wizard_pack_warn_1"))
			fmt.Fprint(out, i18n.T("cli.uninstall.wizard_pack_warn_2"))
		}
	}
	defaultList := uninstall.SelectedDefaults()
	fmt.Fprintf(out, i18n.T("cli.uninstall.wizard_layers_prompt"), strings.Join(defaultList, ", "))

	reader := bufio.NewReader(os.Stdin)
	answer, cancelled, serr := readWizardLine(reader, isTTY(),
		i18n.T("cli.uninstall.wizard_script_fix"))
	if cancelled {
		return nil, errWizardCancelled
	}
	if serr != nil {
		return nil, serr
	}
	var selected []string
	if answer == "" {
		selected = defaultList
	} else {
		for _, part := range strings.Split(answer, ",") {
			p := strings.TrimSpace(part)
			n := 0
			for _, ch := range p {
				if ch < '0' || ch > '9' {
					n = -1
					break
				}
				n = n*10 + int(ch-'0')
			}
			if n >= 1 && n <= len(catalog) {
				id := catalog[n-1].ID
				if !slices.Contains(selected, id) {
					selected = append(selected, id)
				}
			}
		}
		if len(selected) == 0 {
			fmt.Fprint(out, i18n.T("cli.uninstall.no_valid_layer"))
		}
	}
	return selected, nil
}

// confirmUninstall — confirmação final: resumo por camada + aviso do pack +
// "confirma a remoção?" (s/N). false = cancela sem apagar nada.
func confirmUninstall(out interface{ Write([]byte) (int, error) }, plan *uninstall.Plan, selected []string) bool {
	total := 0
	fmt.Fprint(out, i18n.T("cli.uninstall.confirm_will_remove"))
	for _, l := range plan.Layers {
		if !slices.Contains(selected, l.ID) {
			continue
		}
		total += l.Count
		fmt.Fprintf(out, i18n.T("cli.uninstall.confirm_layer"), l.Label, l.Count)
		if l.ID == "packs" {
			fmt.Fprint(out, i18n.T("cli.uninstall.confirm_pack_warn_1"))
			fmt.Fprint(out, i18n.T("cli.uninstall.confirm_pack_warn_2"))
			fmt.Fprint(out, i18n.T("cli.uninstall.confirm_pack_warn_3"))
		}
	}
	fmt.Fprint(out, i18n.TPlural("cli.uninstall.confirm_total", total))
	// o frame ◆ isolado do resumo (o padrão visual do install — M28):
	// a remoção é DESTRUTIVA — o default permanece NÃO (ENTER NÃO confirma)
	fmt.Fprintf(out, "%s%s%s %s%s%s\n\n",
		wizardANSI("\x1b[1m"), i18n.T("cli.uninstall.confirm_frame"), wizardANSI("\x1b[0m"),
		wizardANSI("\x1b[90m"), i18n.T("cli.uninstall.confirm_hint"), wizardANSI("\x1b[0m"))
	answer, cancelled, serr := readWizardLine(bufio.NewReader(os.Stdin), isTTY(),
		i18n.T("cli.uninstall.wizard_script_fix"))
	if cancelled || serr != nil {
		// cancelado (ESC/CTRL+C) ou stdin fechado — nada é removido
		return false
	}
	// DUAL-PATTERN: aceita s/sim (pt) e y/yes (en) — input do usuário, não prompt
	answer = strings.ToLower(answer)
	return answer == "s" || answer == "sim" || answer == "y" || answer == "yes"
}

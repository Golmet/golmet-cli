package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Golmet/golmet-cli/internal/core/content"
	coreinstall "github.com/Golmet/golmet-cli/internal/core/install"
	"github.com/Golmet/golmet-cli/internal/core/update"
	"github.com/Golmet/golmet-cli/internal/i18n"
	"github.com/spf13/cobra"
)

// newUpdateCmd — golmet update [workspace] [--check] [--json]
// Instala o subset minimum de skills na zona .golmet/ (DR-008) ou
// compara embutido vs instalado com --check (consulta, sem escrita).
func newUpdateCmd() *cobra.Command {
	var check, jsonOut, full, force bool
	var engineID, workspace string
	cmd := &cobra.Command{
		Use:   "update [workspace]",
		Short: i18n.T("cli.update.short"),
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmd.OutOrStdout()
			if full {
				if check {
					return fmt.Errorf(i18n.T("cli.update.check_full_unsupported"), engineID)
				}
				if engineID == "" {
					return errors.New(i18n.T("cli.update.full_needs_engine"))
				}
				home, err := os.UserHomeDir()
				if err != nil {
					return err
				}
				// fail-closed: o perfil completo exige engine com skills
				// nativas — sem degradação silenciosa para a zona do workspace
				if !coreinstall.EngineSupportsCompleto(engineID, home) {
					return installExit(cmd, fmt.Errorf(i18n.T("cli.update.full_needs_native_skills"),
						strings.Join(coreinstall.CompatibleEngineIDs(home), ", "), engineID))
				}
				ws := workspace
				if ws == "" {
					ws = "."
				}
				var rep *content.MaterializeReport
				// a zona (FullPlacement) é comportamento interno do
				// pipeline — via CLI o destino é sempre o config nativo
				rep, _, err = coreinstall.MaterializeFull(home, engineID, ws, force)
				if err != nil {
					fmt.Fprintln(cmd.ErrOrStderr(), "golmet:", err)
					return exitError(2)
				}
				if jsonOut {
					return encodeJSON(cmd, rep)
				}
				fmt.Fprintf(out, i18n.T("cli.update.full_done"), engineID, len(rep.Written), len(rep.Conflicts))
				for _, p := range rep.Conflicts {
					fmt.Fprintf(out, i18n.T("cli.update.full_conflict"), p)
				}
				return nil
			}
			ws := "."
			if len(args) == 1 {
				ws = args[0]
			}
			if check {
				rep, err := update.Check(ws)
				if err != nil {
					fmt.Fprintln(cmd.ErrOrStderr(), "golmet: "+err.Error())
					return exitError(2)
				}
				if jsonOut {
					return encodeJSON(cmd, rep)
				}
				printUpdateCheck(out, rep)
				return nil
			}
			rep, err := update.Install(ws)
			if err != nil {
				fmt.Fprintln(cmd.ErrOrStderr(), "golmet: "+err.Error())
				return exitError(2)
			}
			if jsonOut {
				return encodeJSON(cmd, rep)
			}
			fmt.Fprintf(out, i18n.T("cli.update.installed"),
				rep.KitVersion, rep.Installed, rep.Workspace)
			for _, p := range rep.Preserved {
				fmt.Fprintf(out, i18n.T("cli.update.preserved"), p)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&check, "check", false, i18n.T("cli.update.flag_check"))
	cmd.Flags().BoolVar(&jsonOut, "json", false, i18n.T("cli.update.flag_json"))
	cmd.Flags().BoolVar(&full, "full", false, i18n.T("cli.update.flag_full"))
	cmd.Flags().StringVar(&engineID, "engine", "", i18n.T("cli.update.flag_engine"))
	cmd.Flags().StringVar(&workspace, "workspace", "", i18n.T("cli.update.flag_workspace"))
	cmd.Flags().BoolVar(&force, "force", false, i18n.T("cli.update.flag_force"))
	return cmd
}

func printUpdateCheck(w io.Writer, rep *update.CheckReport) {
	fmt.Fprintf(w, i18n.T("cli.update.check_embedded"), rep.KitVersion)
	if rep.NotInstalled {
		fmt.Fprint(w, i18n.T("cli.update.check_not_installed"))
		return
	}
	fmt.Fprintf(w, i18n.T("cli.update.check_installed"), rep.InstalledVersion, rep.InstalledAt)
	drift := false
	report := func(label string, xs []string) {
		if len(xs) > 0 {
			drift = true
			fmt.Fprintf(w, "  %s: %s\n", label, strings.Join(xs, ", "))
		}
	}
	report(i18n.T("cli.update.check_missing"), rep.Faltantes)
	report(i18n.T("cli.update.check_extras"), rep.Extras)
	report(i18n.T("cli.update.check_modified"), rep.Modificados)
	if drift {
		fmt.Fprint(w, i18n.T("cli.update.check_fix"))
	} else {
		fmt.Fprint(w, i18n.T("cli.update.check_conform"))
	}
}

func encodeJSON(cmd *cobra.Command, v any) error {
	if err := newJSONEncoder(cmd.OutOrStdout()).Encode(v); err != nil {
		fmt.Fprintln(cmd.ErrOrStderr(), i18n.T("cli.err.json_encode", err.Error()))
		return exitError(2)
	}
	return nil
}

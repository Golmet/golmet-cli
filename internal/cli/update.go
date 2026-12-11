package cli

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/Golmet/golmet-cli/internal/core/content"
	coreinstall "github.com/Golmet/golmet-cli/internal/core/install"
	"github.com/Golmet/golmet-cli/internal/core/update"
	"github.com/Golmet/golmet-cli/internal/i18n"
	"github.com/spf13/cobra"
)

// newUpdateCmd — golmet update [workspace] [--check] [--json] [--base]
// Instala o subset minimum (BASE) de skills na zona .golmet/ (DR-008) ou
// compara embutido vs instalado com --check (consulta, sem escrita).
// FULL-aware: com perfil completo ativo num engine com skills nativas,
// o subset BASE é SKIPADO (redundante) — --base força a instalação
// (coexistência/herança em org-repo). A decisão de skip vive AQUI na
// camada CLI: update.Install/update.Check mantêm assinatura (e o MCP
// gm_update é FULL-only — não passa por este caminho).
func newUpdateCmd() *cobra.Command {
	var check, jsonOut, full, force, base bool
	var engineID, workspace string
	cmd := &cobra.Command{
		Use:   "update [workspace]",
		Short: i18n.T("cli.update.short"),
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmd.OutOrStdout()
			if base && full {
				fmt.Fprintln(cmd.ErrOrStderr(), "golmet: --base e --full são mutuamente exclusivas — --base força o subset BASE; --full materializa o perfil completo")
				return exitError(2)
			}
			if base && check {
				fmt.Fprintln(cmd.ErrOrStderr(), "golmet: --base não se aplica ao modo --check (consulta, sem escrita) — rode 'golmet update' sem --check")
				return exitError(2)
			}
			if full {
				if check {
					return fmt.Errorf(i18n.T("cli.update.check_full_unsupported"), engineID)
				}
				if engineID == "" {
					return errors.New(i18n.T("cli.update.full_needs_engine"))
				}
				home, err := userHomeFn()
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
			// FULL-aware — perfis completos ativos na máquina. A detecção lê
			// SOMENTE os config roots de engine (nunca o manifest da zona
			// .golmet/ do workspace — a zona do BASE). userHomeFn (não
			// os.UserHomeDir) mantém os testes isolados do home real (M22.1).
			home, err := userHomeFn()
			if err != nil {
				return err
			}
			fullProfiles, derr := coreinstall.DetectFullProfiles(home)
			if derr != nil {
				fmt.Fprintln(cmd.ErrOrStderr(), "golmet: "+derr.Error())
				return exitError(2)
			}
			if check {
				rep, err := update.Check(ws)
				if err != nil {
					fmt.Fprintln(cmd.ErrOrStderr(), "golmet: "+err.Error())
					return exitError(2)
				}
				rep.FullProfiles = fullProfiles
				if jsonOut {
					return encodeJSON(cmd, rep)
				}
				printUpdateCheck(out, rep)
				return nil
			}
			// perfil FULL ativo sem --base: skip honesto — nada instalado,
			// zona e manifest intocados (instalar o subset BASE seria
			// redundante; o kit do engine é gerido pelo update --full).
			// Engines listados um por linha; o hint de ação aparece UMA
			// vez ao final (não repete por engine).
			if !base && len(fullProfiles) > 0 {
				if jsonOut {
					return encodeJSON(cmd, updateSkipReport{
						Skipped:      true,
						Reason:       "perfil FULL ativo — subset BASE não instalado (redundante)",
						FullProfiles: fullProfiles,
					})
				}
				for _, p := range fullProfiles {
					fmt.Fprintf(out, "perfil FULL ativo no engine %s (kit %s)\n", p.Engine, p.KitVersion)
				}
				fmt.Fprintf(out, "  subset BASE não instalado (redundante) — use --base para instalar mesmo assim ou 'golmet update --full --engine <id>' para atualizar o engine\n")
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
			// nota da override --base (coexistência/herança em org-repo)
			for _, p := range fullProfiles {
				fmt.Fprintf(out, "  nota: --base — subset instalado mesmo com perfil FULL ativo (engine %s, kit %s)\n", p.Engine, p.KitVersion)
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
	cmd.Flags().BoolVar(&base, "base", false, i18n.T("cli.update.flag_base"))
	return cmd
}

// updateSkipReport é o objeto estruturado do skip FULL-aware (não é um
// InstallReport — nada foi instalado; honestidade do --json).
type updateSkipReport struct {
	Skipped      bool                     `json:"skipped"`
	Reason       string                   `json:"reason"`
	FullProfiles []update.FullProfileInfo `json:"full_profiles,omitempty"`
}

func printUpdateCheck(w io.Writer, rep *update.CheckReport) {
	fmt.Fprintf(w, i18n.T("cli.update.check_embedded"), rep.KitVersion)
	if rep.NotInstalled {
		fmt.Fprint(w, i18n.T("cli.update.check_zone_empty"))
		printFullProfiles(w, rep.FullProfiles)
		fmt.Fprint(w, i18n.T("cli.update.check_fix_hint"))
		return
	}
	fmt.Fprintf(w, i18n.T("cli.update.check_installed_inline"), rep.InstalledVersion, rep.InstalledAt)
	printFullProfiles(w, rep.FullProfiles)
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

// printFullProfiles imprime os perfis FULL ativos detectados (contexto da
// detecção FULL-aware; o report da zona permanece como está).
func printFullProfiles(w io.Writer, ps []update.FullProfileInfo) {
	for _, p := range ps {
		fmt.Fprintf(w, "  perfil FULL ativo: engine %s (kit %s) em %s\n", p.Engine, p.KitVersion, p.ConfigRoot)
	}
}

func encodeJSON(cmd *cobra.Command, v any) error {
	if err := newJSONEncoder(cmd.OutOrStdout()).Encode(v); err != nil {
		fmt.Fprintln(cmd.ErrOrStderr(), i18n.T("cli.err.json_encode", err.Error()))
		return exitError(2)
	}
	return nil
}

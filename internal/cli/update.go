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
// Instala o subset minimum de skills na zona .golmet/ (DR-008) ou
// compara embutido vs instalado com --check (consulta, sem escrita).
// FULL-aware: com perfil completo ativo num engine com skills nativas,
// o subset minimum é SKIPADO (redundante) — --base força a instalação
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
				fmt.Fprintln(cmd.ErrOrStderr(), i18n.T("cli.update.err_base_full_exclusive"))
				return exitError(2)
			}
			if base && check {
				fmt.Fprintln(cmd.ErrOrStderr(), i18n.T("cli.update.err_base_check"))
				return exitError(2)
			}
			if full {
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
				if check {
					// ensaio read-only (dryRun=true): mesmo caminho do
					// gm_update dry_run do MCP — nada é escrito. Exit 0
					// (convenção do --check: consulta não falha por drift).
					drep, _, derr := coreinstall.MaterializeFullWithOptions(home, engineID, ws, false, true)
					if derr != nil {
						fmt.Fprintln(cmd.ErrOrStderr(), "golmet:", derr)
						return exitError(2)
					}
					if drep == nil {
						fmt.Fprintln(cmd.ErrOrStderr(), "golmet:", i18n.T("cli.update.check_full_nil_report"))
						return exitError(2)
					}
					if jsonOut {
						return encodeJSON(cmd, updateFullCheckReport{DryRun: true, Engine: engineID, MaterializeReport: drep})
					}
					printFullDryRun(out, engineID, drep)
					return nil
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
			// .golmet/ do workspace — a zona do subset minimum). userHomeFn
			// (não os.UserHomeDir) mantém os testes isolados do home real
			// (M22.1).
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
				if !base && len(fullProfiles) > 0 {
					// zona do subset minimum não é gerida com FULL ativo:
					// faltantes/extras/modificados NÃO são drift (o update
					// sem --base faria skip — o fix antigo era circular).
					managed := false
					rep.ZoneManaged = &managed
					rep.Faltantes, rep.Extras, rep.Modificados = nil, nil, nil
				}
				if jsonOut {
					return encodeJSON(cmd, rep)
				}
				printUpdateCheck(out, rep)
				return nil
			}
			// perfil FULL ativo sem --base: skip honesto — nada instalado,
			// zona e manifest intocados (instalar o subset minimum seria
			// redundante; o kit do engine é gerido pelo update --full).
			// Engines listados um por linha; o hint de ação aparece UMA
			// vez ao final (não repete por engine).
			if !base && len(fullProfiles) > 0 {
				if jsonOut {
					return encodeJSON(cmd, updateSkipReport{
						Skipped:      true,
						Reason:       i18n.T("cli.update.skip_reason"),
						FullProfiles: fullProfiles,
					})
				}
				for _, p := range fullProfiles {
					fmt.Fprintf(out, i18n.T("cli.update.skip_profile"), p.Engine, p.KitVersion)
				}
				fmt.Fprint(out, i18n.T("cli.update.skip_hint"))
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
				fmt.Fprintf(out, i18n.T("cli.update.base_note"), p.Engine, p.KitVersion)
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

// updateFullCheckReport é o payload do --check --full (ensaio): o report do
// materialize (written = o que seria escrito) mais o marcador dry_run.
type updateFullCheckReport struct {
	DryRun bool   `json:"dry_run"`
	Engine string `json:"engine"`
	*content.MaterializeReport
}

// printFullDryRun imprime o plano do update --full sem escrever nada.
func printFullDryRun(w io.Writer, engineID string, rep *content.MaterializeReport) {
	fmt.Fprintf(w, i18n.T("cli.update.check_full_dry_run"), engineID, len(rep.Written), len(rep.Preserved), len(rep.Conflicts))
	for _, p := range rep.Written {
		fmt.Fprintf(w, i18n.T("cli.update.check_full_would_write"), p)
	}
	for _, p := range rep.Conflicts {
		fmt.Fprintf(w, i18n.T("cli.update.check_full_conflict"), p)
	}
	fmt.Fprint(w, i18n.T("cli.update.check_full_nothing_written"))
}

func printUpdateCheck(w io.Writer, rep *update.CheckReport) {
	fmt.Fprintf(w, i18n.T("cli.update.check_embedded"), rep.KitVersion)
	if rep.ZoneManaged != nil && !*rep.ZoneManaged {
		// FULL ativo: sem veredito de drift sobre a zona do subset minimum
		fmt.Fprint(w, "\n")
		printFullProfiles(w, rep.FullProfiles)
		fmt.Fprint(w, i18n.T("cli.update.check_zone_not_managed"))
		fmt.Fprint(w, i18n.T("cli.update.check_full_hint"))
		return
	}
	if rep.NotInstalled {
		fmt.Fprint(w, i18n.T("cli.update.check_not_installed"))
		printFullProfiles(w, rep.FullProfiles)
		fmt.Fprint(w, i18n.T("cli.update.check_not_installed_fix"))
		return
	}
	fmt.Fprintf(w, i18n.T("cli.update.check_installed"), rep.InstalledVersion, rep.InstalledAt)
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
		fmt.Fprintf(w, i18n.T("cli.update.check_full_profile"), p.Engine, p.KitVersion, p.ConfigRoot)
	}
}

func encodeJSON(cmd *cobra.Command, v any) error {
	if err := newJSONEncoder(cmd.OutOrStdout()).Encode(v); err != nil {
		fmt.Fprintln(cmd.ErrOrStderr(), i18n.T("cli.err.json_encode", err.Error()))
		return exitError(2)
	}
	return nil
}

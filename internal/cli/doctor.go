package cli

import (
	"fmt"
	"strings"

	"github.com/Golmet/golmet-cli/internal/core/doctor"
	"github.com/Golmet/golmet-cli/internal/core/install"
	"github.com/Golmet/golmet-cli/internal/i18n"
	"github.com/spf13/cobra"
)

// newDoctorCmd — golmet doctor [workspace] [--json] [--network]
// [--engine opencode]. O --engine resolve a raiz do config do engine via
// install.EngineConfigRootFor e alimenta o check de estado (cache
// reconstrutível vs dado do usuário); vscode-copilot é workspace-scoped —
// check não se aplica (nota informada).
func newDoctorCmd() *cobra.Command {
	var jsonOut, network, noNetwork bool
	var engineID string
	cmd := &cobra.Command{
		Use:   "doctor [workspace]",
		Short: i18n.T("cli.doctor.short"),
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmd.OutOrStdout()
			ws := "."
			if len(args) == 1 {
				ws = args[0]
			}
			opt := doctor.Options{Network: network, NoNetwork: noNetwork}
			if _, known := install.LookupEngine(engineID); !known {
				fmt.Fprintf(cmd.ErrOrStderr(), i18n.T("cli.err.engine_missing")+"\n",
					engineID, strings.Join(install.Engines(), ", "))
				return exitError(2)
			}
			if root, applies := install.EngineConfigRootFor(mustHome(), engineID); applies {
				opt.EngineConfigRoot = root
			} else {
				fmt.Fprintln(out, i18n.T("cli.doctor.workspace_scoped_note", engineID))
			}
			rep, err := doctor.Run(ws, opt)
			if rep != nil {
				if jsonOut {
					// relatório COMPLETO (checks + seção engine_config) —
					// mesma forma do payload do gm_doctor no MCP
					if encErr := newJSONEncoder(out).Encode(rep); encErr != nil {
						fmt.Fprintln(cmd.ErrOrStderr(), i18n.T("cli.err.json_encode", encErr.Error()))
					}
				} else {
					fmt.Fprint(out, rep.Human())
				}
			}
			if err != nil {
				fmt.Fprintln(cmd.ErrOrStderr(), "golmet: "+err.Error())
				return exitError(2)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&jsonOut, "json", false, i18n.T("cli.doctor.flag_json"))
	cmd.Flags().BoolVar(&network, "network", false, i18n.T("cli.doctor.flag_network"))
	cmd.Flags().BoolVar(&noNetwork, "no-network", false, i18n.T("cli.doctor.flag_no_network"))
	cmd.Flags().StringVar(&engineID, "engine", "opencode", i18n.T("cli.doctor.flag_engine"))
	return cmd
}

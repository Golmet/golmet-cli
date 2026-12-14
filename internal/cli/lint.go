package cli

import (
	"fmt"
	"strings"

	"github.com/Golmet/golmet-cli/internal/core/install"
	"github.com/Golmet/golmet-cli/internal/core/lint"
	"github.com/Golmet/golmet-cli/internal/i18n"
	"github.com/spf13/cobra"
)

// newLintCmd — golmet lint [--workspace <dir>] [--engine <id>] [--home]
// [--json]. Varredura estrutural determinística (L1/L3/L4/L5/L6/L7 —
// read-only): findings com severidade, arquivo (+linha) e remediação
// sugerida. Exit 0 limpo; 2 com findings.
func newLintCmd() *cobra.Command {
	var jsonOut bool
	var engineID, home, workspace string
	cmd := &cobra.Command{
		Use:   "lint",
		Short: i18n.T("cli.lint.short"),
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmd.OutOrStdout()
			if _, known := install.LookupEngine(engineID); !known {
				fmt.Fprintf(cmd.ErrOrStderr(), i18n.T("cli.err.engine_missing")+"\n",
					engineID, strings.Join(install.Engines(), ", "))
				return exitError(2)
			}
			if home == "" {
				home = mustHome()
			}
			rep, err := lint.Run(lint.Options{Workspace: workspace, EngineID: engineID, Home: home})
			if err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "golmet: %s\n", err.Error())
				return exitError(2)
			}
			if jsonOut {
				if encErr := newJSONEncoder(out).Encode(rep); encErr != nil {
					fmt.Fprintf(cmd.ErrOrStderr(), i18n.T("cli.err.json_encode")+"\n", encErr.Error())
				}
			} else {
				fmt.Fprint(out, rep.Human())
			}
			if rep.Errors > 0 || rep.Warnings > 0 {
				return exitError(2)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&workspace, "workspace", ".", i18n.T("cli.lint.flag_workspace"))
	cmd.Flags().StringVar(&engineID, "engine", "opencode", i18n.T("cli.lint.flag_engine"))
	cmd.Flags().StringVar(&home, "home", "", i18n.T("cli.lint.flag_home"))
	cmd.Flags().BoolVar(&jsonOut, "json", false, i18n.T("cli.lint.flag_json"))
	return cmd
}

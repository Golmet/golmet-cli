package cli

import (
	"fmt"

	"github.com/Golmet/golmet-cli/internal/core/next"
	"github.com/Golmet/golmet-cli/internal/i18n"
	"github.com/spf13/cobra"
)

// newNextCmd — golmet next [workspace] [--json] (consulta pura)
func newNextCmd() *cobra.Command {
	var jsonOut bool
	cmd := &cobra.Command{
		Use:   "next [workspace]",
		Short: i18n.T("cli.next.short"),
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ws := "."
			if len(args) == 1 {
				ws = args[0]
			}
			rep, err := next.Run(ws)
			if err != nil {
				fmt.Fprintln(cmd.ErrOrStderr(), "golmet: "+err.Error())
				return exitError(2)
			}
			if jsonOut {
				return encodeJSON(cmd, rep)
			}
			fmt.Fprint(cmd.OutOrStdout(), rep.Human())
			return nil
		},
	}
	cmd.Flags().BoolVar(&jsonOut, "json", false, i18n.T("cli.next.flag_json"))
	return cmd
}

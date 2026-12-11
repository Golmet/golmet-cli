package cli

import (
	"fmt"

	"github.com/Golmet/golmet-cli/internal/core/scan"
	"github.com/Golmet/golmet-cli/internal/i18n"
	"github.com/spf13/cobra"
)

// newIndexCmd — golmet index [workspace]: recomposição explícita do
// golmet.index.json a partir da prosa (atalho de validate --fix — §8 D2).
func newIndexCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "index [workspace]",
		Short: i18n.T("cli.index.short"),
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ws := "."
			if len(args) == 1 {
				ws = args[0]
			}
			res, err := scan.Run(ws, scan.Options{WriteIndex: true, ForceIndex: true})
			if err != nil {
				fmt.Fprintln(cmd.ErrOrStderr(), "golmet: "+err.Error())
				return exitError(2)
			}
			if res.IndexWritten {
				fmt.Fprintln(cmd.OutOrStdout(), i18n.T("cli.index.rebuilt"))
			} else {
				fmt.Fprintln(cmd.OutOrStdout(), i18n.T("cli.index.already_ok"))
			}
			c := res.Index.Counts
			fmt.Fprintf(cmd.OutOrStdout(), "RN %d, PEND %d, CR %d, ADR %d, CAND %d, Feature %d, Task %d, Spec %d\n",
				c["rn"], c["pend"], c["cr"], c["adr"], c["cand"], c["feature"], c["task"], c["spec"])
			if len(res.Errors) > 0 {
				fmt.Fprint(cmd.OutOrStdout(), i18n.TPlural("cli.index.hard_errors_remain", len(res.Errors)))
			}
			return nil
		},
	}
}

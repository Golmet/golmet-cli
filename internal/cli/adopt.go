package cli

import (
	"fmt"

	"github.com/Golmet/golmet-cli/internal/core/adopt"
	"github.com/Golmet/golmet-cli/internal/i18n"
	"github.com/spf13/cobra"
)

// newAdoptCmd — golmet adopt [workspace] [--dry-run] [--apply]
// [--charter-status <s>] [--keep-legacy-layouts] [--json]
// Papel do kit no handshake da skill gm-adopt: dry-run = leitura pura
// (safe default); apply = transform determinístico das escolhas
// declaradas + validate tolerant interno (worklist, não bloqueia).
func newAdoptCmd() *cobra.Command {
	var dryRun, apply, jsonOut, keepLegacy bool
	var charterStatus string
	cmd := &cobra.Command{
		Use:   "adopt [workspace]",
		Short: i18n.T("cli.adopt.short"),
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRun && apply {
				fmt.Fprintln(cmd.ErrOrStderr(), i18n.T("cli.err.exclusive_dryrun_apply"))
				return exitError(2)
			}
			ws := "."
			if len(args) == 1 {
				ws = args[0]
			}
			rep, err := adopt.Run(ws, adopt.Options{
				Apply:             apply,
				CharterStatus:     charterStatus,
				KeepLegacyLayouts: keepLegacy,
			})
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
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, i18n.T("cli.adopt.flag_dry_run"))
	cmd.Flags().BoolVar(&apply, "apply", false, i18n.T("cli.adopt.flag_apply"))
	cmd.Flags().StringVar(&charterStatus, "charter-status", "", i18n.T("cli.adopt.flag_charter_status"))
	cmd.Flags().BoolVar(&keepLegacy, "keep-legacy-layouts", false, i18n.T("cli.adopt.flag_keep_legacy"))
	cmd.Flags().BoolVar(&jsonOut, "json", false, i18n.T("cli.adopt.flag_json"))
	return cmd
}

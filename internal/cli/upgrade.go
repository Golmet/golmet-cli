package cli

import (
	"context"
	"fmt"

	"github.com/Golmet/golmet-cli/internal/core/upgrade"
	"github.com/Golmet/golmet-cli/internal/i18n"
	"github.com/spf13/cobra"
)

// Version é a versão do BINÁRIO, injetada via ldflags no release
// (-X github.com/Golmet/golmet-cli/internal/cli.Version=vX.Y.Z — o
// workflow .github/workflows/release.yml injeta a tag). Build local sem
// ldflags fica com "dev" — não-semver, o upgrade reporta update disponível
// sem crash. A versão do CONTEÚDO servido (banner/doctor/mcp) segue
// indexstate.KitVersion — identidades independentes por design.
var Version = "dev"

// o gm_upgrade no MCP precisa da MESMA versão do binário — o package
// mcpserve não pode importar cli (ciclo), então o upgrade.BinaryVersion
// recebe a versão injetada aqui, no load do package cli.
func init() {
	upgrade.BinaryVersion = Version
}

// newUpgradeCmd — golmet upgrade [--check]: self-update do binário a
// partir da última release do GitHub (assets assinados por checksums.txt).
func newUpgradeCmd() *cobra.Command {
	var checkOnly bool
	cmd := &cobra.Command{
		Use:   "upgrade",
		Short: i18n.T("cli.upgrade.short"),
		Long:  i18n.T("cli.upgrade.long"),
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmd.OutOrStdout()
			res, err := upgrade.Run(context.Background(), upgrade.Options{
				CheckOnly: checkOnly,
				Out:       out,
			}, Version)
			if res != nil {
				if jsonOut, _ := cmd.Flags().GetBool("json"); jsonOut {
					if encErr := newJSONEncoder(out).Encode(res.Check); encErr != nil {
						fmt.Fprintln(cmd.ErrOrStderr(), i18n.T("cli.err.json_encode", encErr.Error()))
					}
				}
			}
			if err != nil {
				fmt.Fprintln(cmd.ErrOrStderr(), "golmet: "+err.Error())
				return exitError(2)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&checkOnly, "check", false, i18n.T("cli.upgrade.flag_check"))
	cmd.Flags().Bool("json", false, i18n.T("cli.upgrade.flag_json"))
	return cmd
}

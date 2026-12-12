package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Golmet/golmet-cli/internal/core/db"
	"github.com/Golmet/golmet-cli/internal/i18n"
	"github.com/spf13/cobra"
)

// newDBCmd — golmet db [drift]: serviços de banco de dados (camada do gm-dba)
func newDBCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "db",
		Short: i18n.T("cli.db.short"),
	}
	cmd.AddCommand(newDBDriftCmd())
	return cmd
}

func newDBDriftCmd() *cobra.Command {
	var (
		repo    string
		dialect string
		asJSON  bool
		write   bool
	)
	cmd := &cobra.Command{
		Use:   "drift [workspace]",
		Short: i18n.T("cli.db.drift_short"),
		Long:  i18n.T("cli.db.drift_long"),
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ws := "."
			if len(args) > 0 {
				ws = args[0]
			}
			if dialect != "dotnet" {
				fmt.Fprintf(cmd.ErrOrStderr(), i18n.T("cli.db.err_dialect")+"\n", dialect)
				return exitError(2)
			}
			rep, err := db.Drift(ws, repo)
			if err != nil {
				fmt.Fprintln(cmd.ErrOrStderr(), "golmet: "+err.Error())
				return exitError(2)
			}
			out := cmd.OutOrStdout()
			if asJSON {
				enc := json.NewEncoder(out)
				enc.SetIndent("", "  ")
				return enc.Encode(rep)
			}
			fmt.Fprint(out, rep.RenderMarkdown())
			if write {
				path := filepath.Join(ws, "specs", "DB_DRIFT.md")
				if err := os.WriteFile(path, []byte(rep.RenderMarkdown()), 0o644); err != nil {
					fmt.Fprintln(cmd.ErrOrStderr(), i18n.T("cli.db.err_write")+err.Error())
					return exitError(2)
				}
				fmt.Fprintf(out, i18n.T("cli.db.written"), path)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&repo, "repo", "", i18n.T("cli.db.flag_repo"))
	cmd.Flags().StringVar(&dialect, "dialect", "dotnet", i18n.T("cli.db.flag_dialect"))
	cmd.Flags().BoolVar(&asJSON, "json", false, i18n.T("cli.db.flag_json"))
	cmd.Flags().BoolVar(&write, "write", false, i18n.T("cli.db.flag_write"))
	if err := cmd.MarkFlagRequired("repo"); err != nil {
		panic(err)
	}
	return cmd
}

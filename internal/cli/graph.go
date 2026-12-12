package cli

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/Golmet/golmet-cli/internal/core/graph"
	"github.com/Golmet/golmet-cli/internal/i18n"
	"github.com/spf13/cobra"
)

// newGraphCmd — golmet graph [--config-root] [--packs-root] [--projects-root]
// [--out] [--pack] [--scope] [--max-nodes] [--from-json] [--what] [--json]
// Motor determinístico do grafo de conhecimento (T1-T5) — ADR-019
// ("determinístico mora no CLI"). Strict SÓ no registry (exit 1); T1-T4
// ausente = aviso + grafo parcial; saída integral (3 artefatos ou nada).
func newGraphCmd() *cobra.Command {
	var (
		configRoot   string
		packsRoot    string
		projectsRoot string
		outDir       string
		pack         string
		scope        string
		maxNodes     int
		fromJSON     string
		what         string
		jsonOut      bool
	)
	cmd := &cobra.Command{
		Use:   "graph",
		Short: i18n.T("cli.graph.short"),
		Long:  i18n.T("cli.graph.long"),
		RunE: func(cmd *cobra.Command, args []string) error {
			out := cmd.OutOrStdout()
			if maxNodes < 0 {
				fmt.Fprintln(cmd.ErrOrStderr(), i18n.T("cli.graph.err_max_nodes"))
				return exitError(2)
			}
			if fromJSON != "" {
				if _, err := os.Stat(fromJSON); err != nil {
					fmt.Fprint(cmd.ErrOrStderr(), i18n.T("cli.graph.err_from_json")+fromJSON+"\n")
					return exitError(2)
				}
			}
			sum, err := graph.Run(graph.Options{
				ConfigRoot:   configRoot,
				PacksRoot:    packsRoot,
				Pack:         pack,
				ProjectsRoot: projectsRoot,
				Out:          outDir,
				Scope:        scope,
				MaxNodes:     maxNodes,
				FromJSON:     fromJSON,
				What:         what,
				DispCfg:      configRoot,
				DispPacks:    packsRoot,
				DispProjects: projectsRoot,
			})
			if err != nil {
				if se, ok := err.(*graph.StrictError); ok {
					fmt.Fprintln(cmd.ErrOrStderr(), "golmet: "+se.Msg)
					return exitError(1)
				}
				fmt.Fprintln(cmd.ErrOrStderr(), "golmet: "+err.Error())
				return exitError(2)
			}
			if jsonOut {
				enc := json.NewEncoder(out)
				enc.SetIndent("", "  ")
				if jerr := enc.Encode(sum); jerr != nil {
					fmt.Fprintln(cmd.ErrOrStderr(), i18n.T("cli.err.json_encode", jerr.Error()))
					return exitError(2)
				}
				return nil
			}
			for _, line := range sum.ConsoleLines() {
				fmt.Fprintln(out, line)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&configRoot, "config-root", "", i18n.T("cli.graph.flag_config_root"))
	cmd.Flags().StringVar(&packsRoot, "packs-root", "", i18n.T("cli.graph.flag_packs_root"))
	cmd.Flags().StringVar(&projectsRoot, "projects-root", "", i18n.T("cli.graph.flag_projects_root"))
	cmd.Flags().StringVar(&outDir, "out", "", i18n.T("cli.graph.flag_out"))
	cmd.Flags().StringVar(&pack, "pack", "", i18n.T("cli.graph.flag_pack"))
	cmd.Flags().StringVar(&scope, "scope", "", i18n.T("cli.graph.flag_scope"))
	cmd.Flags().IntVar(&maxNodes, "max-nodes", 3500, i18n.T("cli.graph.flag_max_nodes"))
	cmd.Flags().StringVar(&fromJSON, "from-json", "", i18n.T("cli.graph.flag_from_json"))
	cmd.Flags().StringVar(&what, "what", "all", i18n.T("cli.graph.flag_what"))
	cmd.Flags().BoolVar(&jsonOut, "json", false, i18n.T("cli.graph.flag_json"))
	return cmd
}

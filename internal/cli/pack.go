package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	coreinstall "github.com/Golmet/golmet-cli/internal/core/install"
	"github.com/Golmet/golmet-cli/internal/core/pack"
	"github.com/Golmet/golmet-cli/internal/i18n"
	"github.com/spf13/cobra"
)

func newPackCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "pack",
		Short: i18n.T("cli.pack.short"),
		Long:  i18n.T("cli.pack.long"),
	}
	add := newPackAddCmd()
	update := newPackAddCmd()
	update.Use = i18n.T("cli.pack.update_use")
	update.Short = i18n.T("cli.pack.update_short")
	mcp := &cobra.Command{
		Use:   "mcp",
		Short: i18n.T("cli.pack.mcp_short"),
		Long:  i18n.T("cli.pack.mcp_long"),
	}
	mcp.AddCommand(newPackMCPStatusCmd(), newPackMCPSyncCmd())
	cmd.AddCommand(add, update, newPackPublishCmd(), newPackListCmd(), newPackSearchCmd(), mcp)
	return cmd
}

func newPackSearchCmd() *cobra.Command {
	var jsonOut bool
	cmd := &cobra.Command{
		Use: i18n.T("cli.pack.search_use"), Args: cobra.MaximumNArgs(1),
		Short: i18n.T("cli.pack.search_short"),
		RunE: func(cmd *cobra.Command, args []string) error {
			term := ""
			if len(args) > 0 {
				term = args[0]
			}
			results, err := pack.Search(term, pack.PackSearchOptions{})
			if err != nil {
				fmt.Fprintln(cmd.ErrOrStderr(), "golmet: "+err.Error())
				return exitError(2)
			}
			if jsonOut {
				return encodeJSON(cmd, results)
			}
			pack.RenderSearchResults(cmd.OutOrStdout(), results)
			return nil
		},
	}
	cmd.Flags().BoolVar(&jsonOut, "json", false, i18n.T("cli.pack.search_flag_json"))
	return cmd
}

func newPackAddCmd() *cobra.Command {
	var engine, home string
	var force, jsonOut bool
	cmd := &cobra.Command{
		Use: i18n.T("cli.pack.add_use"), Args: cobra.ExactArgs(1),
		Short: i18n.T("cli.pack.add_short"),
		RunE: func(cmd *cobra.Command, args []string) error {
			if home == "" {
				var err error
				home, err = os.UserHomeDir()
				if err != nil {
					return err
				}
			}
			if engine == "" {
				return errors.New(i18n.T("cli.pack.add_engine_required"))
			}
			adapter, ok := coreinstall.LookupEngine(engine)
			if !ok || adapter.SkillsDir(home) == "" {
				return fmt.Errorf(i18n.T("cli.pack.add_no_content_support"), engine)
			}
			rep, err := pack.Add(home, filepath.Dir(adapter.SkillsDir(home)), engine, args[0], force)
			if err != nil {
				return err
			}
			if jsonOut {
				return encodeJSON(cmd, rep)
			}
			fmt.Fprintf(cmd.OutOrStdout(), i18n.T("cli.pack.add_done"), rep.Spec.ID, rep.Spec.Version, rep.Spec.Kind, len(rep.Written), len(rep.Conflicts))
			for _, p := range rep.Conflicts {
				fmt.Fprintf(cmd.OutOrStdout(), i18n.T("cli.pack.add_conflict"), p)
			}
			printStateSync(cmd, rep)
			return nil
		},
	}
	cmd.Flags().StringVar(&engine, "engine", "", i18n.T("cli.pack.add_flag_engine"))
	cmd.Flags().StringVar(&home, "home", "", i18n.T("cli.pack.add_flag_home"))
	cmd.Flags().BoolVar(&force, "force", false, i18n.T("cli.pack.add_flag_force"))
	cmd.Flags().BoolVar(&jsonOut, "json", false, i18n.T("cli.pack.add_flag_json"))
	return cmd
}

// printStateSync — detalhe do working copy quando o pack é state (arquétipo
// bidirecional: onde está o clone, o que o sync commitou).
func printStateSync(cmd *cobra.Command, rep *pack.Report) {
	if rep.StateSync == nil {
		return
	}
	out := cmd.OutOrStdout()
	fmt.Fprintf(out, "  working copy (state): %s (branch %s)\n", rep.StateSync.Dir, rep.StateSync.Branch)
	if rep.StateSync.AutoCommit {
		fmt.Fprintf(out, i18n.T("cli.pack.state_sync_committed"), rep.StateSync.Committed)
	}
	if rep.StateSync.NoRemote {
		fmt.Fprintln(out, i18n.T("cli.pack.state_sync_no_remote"))
	}
	if rep.StateSync.DryRun {
		fmt.Fprintln(out, i18n.T("cli.pack.state_sync_dry_run"))
	}
}

// packRootsForEngines — raízes packs/ de cada engine com config global
// (para operações de state pack sem --engine: publish e list).
func packRootsForEngines(home string) []string {
	var roots []string
	seen := map[string]bool{}
	for _, id := range coreinstall.Engines() {
		root, ok := coreinstall.EngineConfigRootFor(home, id)
		if !ok {
			continue
		}
		packsRoot := filepath.Join(root, "packs")
		if !seen[packsRoot] {
			seen[packsRoot] = true
			roots = append(roots, packsRoot)
		}
	}
	return roots
}

func newPackPublishCmd() *cobra.Command {
	var home, message string
	var jsonOut bool
	cmd := &cobra.Command{
		Use: i18n.T("cli.pack.publish_use"), Args: cobra.ExactArgs(1),
		Short: i18n.T("cli.pack.publish_short"),
		Long:  i18n.T("cli.pack.publish_long"),
		RunE: func(cmd *cobra.Command, args []string) error {
			if home == "" {
				var err error
				home, err = os.UserHomeDir()
				if err != nil {
					return err
				}
			}
			rep, err := pack.PublishState(args[0], message, packRootsForEngines(home))
			if err != nil {
				return err
			}
			if jsonOut {
				return encodeJSON(cmd, rep)
			}
			if rep.Committed {
				fmt.Fprintf(cmd.OutOrStdout(), i18n.T("cli.pack.publish_committed"), rep.Pack, message)
			} else {
				fmt.Fprintf(cmd.OutOrStdout(), i18n.T("cli.pack.publish_nothing"), rep.Pack)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "push origin/%s ok (%s)\n", rep.Branch, rep.Dir)
			return nil
		},
	}
	cmd.Flags().StringVar(&home, "home", "", i18n.T("cli.pack.publish_flag_home"))
	cmd.Flags().StringVar(&message, "message", i18n.T("cli.pack.publish_default_message"), i18n.T("cli.pack.publish_flag_message"))
	cmd.Flags().BoolVar(&jsonOut, "json", false, i18n.T("cli.pack.publish_flag_json"))
	return cmd
}

func newPackListCmd() *cobra.Command {
	var home string
	cmd := &cobra.Command{
		Use:   "list",
		Short: i18n.T("cli.pack.list_short"),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if home == "" {
				var err error
				home, err = os.UserHomeDir()
				if err != nil {
					return err
				}
			}
			root := filepath.Join(home, ".golmet", "packs")
			entries, err := os.ReadDir(root)
			if err != nil && !os.IsNotExist(err) {
				return err
			}
			found := 0
			for _, e := range entries {
				if !e.IsDir() {
					continue
				}
				data, err := os.ReadFile(filepath.Join(root, e.Name(), "pack.yaml"))
				if err != nil {
					continue
				}
				spec, err := pack.ParseSpec(data)
				if err != nil {
					continue
				}
				fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\t%s\t%s\n", spec.ID, spec.Version, spec.Kind, e.Name())
				found++
			}
			stateRoots := packRootsForEngines(home)
			statePacks, err := pack.ListState(stateRoots)
			if err != nil {
				return err
			}
			for _, s := range statePacks {
				fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\t%s\t%s (working copy)\n", s.Spec.ID, s.Spec.Version, s.Spec.Kind, s.Path)
				found++
			}
			if found == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), i18n.T("cli.pack.list_none"))
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&home, "home", "", i18n.T("cli.pack.list_flag_home"))
	return cmd
}

// newPackMCPStatusCmd — golmet pack mcp status: estado read-only do server
// MCP de cada state pack sincronizado (server.js na convenção, registro no
// engine e node do PATH). Nunca registra nem escreve no engine.
func newPackMCPStatusCmd() *cobra.Command {
	var home string
	var jsonOut bool
	cmd := &cobra.Command{
		Use:   "status",
		Short: i18n.T("cli.pack.mcp_status_short"),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if home == "" {
				var err error
				home, err = os.UserHomeDir()
				if err != nil {
					return err
				}
			}
			statuses, err := coreinstall.PackMCPStatuses(home)
			if err != nil {
				return err
			}
			if jsonOut {
				return encodeJSON(cmd, statuses)
			}
			out := cmd.OutOrStdout()
			if len(statuses) == 0 {
				fmt.Fprintln(out, i18n.T("cli.pack.mcp_status_none"))
				return nil
			}
			for _, s := range statuses {
				reg := i18n.T("cli.pack.mcp_status_not_registered")
				if s.Registered {
					reg = i18n.T("cli.pack.mcp_status_registered")
					if s.RegStatus != "" {
						reg += " (" + s.RegStatus + ")"
					}
				}
				node := i18n.T("cli.pack.mcp_status_node_missing")
				if s.NodePresent {
					node = s.NodeVersion
					if !s.NodeRecent {
						node += i18n.T("cli.pack.mcp_status_node_old")
					}
				}
				fmt.Fprintf(out, "%s\t%s\t%s\t%s\t%s\t%s\n", s.Pack, s.Engine, s.ServerName, reg, node, s.State)
				if s.State == coreinstall.PackMCPStateNaoRegistro {
					fmt.Fprintln(out, "  fix: golmet pack mcp sync")
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&home, "home", "", i18n.T("cli.pack.mcp_status_flag_home"))
	cmd.Flags().BoolVar(&jsonOut, "json", false, i18n.T("cli.pack.mcp_status_flag_json"))
	return cmd
}

// newPackMCPSyncCmd — golmet pack mcp sync [--force]: registra o server
// MCP dos state packs elegíveis (com mcp/server.js) pelo pipeline nativo
// do engine. Idempotente (duplicado → unchanged); --force repassa o
// re-add. Outcome manual/error em algum pack → exit 1 (parcial).
func newPackMCPSyncCmd() *cobra.Command {
	var home string
	var force, jsonOut bool
	cmd := &cobra.Command{
		Use:   "sync",
		Short: i18n.T("cli.pack.mcp_sync_short"),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if home == "" {
				var err error
				home, err = os.UserHomeDir()
				if err != nil {
					return err
				}
			}
			results, err := coreinstall.PackMCPSync(home, force)
			if err != nil {
				return err
			}
			partial := false
			for _, r := range results {
				if r.Status != coreinstall.OutcomeRegistered && r.Status != coreinstall.OutcomeUnchanged {
					partial = true
				}
			}
			if jsonOut {
				if err := encodeJSON(cmd, results); err != nil {
					return err
				}
			} else {
				out := cmd.OutOrStdout()
				if len(results) == 0 {
					fmt.Fprintln(out, i18n.T("cli.pack.mcp_sync_none"))
					return nil
				}
				for _, r := range results {
					fmt.Fprintf(out, "pack %s (%s) — %s: %s\n", r.Pack, r.Engine, r.ServerName, r.Status)
					if r.Detail != "" {
						fmt.Fprintln(out, "  "+r.Detail)
					}
				}
			}
			if partial {
				return exitError(1)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&home, "home", "", i18n.T("cli.pack.mcp_sync_flag_home"))
	cmd.Flags().BoolVar(&force, "force", false, i18n.T("cli.pack.mcp_sync_flag_force"))
	cmd.Flags().BoolVar(&jsonOut, "json", false, i18n.T("cli.pack.mcp_sync_flag_json"))
	return cmd
}

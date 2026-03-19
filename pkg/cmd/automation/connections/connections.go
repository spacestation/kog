package connections

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/api"
	"github.com/kognitos/kog-cli/internal/tableprinter"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

type Options struct {
	Factory      *cmdutil.Factory
	OrgID        string
	WorkspaceID  string
	AutomationID string
	Stage        string
	JSONOutput   bool
}

func NewCmdConnections(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Factory: f}

	cmd := &cobra.Command{
		Use:   "connections",
		Short: "List code connections for an automation",
		RunE: func(cmd *cobra.Command, args []string) error {
			var err error
			opts.OrgID, err = resolveOrg(cmd, f)
			if err != nil {
				return err
			}
			opts.WorkspaceID, err = resolveWorkspace(cmd, f)
			if err != nil {
				return err
			}

			opts.AutomationID, _ = cmd.Flags().GetString("automation")
			if opts.AutomationID == "" {
				return cmdutil.FlagErrorf("--automation is required")
			}

			opts.Stage, _ = cmd.Flags().GetString("stage")
			opts.JSONOutput, _ = cmd.Flags().GetBool("json")

			if runF != nil {
				return runF(opts)
			}
			return connectionsRun(opts)
		},
	}

	cmd.Flags().StringP("automation", "a", "", "Automation ID")
	cmd.Flags().String("stage", "PUBLISHED", "Stage to extract connections from (DRAFT, PUBLISHED)")
	cmdutil.AddJSONFlag(cmd, &opts.JSONOutput)

	return cmd
}

func connectionsRun(opts *Options) error {
	httpClient, err := opts.Factory.HttpClient()
	if err != nil {
		return err
	}
	client := api.NewClient(httpClient, opts.Factory.BaseURL())

	conns, err := extractCodeConnections(client, opts.OrgID, opts.WorkspaceID, opts.AutomationID, opts.Stage)
	if err != nil {
		return err
	}

	ios := opts.Factory.IOStreams

	if opts.JSONOutput {
		return cmdutil.PrintJSON(ios.Out, conns)
	}

	if len(conns) == 0 {
		fmt.Fprintln(ios.Out, "No connections found.")
		return nil
	}

	tp := tableprinter.NewWithHeaders(ios.Out, "BOOK", "VERSION", "ALIAS", "CONNECTION_ID", "PHASE")
	for _, c := range conns {
		tp.AddRow(c.Book, c.BookVersion, c.ConnectionAlias, c.ConnectionID, c.PhaseType)
	}
	return tp.Render()
}

func resolveOrg(cmd *cobra.Command, f *cmdutil.Factory) (string, error) {
	org, _ := cmd.Flags().GetString("org")
	if org != "" {
		return org, nil
	}
	cfg, err := f.Config()
	if err != nil {
		return "", err
	}
	if o := cfg.Organization(); o != "" {
		return o, nil
	}
	return "", cmdutil.FlagErrorf("--org is required")
}

func resolveWorkspace(cmd *cobra.Command, f *cmdutil.Factory) (string, error) {
	ws, _ := cmd.Flags().GetString("workspace")
	if ws != "" {
		return ws, nil
	}
	cfg, err := f.Config()
	if err != nil {
		return "", err
	}
	if w := cfg.WorkspaceID(); w != "" {
		return w, nil
	}
	return "", cmdutil.FlagErrorf("--workspace is required")
}

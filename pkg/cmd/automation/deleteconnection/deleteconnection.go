package deleteconnection

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/api"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

type Options struct {
	Factory      *cmdutil.Factory
	OrgID        string
	WorkspaceID  string
	ConnectionID string
	JSONOutput   bool
}

func NewCmdDeleteConnection(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Factory: f}

	cmd := &cobra.Command{
		Use:   "delete-connection",
		Short: "Delete a workspace connection",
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

			opts.ConnectionID, _ = cmd.Flags().GetString("connection")
			if opts.ConnectionID == "" {
				return cmdutil.FlagErrorf("--connection is required")
			}

			opts.JSONOutput, _ = cmd.Flags().GetBool("json")

			if runF != nil {
				return runF(opts)
			}
			return deleteConnectionRun(opts)
		},
	}

	cmd.Flags().String("connection", "", "Connection ID to delete")
	cmdutil.AddJSONFlag(cmd, &opts.JSONOutput)

	return cmd
}

func deleteConnectionRun(opts *Options) error {
	httpClient, err := opts.Factory.HttpClient()
	if err != nil {
		return err
	}
	client := api.NewClient(httpClient, opts.Factory.BaseURL())

	resp, err := deleteConnection(client, opts.OrgID, opts.WorkspaceID, opts.ConnectionID)
	if err != nil {
		return err
	}

	ios := opts.Factory.IOStreams

	if opts.JSONOutput && resp != nil {
		return cmdutil.PrintJSON(ios.Out, resp)
	}

	fmt.Fprintf(ios.Out, "Connection %s deleted successfully\n", opts.ConnectionID)
	if resp != nil && len(resp.AffectedAutomations) > 0 {
		fmt.Fprintf(ios.Out, "Affected draft automations:\n")
		for _, a := range resp.AffectedAutomations {
			fmt.Fprintf(ios.Out, "  - %s (%s)\n", a.DisplayName, a.AutomationID)
		}
	}
	return nil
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

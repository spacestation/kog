package get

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
	AutomationID string
	JSONOutput   bool
}

func NewCmdGet(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Factory: f}

	cmd := &cobra.Command{
		Use:   "get [<automation-id>]",
		Short: "Get details of an automation",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				opts.AutomationID = args[0]
			}

			var err error
			opts.OrgID, err = resolveOrg(cmd, f)
			if err != nil {
				return err
			}
			opts.WorkspaceID, err = resolveWorkspace(cmd, f)
			if err != nil {
				return err
			}

			if opts.AutomationID == "" {
				aid, _ := cmd.Flags().GetString("automation")
				if aid == "" {
					return cmdutil.FlagErrorf("--automation is required (or pass as first argument)")
				}
				opts.AutomationID = aid
			}

			opts.JSONOutput, _ = cmd.Flags().GetBool("json")

			if runF != nil {
				return runF(opts)
			}
			return getRun(opts)
		},
	}

	cmd.Flags().StringP("automation", "a", "", "Automation ID")

	return cmd
}

func getRun(opts *Options) error {
	httpClient, err := opts.Factory.HttpClient()
	if err != nil {
		return err
	}
	client := api.NewClient(httpClient, opts.Factory.BaseURL())

	auto, err := getAutomation(client, opts.OrgID, opts.WorkspaceID, opts.AutomationID)
	if err != nil {
		return err
	}

	out := opts.Factory.IOStreams.Out

	if opts.JSONOutput {
		return cmdutil.PrintJSON(out, auto)
	}

	fmt.Fprintf(out, "ID:          %s\n", auto.ID)
	fmt.Fprintf(out, "Name:        %s\n", auto.Name)
	fmt.Fprintf(out, "Description: %s\n", auto.Description)
	fmt.Fprintf(out, "Status:      %s\n", auto.Status)
	fmt.Fprintf(out, "Created:     %s\n", auto.CreatedAt)
	fmt.Fprintf(out, "Updated:     %s\n", auto.UpdatedAt)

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

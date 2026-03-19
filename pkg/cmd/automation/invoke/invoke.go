package invoke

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
	Stage        string
}

func NewCmdInvoke(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Factory: f}

	cmd := &cobra.Command{
		Use:   "invoke",
		Short: "Invoke an automation",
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

			if runF != nil {
				return runF(opts)
			}
			return invokeRun(opts)
		},
	}

	cmd.Flags().StringP("automation", "a", "", "Automation ID")
	cmd.Flags().String("stage", "draft", "Stage to invoke (default: draft)")

	return cmd
}

func invokeRun(opts *Options) error {
	httpClient, err := opts.Factory.HttpClient()
	if err != nil {
		return err
	}
	client := api.NewClient(httpClient, opts.Factory.BaseURL())

	resp, err := invokeAutomation(client, opts.OrgID, opts.WorkspaceID, opts.AutomationID, opts.Stage)
	if err != nil {
		return err
	}

	out := opts.Factory.IOStreams.Out
	fmt.Fprintf(out, "%s\n", resp.RunID)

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

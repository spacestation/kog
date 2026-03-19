package deleteschedule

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
}

func NewCmdDeleteSchedule(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Factory: f}

	cmd := &cobra.Command{
		Use:   "delete-schedule",
		Short: "Delete the schedule for an automation",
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

			if runF != nil {
				return runF(opts)
			}
			return deleteScheduleRun(opts)
		},
	}

	cmd.Flags().StringP("automation", "a", "", "Automation ID")

	return cmd
}

func deleteScheduleRun(opts *Options) error {
	httpClient, err := opts.Factory.HttpClient()
	if err != nil {
		return err
	}
	client := api.NewClient(httpClient, opts.Factory.BaseURL())

	if err := deleteSchedule(client, opts.OrgID, opts.WorkspaceID, opts.AutomationID); err != nil {
		return err
	}

	fmt.Fprintf(opts.Factory.IOStreams.Out, "Schedule deleted for automation %s\n", opts.AutomationID)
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

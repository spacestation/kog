package pause

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/api"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

type PauseOptions struct {
	Org        string
	Workspace  string
	Automation string
	RunID      string
	Reason     string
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

func NewCmdPause(f *cmdutil.Factory, runF func(*PauseOptions) error) *cobra.Command {
	opts := &PauseOptions{}

	cmd := &cobra.Command{
		Use:   "pause",
		Short: "Pause a running automation run",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			var err error
			opts.Org, err = resolveOrg(cmd, f)
			if err != nil {
				return err
			}
			opts.Workspace, err = resolveWorkspace(cmd, f)
			if err != nil {
				return err
			}

			if runF != nil {
				return runF(opts)
			}
			return pauseRunE(f, opts)
		},
	}

	cmd.Flags().StringVarP(&opts.Automation, "automation", "a", "", "Automation ID (required)")
	_ = cmd.MarkFlagRequired("automation")
	cmd.Flags().StringVarP(&opts.RunID, "run", "r", "", "Run ID (required)")
	_ = cmd.MarkFlagRequired("run")
	cmd.Flags().StringVar(&opts.Reason, "reason", "", "Reason for pausing the run")

	return cmd
}

func pauseRunE(f *cmdutil.Factory, opts *PauseOptions) error {
	httpClient, err := f.HttpClient()
	if err != nil {
		return err
	}
	client := api.NewClient(httpClient, f.BaseURL())

	if err := pauseRun(client, opts.Org, opts.Workspace, opts.Automation, opts.RunID, opts.Reason); err != nil {
		return err
	}

	fmt.Fprintf(f.IOStreams.Out, "Run %s paused.\n", opts.RunID)
	return nil
}

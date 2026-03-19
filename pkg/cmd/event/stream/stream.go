package stream

import (
	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/api"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

type StreamOptions struct {
	Org        string
	Workspace  string
	Automation string
	Run        string
	Agent      string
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

func NewCmdStream(f *cmdutil.Factory, runF func(*StreamOptions) error) *cobra.Command {
	opts := &StreamOptions{}

	cmd := &cobra.Command{
		Use:   "stream",
		Short: "Stream events from an agent in real time",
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
			return streamRunE(f, opts)
		},
	}

	cmd.Flags().StringVar(&opts.Org, "org", "", "Organization ID")
	cmd.Flags().StringVar(&opts.Workspace, "workspace", "", "Workspace ID")
	cmd.Flags().StringVarP(&opts.Automation, "automation", "a", "", "Automation ID (required)")
	_ = cmd.MarkFlagRequired("automation")
	cmd.Flags().StringVarP(&opts.Run, "run", "r", "", "Run ID (required)")
	_ = cmd.MarkFlagRequired("run")
	cmd.Flags().StringVar(&opts.Agent, "agent", "", "Agent ID (required)")
	_ = cmd.MarkFlagRequired("agent")

	return cmd
}

func streamRunE(f *cmdutil.Factory, opts *StreamOptions) error {
	httpClient, err := f.HttpClient()
	if err != nil {
		return err
	}
	client := api.NewClient(httpClient, f.BaseURL())

	return streamEvents(client, f.IOStreams.Out, opts.Org, opts.Workspace, opts.Automation, opts.Run, opts.Agent)
}

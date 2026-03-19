package insights

import (
	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/api"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

type Options struct {
	Factory      *cmdutil.Factory
	Org          string
	StartTime   string
	EndTime     string
	WorkspaceID  string
	AutomationID string
	JSONOutput   bool
}

func NewCmdInsights(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Factory: f}

	cmd := &cobra.Command{
		Use:   "insights",
		Short: "Query dashboard insights for an organization",
		RunE: func(cmd *cobra.Command, args []string) error {
			var err error
			opts.Org, err = resolveOrg(cmd, f)
			if err != nil {
				return err
			}

			opts.WorkspaceID, _ = cmd.Flags().GetString("workspace")

			if runF != nil {
				return runF(opts)
			}
			return insightsRun(opts)
		},
	}

	cmd.Flags().StringVar(&opts.StartTime, "start", "", "Start time (ISO date string)")
	cmd.Flags().StringVar(&opts.EndTime, "end", "", "End time (ISO date string)")
	cmd.Flags().StringVar(&opts.AutomationID, "automation", "", "Filter by automation ID")
	cmdutil.AddJSONFlag(cmd, &opts.JSONOutput)

	return cmd
}

func insightsRun(opts *Options) error {
	httpClient, err := opts.Factory.HttpClient()
	if err != nil {
		return err
	}
	client := api.NewClient(httpClient, opts.Factory.BaseURL())

	result, err := queryInsights(client, opts.Org, opts.StartTime, opts.EndTime, opts.WorkspaceID, opts.AutomationID)
	if err != nil {
		return err
	}

	ios := opts.Factory.IOStreams

	// Analytics data defaults to JSON output
	return cmdutil.PrintJSON(ios.Out, result)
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

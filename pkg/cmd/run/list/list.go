package list

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/api"
	"github.com/kognitos/kog-cli/internal/tableprinter"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

type ListOptions struct {
	Org        string
	Workspace  string
	Automation string
	Filter     string
	Limit      int
	JSONOutput bool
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

func NewCmdList(f *cmdutil.Factory, runF func(*ListOptions) error) *cobra.Command {
	opts := &ListOptions{}

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List runs for an automation",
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
			return listRunE(f, opts)
		},
	}

	cmd.Flags().StringVarP(&opts.Automation, "automation", "a", "", "Automation ID (required)")
	_ = cmd.MarkFlagRequired("automation")
	cmd.Flags().StringVar(&opts.Filter, "filter", "", "Filter runs by status")
	cmd.Flags().IntVar(&opts.Limit, "limit", 0, "Maximum number of runs to list")
	cmd.Flags().BoolVar(&opts.JSONOutput, "json", false, "Output in JSON format")

	return cmd
}

func listRunE(f *cmdutil.Factory, opts *ListOptions) error {
	httpClient, err := f.HttpClient()
	if err != nil {
		return err
	}
	client := api.NewClient(httpClient, f.BaseURL())

	runs, err := listRuns(client, opts.Org, opts.Workspace, opts.Automation, opts.Filter, opts.Limit)
	if err != nil {
		return err
	}

	if opts.JSONOutput {
		return cmdutil.PrintJSON(f.IOStreams.Out, runs)
	}

	if len(runs) == 0 {
		_, _ = fmt.Fprintln(f.IOStreams.ErrOut, "No runs found.")
		return nil
	}

	tp := tableprinter.NewWithHeaders(f.IOStreams.Out, "ID", "STATUS", "CREATED_AT")
	for _, r := range runs {
		tp.AddRow(r.ID, r.Status, r.CreatedAt)
	}
	return tp.Render()
}

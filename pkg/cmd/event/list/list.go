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
	Run        string
	Agent      string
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
		Short: "List events for an agent",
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

	cmd.Flags().StringVar(&opts.Org, "org", "", "Organization ID")
	cmd.Flags().StringVar(&opts.Workspace, "workspace", "", "Workspace ID")
	cmd.Flags().StringVarP(&opts.Automation, "automation", "a", "", "Automation ID (required)")
	_ = cmd.MarkFlagRequired("automation")
	cmd.Flags().StringVarP(&opts.Run, "run", "r", "", "Run ID (required)")
	_ = cmd.MarkFlagRequired("run")
	cmd.Flags().StringVar(&opts.Agent, "agent", "", "Agent ID (required)")
	_ = cmd.MarkFlagRequired("agent")
	cmd.Flags().BoolVar(&opts.JSONOutput, "json", false, "Output in JSON format")

	return cmd
}

func listRunE(f *cmdutil.Factory, opts *ListOptions) error {
	httpClient, err := f.HttpClient()
	if err != nil {
		return err
	}
	client := api.NewClient(httpClient, f.BaseURL())

	events, err := listEvents(client, opts.Org, opts.Workspace, opts.Automation, opts.Run, opts.Agent)
	if err != nil {
		return err
	}

	if opts.JSONOutput {
		return cmdutil.PrintJSON(f.IOStreams.Out, events)
	}

	if len(events) == 0 {
		_, _ = fmt.Fprintln(f.IOStreams.ErrOut, "No events found.")
		return nil
	}

	tp := tableprinter.NewWithHeaders(f.IOStreams.Out, "ID", "TYPE", "CREATED_AT")
	for _, e := range events {
		tp.AddRow(e.ID, e.Type, e.CreatedAt)
	}
	return tp.Render()
}

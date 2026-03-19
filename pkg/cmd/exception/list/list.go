package list

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/api"
	"github.com/kognitos/kog-cli/internal/tableprinter"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

type Options struct {
	Factory    *cmdutil.Factory
	Org        string
	Workspace  string
	Filter     string
	Limit      int
	JSONOutput bool
}

func NewCmdList(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Factory: f}

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List exceptions",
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

			opts.JSONOutput, _ = cmd.Flags().GetBool("json")

			if runF != nil {
				return runF(opts)
			}
			return listRun(opts)
		},
	}

	cmd.Flags().StringVar(&opts.Filter, "filter", "", "Filter exceptions")
	cmd.Flags().IntVar(&opts.Limit, "limit", 0, "Maximum number of exceptions to list")
	cmd.Flags().Bool("json", false, "Output in JSON format")

	return cmd
}

func listRun(opts *Options) error {
	httpClient, err := opts.Factory.HttpClient()
	if err != nil {
		return err
	}
	client := api.NewClient(httpClient, opts.Factory.BaseURL())

	exceptions, err := listExceptions(client, opts.Org, opts.Workspace, opts.Filter, opts.Limit)
	if err != nil {
		return err
	}

	if opts.JSONOutput {
		return cmdutil.PrintJSON(opts.Factory.IOStreams.Out, exceptions)
	}

	if len(exceptions) == 0 {
		_, _ = fmt.Fprintln(opts.Factory.IOStreams.ErrOut, "No exceptions found.")
		return nil
	}

	tp := tableprinter.NewWithHeaders(opts.Factory.IOStreams.Out, "ID", "TYPE", "STATUS", "AUTOMATION", "CREATED_AT")
	for _, e := range exceptions {
		tp.AddRow(e.ID, e.Type, e.Status, e.AutomationID, e.CreatedAt)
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

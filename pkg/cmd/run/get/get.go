package get

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/api"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

type GetOptions struct {
	Org        string
	Workspace  string
	Automation string
	RunID      string
	Watch      bool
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

func NewCmdGet(f *cmdutil.Factory, runF func(*GetOptions) error) *cobra.Command {
	opts := &GetOptions{}

	cmd := &cobra.Command{
		Use:   "get [<run-id>]",
		Short: "Get details of a run",
		Args:  cobra.MaximumNArgs(1),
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

			if len(args) > 0 {
				opts.RunID = args[0]
			}
			if opts.RunID == "" {
				return cmdutil.FlagErrorf("--run or a run ID argument is required")
			}

			if runF != nil {
				return runF(opts)
			}
			return getRunE(f, opts)
		},
	}

	cmd.Flags().StringVarP(&opts.Automation, "automation", "a", "", "Automation ID (required)")
	_ = cmd.MarkFlagRequired("automation")
	cmd.Flags().StringVarP(&opts.RunID, "run", "r", "", "Run ID")
	cmd.Flags().BoolVar(&opts.Watch, "watch", false, "Poll every 2s until the run reaches a terminal state")
	cmd.Flags().BoolVar(&opts.JSONOutput, "json", false, "Output in JSON format")

	return cmd
}

func getRunE(f *cmdutil.Factory, opts *GetOptions) error {
	httpClient, err := f.HttpClient()
	if err != nil {
		return err
	}
	client := api.NewClient(httpClient, f.BaseURL())

	for {
		run, err := getRun(client, opts.Org, opts.Workspace, opts.Automation, opts.RunID)
		if err != nil {
			return err
		}

		if opts.JSONOutput {
			if err := cmdutil.PrintJSON(f.IOStreams.Out, run); err != nil {
				return err
			}
		} else {
			printRunDetails(f, run)
		}

		if !opts.Watch || isTerminalState(run.Status) {
			break
		}

		fmt.Fprintln(f.IOStreams.ErrOut, "Waiting...")
		time.Sleep(2 * time.Second)
	}

	return nil
}

func printRunDetails(f *cmdutil.Factory, run *Run) {
	out := f.IOStreams.Out
	fmt.Fprintf(out, "ID:         %s\n", run.ID)
	fmt.Fprintf(out, "Status:     %s\n", run.Status)
	fmt.Fprintf(out, "Created:    %s\n", run.CreatedAt)
	fmt.Fprintf(out, "Updated:    %s\n", run.UpdatedAt)
	if run.StartedAt != "" {
		fmt.Fprintf(out, "Started:    %s\n", run.StartedAt)
	}
	if run.EndedAt != "" {
		fmt.Fprintf(out, "Ended:      %s\n", run.EndedAt)
	}
}

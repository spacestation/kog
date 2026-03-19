package get

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/api"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

type GetOptions struct {
	Org        string
	Workspace  string
	Automation string
	Run        string
	Agent      string
	EventID    string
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
		Use:   "get <event-id>",
		Short: "Get details of an event",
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
				opts.EventID = args[0]
			}
			if opts.EventID == "" {
				return cmdutil.FlagErrorf("an event ID argument is required")
			}

			if runF != nil {
				return runF(opts)
			}
			return getRunE(f, opts)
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

func getRunE(f *cmdutil.Factory, opts *GetOptions) error {
	httpClient, err := f.HttpClient()
	if err != nil {
		return err
	}
	client := api.NewClient(httpClient, f.BaseURL())

	event, err := getEvent(client, opts.Org, opts.Workspace, opts.Automation, opts.Run, opts.Agent, opts.EventID)
	if err != nil {
		return err
	}

	if opts.JSONOutput {
		return cmdutil.PrintJSON(f.IOStreams.Out, event)
	}

	printEventDetails(f, event)
	return nil
}

func printEventDetails(f *cmdutil.Factory, event *Event) {
	out := f.IOStreams.Out
	fmt.Fprintf(out, "ID:         %s\n", event.ID)
	fmt.Fprintf(out, "Type:       %s\n", event.Type)
	fmt.Fprintf(out, "Created:    %s\n", event.CreatedAt)
	if event.Message != "" {
		fmt.Fprintf(out, "Message:    %s\n", event.Message)
	}
}

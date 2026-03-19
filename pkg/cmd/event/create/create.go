package create

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/api"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

type CreateOptions struct {
	Org        string
	Workspace  string
	Automation string
	Run        string
	Agent      string
	Message    string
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

func NewCmdCreate(f *cmdutil.Factory, runF func(*CreateOptions) error) *cobra.Command {
	opts := &CreateOptions{}

	cmd := &cobra.Command{
		Use:   "create [<message>]",
		Short: "Create an event (send a user message)",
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

			if len(args) > 0 && opts.Message == "" {
				opts.Message = args[0]
			}
			if opts.Message == "" {
				return cmdutil.FlagErrorf("--message or a message argument is required")
			}

			if runF != nil {
				return runF(opts)
			}
			return createRunE(f, opts)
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
	cmd.Flags().StringVarP(&opts.Message, "message", "m", "", "Message to send")
	cmd.Flags().BoolVar(&opts.JSONOutput, "json", false, "Output in JSON format")

	return cmd
}

func createRunE(f *cmdutil.Factory, opts *CreateOptions) error {
	httpClient, err := f.HttpClient()
	if err != nil {
		return err
	}
	client := api.NewClient(httpClient, f.BaseURL())

	event, err := createEvent(client, opts.Org, opts.Workspace, opts.Automation, opts.Run, opts.Agent, opts.Message)
	if err != nil {
		return err
	}

	if opts.JSONOutput {
		return cmdutil.PrintJSON(f.IOStreams.Out, event)
	}

	printEventCreated(f, event)
	return nil
}

func printEventCreated(f *cmdutil.Factory, event *Event) {
	out := f.IOStreams.Out
	_, _ = fmt.Fprintf(out, "Event created: %s\n", event.ID)
}

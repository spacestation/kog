package get

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/api"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

type Options struct {
	Factory     *cmdutil.Factory
	Org         string
	Workspace   string
	ExceptionID string
	JSONOutput  bool
}

func NewCmdGet(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Factory: f}

	cmd := &cobra.Command{
		Use:   "get <exception-id>",
		Short: "Get details of an exception",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			opts.ExceptionID = args[0]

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
			return getRun(opts)
		},
	}

	return cmd
}

func getRun(opts *Options) error {
	httpClient, err := opts.Factory.HttpClient()
	if err != nil {
		return err
	}
	client := api.NewClient(httpClient, opts.Factory.BaseURL())

	exc, err := getException(client, opts.Org, opts.Workspace, opts.ExceptionID)
	if err != nil {
		return err
	}

	out := opts.Factory.IOStreams.Out

	if opts.JSONOutput {
		return cmdutil.PrintJSON(out, exc)
	}

	fmt.Fprintf(out, "ID:         %s\n", exc.ID)
	fmt.Fprintf(out, "Type:       %s\n", exc.Type)
	fmt.Fprintf(out, "Status:     %s\n", exc.Status)
	fmt.Fprintf(out, "Automation: %s\n", exc.AutomationID)
	fmt.Fprintf(out, "Message:    %s\n", exc.Message)
	fmt.Fprintf(out, "Created:    %s\n", exc.CreatedAt)
	fmt.Fprintf(out, "Updated:    %s\n", exc.UpdatedAt)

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

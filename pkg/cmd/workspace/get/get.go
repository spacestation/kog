package get

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/api"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

type Options struct {
	Factory    *cmdutil.Factory
	Org        string
	Workspace  string
	JSONOutput bool
}

func NewCmdGet(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Factory: f}

	cmd := &cobra.Command{
		Use:   "get [<workspace-id>]",
		Short: "Get details of a workspace",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var err error
			opts.Org, err = resolveOrg(cmd, f)
			if err != nil {
				return err
			}

			if len(args) > 0 {
				opts.Workspace = args[0]
			}
			if opts.Workspace == "" {
				opts.Workspace, err = resolveWorkspace(cmd, f)
				if err != nil {
					return err
				}
			}

			if runF != nil {
				return runF(opts)
			}
			return getRun(opts)
		},
	}

	cmdutil.AddJSONFlag(cmd, &opts.JSONOutput)

	return cmd
}

func getRun(opts *Options) error {
	httpClient, err := opts.Factory.HttpClient()
	if err != nil {
		return err
	}
	client := api.NewClient(httpClient, opts.Factory.BaseURL())

	ws, err := getWorkspace(client, opts.Org, opts.Workspace)
	if err != nil {
		return err
	}

	ios := opts.Factory.IOStreams

	if opts.JSONOutput {
		return cmdutil.PrintJSON(ios.Out, ws)
	}

	fmt.Fprintf(ios.Out, "ID:          %s\n", ws.ID)
	fmt.Fprintf(ios.Out, "Name:        %s\n", ws.Name)
	fmt.Fprintf(ios.Out, "Description: %s\n", ws.Description)
	fmt.Fprintf(ios.Out, "Created:     %s\n", ws.CreatedAt)
	fmt.Fprintf(ios.Out, "Updated:     %s\n", ws.UpdatedAt)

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

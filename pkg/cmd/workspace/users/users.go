package users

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
	OrderBy    string
	JSONOutput bool
}

func NewCmdUsers(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Factory: f}

	cmd := &cobra.Command{
		Use:   "users",
		Short: "List users in a workspace",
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
			return usersRun(opts)
		},
	}

	cmd.Flags().StringVar(&opts.Filter, "filter", "", "Filter users by name or email")
	cmd.Flags().StringVar(&opts.OrderBy, "order-by", "", "Order results by field (e.g. name, email)")
	cmdutil.AddJSONFlag(cmd, &opts.JSONOutput)

	return cmd
}

func usersRun(opts *Options) error {
	httpClient, err := opts.Factory.HttpClient()
	if err != nil {
		return err
	}
	client := api.NewClient(httpClient, opts.Factory.BaseURL())

	userList, err := listWorkspaceUsers(client, opts.Org, opts.Workspace, opts.Filter, opts.OrderBy)
	if err != nil {
		return err
	}

	ios := opts.Factory.IOStreams

	if opts.JSONOutput {
		return cmdutil.PrintJSON(ios.Out, userList)
	}

	if len(userList) == 0 {
		fmt.Fprintln(ios.Out, "No users found.")
		return nil
	}

	tp := tableprinter.NewWithHeaders(ios.Out, "ID", "NAME", "EMAIL", "ROLE")
	for _, u := range userList {
		tp.AddRow(u.ID, u.Name, u.Email, u.Role)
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

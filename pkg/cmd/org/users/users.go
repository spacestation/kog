package users

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/internal/tableprinter"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

type Options struct {
	Factory    *cmdutil.Factory
	Org        string
	Filter     string
	OrderBy    string
	Limit      int
	JSONOutput bool
}

func NewCmdUsers(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Factory: f}

	cmd := &cobra.Command{
		Use:   "users",
		Short: "List organization users",
		RunE: func(cmd *cobra.Command, args []string) error {
			org, err := resolveOrg(cmd, f)
			if err != nil {
				return err
			}
			opts.Org = org

			if runF != nil {
				return runF(opts)
			}
			return usersRun(opts)
		},
	}

	cmd.Flags().StringVar(&opts.Org, "org", "", "Organization ID")
	cmd.Flags().StringVar(&opts.Filter, "filter", "", "Filter expression")
	cmd.Flags().StringVar(&opts.OrderBy, "order-by", "", "Order by field")
	cmd.Flags().IntVar(&opts.Limit, "limit", 0, "Maximum number of results")
	cmdutil.AddJSONFlag(cmd, &opts.JSONOutput)

	return cmd
}

func usersRun(opts *Options) error {
	httpClient, err := opts.Factory.HttpClient()
	if err != nil {
		return err
	}

	baseURL := opts.Factory.BaseURL()
	users, err := fetchUsers(httpClient, baseURL, opts.Org, opts.Filter, opts.OrderBy, opts.Limit)
	if err != nil {
		return err
	}

	ios := opts.Factory.IOStreams

	if opts.JSONOutput {
		return cmdutil.PrintJSON(ios.Out, users)
	}

	if len(users) == 0 {
		fmt.Fprintln(ios.Out, "No users found.")
		return nil
	}

	tp := tableprinter.NewWithHeaders(ios.Out, "ID", "NAME", "EMAIL", "ROLE")
	for _, u := range users {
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

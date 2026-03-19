package roles

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/internal/tableprinter"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

type Options struct {
	Factory    *cmdutil.Factory
	Org        string
	JSONOutput bool
}

func NewCmdRoles(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Factory: f}

	cmd := &cobra.Command{
		Use:   "roles",
		Short: "List organization roles",
		RunE: func(cmd *cobra.Command, args []string) error {
			org, err := resolveOrg(cmd, f)
			if err != nil {
				return err
			}
			opts.Org = org

			if runF != nil {
				return runF(opts)
			}
			return rolesRun(opts)
		},
	}

	cmd.Flags().StringVar(&opts.Org, "org", "", "Organization ID")
	cmdutil.AddJSONFlag(cmd, &opts.JSONOutput)

	return cmd
}

func rolesRun(opts *Options) error {
	httpClient, err := opts.Factory.HttpClient()
	if err != nil {
		return err
	}

	baseURL := opts.Factory.BaseURL()
	roles, err := fetchRoles(httpClient, baseURL, opts.Org)
	if err != nil {
		return err
	}

	ios := opts.Factory.IOStreams

	if opts.JSONOutput {
		return cmdutil.PrintJSON(ios.Out, roles)
	}

	if len(roles) == 0 {
		fmt.Fprintln(ios.Out, "No roles found.")
		return nil
	}

	tp := tableprinter.NewWithHeaders(ios.Out, "ID", "NAME")
	for _, r := range roles {
		tp.AddRow(r.ID, r.Name)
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

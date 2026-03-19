package get

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

type Options struct {
	Factory    *cmdutil.Factory
	Org        string
	JSONOutput bool
}

func NewCmdGet(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Factory: f}

	cmd := &cobra.Command{
		Use:   "get",
		Short: "Get organization details",
		RunE: func(cmd *cobra.Command, args []string) error {
			org, err := resolveOrg(cmd, f)
			if err != nil {
				return err
			}
			opts.Org = org

			if runF != nil {
				return runF(opts)
			}
			return getRun(opts)
		},
	}

	cmd.Flags().StringVar(&opts.Org, "org", "", "Organization ID")
	cmdutil.AddJSONFlag(cmd, &opts.JSONOutput)

	return cmd
}

func getRun(opts *Options) error {
	httpClient, err := opts.Factory.HttpClient()
	if err != nil {
		return err
	}

	baseURL := opts.Factory.BaseURL()
	org, err := fetchOrganization(httpClient, baseURL, opts.Org)
	if err != nil {
		return err
	}

	ios := opts.Factory.IOStreams

	if opts.JSONOutput {
		return cmdutil.PrintJSON(ios.Out, org)
	}

	fmt.Fprintf(ios.Out, "ID:    %s\n", org.ID)
	fmt.Fprintf(ios.Out, "Name:  %s\n", org.Name)
	if org.Description != "" {
		fmt.Fprintf(ios.Out, "Desc:  %s\n", org.Description)
	}
	if org.CreatedAt != "" {
		fmt.Fprintf(ios.Out, "Created: %s\n", org.CreatedAt)
	}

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

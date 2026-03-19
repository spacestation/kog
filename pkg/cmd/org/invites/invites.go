package invites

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
	JSONOutput bool
}

func NewCmdInvites(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Factory: f}

	cmd := &cobra.Command{
		Use:   "invites",
		Short: "List organization user invites",
		RunE: func(cmd *cobra.Command, args []string) error {
			org, err := resolveOrg(cmd, f)
			if err != nil {
				return err
			}
			opts.Org = org

			if runF != nil {
				return runF(opts)
			}
			return invitesRun(opts)
		},
	}

	cmd.Flags().StringVar(&opts.Org, "org", "", "Organization ID")
	cmdutil.AddJSONFlag(cmd, &opts.JSONOutput)

	return cmd
}

func invitesRun(opts *Options) error {
	httpClient, err := opts.Factory.HttpClient()
	if err != nil {
		return err
	}

	client := api.NewClient(httpClient, opts.Factory.BaseURL())

	inviteList, err := listInvites(client, opts.Org)
	if err != nil {
		return err
	}

	ios := opts.Factory.IOStreams

	if opts.JSONOutput {
		return cmdutil.PrintJSON(ios.Out, inviteList)
	}

	if len(inviteList) == 0 {
		fmt.Fprintln(ios.Out, "No pending invites found.")
		return nil
	}

	tp := tableprinter.NewWithHeaders(ios.Out, "INVITATION_ID", "EMAIL")
	for _, inv := range inviteList {
		tp.AddRow(inv.InvitationID, inv.Email)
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

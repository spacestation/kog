package invitations

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/api"
	"github.com/kognitos/kog-cli/internal/tableprinter"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

type Options struct {
	Factory      *cmdutil.Factory
	Org          string
	InvitationID string
	JSONOutput   bool
}

func NewCmdInvitations(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Factory: f}

	cmd := &cobra.Command{
		Use:   "invitation <invitation-id>",
		Short: "Get an organization invitation",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			org, err := resolveOrg(cmd, f)
			if err != nil {
				return err
			}
			opts.Org = org
			opts.InvitationID = args[0]

			if runF != nil {
				return runF(opts)
			}
			return invitationsRun(opts)
		},
	}

	cmd.Flags().StringVar(&opts.Org, "org", "", "Organization ID")
	cmdutil.AddJSONFlag(cmd, &opts.JSONOutput)

	return cmd
}

func invitationsRun(opts *Options) error {
	httpClient, err := opts.Factory.HttpClient()
	if err != nil {
		return err
	}

	client := api.NewClient(httpClient, opts.Factory.BaseURL())

	inv, err := getInvitation(client, opts.Org, opts.InvitationID)
	if err != nil {
		return err
	}

	ios := opts.Factory.IOStreams

	if opts.JSONOutput {
		return cmdutil.PrintJSON(ios.Out, inv)
	}

	tp := tableprinter.NewWithHeaders(ios.Out, "NAME", "ORG", "WORKSPACE", "ACCEPTED", "ROLES")
	roles := fmt.Sprintf("%v", inv.Roles)
	tp.AddRow(inv.Name, inv.OrgDisplayName, inv.WorkspaceDisplayName, fmt.Sprintf("%v", inv.IsAccepted), roles)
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

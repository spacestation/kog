package org

import (
	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/pkg/cmd/org/get"
	"github.com/kognitos/kog-cli/pkg/cmd/org/invitations"
	"github.com/kognitos/kog-cli/pkg/cmd/org/invites"
	"github.com/kognitos/kog-cli/pkg/cmd/org/list"
	"github.com/kognitos/kog-cli/pkg/cmd/org/roles"
	"github.com/kognitos/kog-cli/pkg/cmd/org/users"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

func NewCmdOrg(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "org <command>",
		Short: "Manage organizations",
	}

	cmd.AddCommand(list.NewCmdList(f, nil))
	cmd.AddCommand(get.NewCmdGet(f, nil))
	cmd.AddCommand(users.NewCmdUsers(f, nil))
	cmd.AddCommand(roles.NewCmdRoles(f, nil))
	cmd.AddCommand(invitations.NewCmdInvitations(f, nil))
	cmd.AddCommand(invites.NewCmdInvites(f, nil))

	return cmd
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

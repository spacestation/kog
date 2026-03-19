package workspace

import (
	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/pkg/cmd/workspace/get"
	wsinvites "github.com/kognitos/kog-cli/pkg/cmd/workspace/invites"
	"github.com/kognitos/kog-cli/pkg/cmd/workspace/list"
	"github.com/kognitos/kog-cli/pkg/cmd/workspace/mine"
	"github.com/kognitos/kog-cli/pkg/cmd/workspace/users"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

func NewCmdWorkspace(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "workspace <command>",
		Short: "Manage workspaces",
	}

	cmd.AddCommand(list.NewCmdList(f, nil))
	cmd.AddCommand(get.NewCmdGet(f, nil))
	cmd.AddCommand(users.NewCmdUsers(f, nil))
	cmd.AddCommand(wsinvites.NewCmdInvites(f, nil))
	cmd.AddCommand(mine.NewCmdMine(f, nil))

	return cmd
}

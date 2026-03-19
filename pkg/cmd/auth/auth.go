package auth

import (
	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/pkg/cmd/auth/login"
	"github.com/kognitos/kog-cli/pkg/cmd/auth/logout"
	"github.com/kognitos/kog-cli/pkg/cmd/auth/status"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

func NewCmdAuth(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth <command>",
		Short: "Authenticate with Kognitos",
	}

	cmd.AddCommand(login.NewCmdLogin(f, nil))
	cmd.AddCommand(logout.NewCmdLogout(f, nil))
	cmd.AddCommand(status.NewCmdStatus(f, nil))

	return cmd
}

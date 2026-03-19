package automation

import (
	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/pkg/cmd/automation/get"
	"github.com/kognitos/kog-cli/pkg/cmd/automation/invoke"
	"github.com/kognitos/kog-cli/pkg/cmd/automation/revisions"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

func NewCmdAutomation(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "automation <command>",
		Short: "Manage automations",
	}

	cmd.AddCommand(get.NewCmdGet(f, nil))
	cmd.AddCommand(invoke.NewCmdInvoke(f, nil))
	cmd.AddCommand(revisions.NewCmdRevisions(f, nil))

	return cmd
}

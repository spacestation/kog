package automation

import (
	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/pkg/cmd/automation/connections"
	"github.com/kognitos/kog-cli/pkg/cmd/automation/createtrigger"
	"github.com/kognitos/kog-cli/pkg/cmd/automation/deleteconnection"
	"github.com/kognitos/kog-cli/pkg/cmd/automation/deleteschedule"
	"github.com/kognitos/kog-cli/pkg/cmd/automation/get"
	"github.com/kognitos/kog-cli/pkg/cmd/automation/invoke"
	"github.com/kognitos/kog-cli/pkg/cmd/automation/list"
	"github.com/kognitos/kog-cli/pkg/cmd/automation/revisions"
	"github.com/kognitos/kog-cli/pkg/cmd/automation/triggers"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

func NewCmdAutomation(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "automation <command>",
		Short: "Manage automations",
	}

	cmd.AddCommand(list.NewCmdList(f, nil))
	cmd.AddCommand(get.NewCmdGet(f, nil))
	cmd.AddCommand(invoke.NewCmdInvoke(f, nil))
	cmd.AddCommand(revisions.NewCmdRevisions(f, nil))
	cmd.AddCommand(triggers.NewCmdTriggers(f, nil))
	cmd.AddCommand(createtrigger.NewCmdCreateTrigger(f, nil))
	cmd.AddCommand(deleteschedule.NewCmdDeleteSchedule(f, nil))
	cmd.AddCommand(connections.NewCmdConnections(f, nil))
	cmd.AddCommand(deleteconnection.NewCmdDeleteConnection(f, nil))

	return cmd
}

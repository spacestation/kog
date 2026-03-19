package dashboard

import (
	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/pkg/cmd/dashboard/estimates"
	"github.com/kognitos/kog-cli/pkg/cmd/dashboard/insights"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

func NewCmdDashboard(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "dashboard <command>",
		Short: "Dashboard analytics and estimates",
	}

	cmd.AddCommand(insights.NewCmdInsights(f, nil))
	cmd.AddCommand(estimates.NewCmdEstimates(f, nil))

	return cmd
}

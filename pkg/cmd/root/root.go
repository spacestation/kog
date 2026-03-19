package root

import (
	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/internal/build"
	"github.com/kognitos/kog-cli/pkg/cmd/auth"
	"github.com/kognitos/kog-cli/pkg/cmd/automation"
	"github.com/kognitos/kog-cli/pkg/cmd/book"
	"github.com/kognitos/kog-cli/pkg/cmd/dashboard"
	"github.com/kognitos/kog-cli/pkg/cmd/event"
	"github.com/kognitos/kog-cli/pkg/cmd/exception"
	"github.com/kognitos/kog-cli/pkg/cmd/file"
	"github.com/kognitos/kog-cli/pkg/cmd/org"
	"github.com/kognitos/kog-cli/pkg/cmd/run"
	"github.com/kognitos/kog-cli/pkg/cmd/workspace"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

func NewCmdRoot(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:           "kog <command> <subcommand> [flags]",
		Short:         "Kognitos CLI",
		Long:          "Work with Kognitos from the command line.",
		SilenceErrors: true,
		SilenceUsage:  true,
		Version:       build.Version,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if cmdutil.IsAuthCheckEnabled(cmd) {
				return cmdutil.CheckAuth(f)
			}
			return nil
		},
	}

	// Global persistent flags
	cmd.PersistentFlags().StringP("org", "o", "", "Organization ID (env: KOG_ORG)")
	cmd.PersistentFlags().StringP("workspace", "w", "", "Workspace ID (env: KOG_WORKSPACE)")
	cmd.PersistentFlags().Bool("json", false, "Output in JSON format")
	cmd.PersistentFlags().Bool("no-color", false, "Disable color output")

	// Version command
	cmd.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Print the version number",
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Printf("kog version %s", build.Version)
			if build.Date != "" {
				cmd.Printf(" (%s)", build.Date)
			}
			cmd.Println()
		},
	})

	// Completion command
	cmd.AddCommand(&cobra.Command{
		Use:   "completion [bash|zsh|fish|powershell]",
		Short: "Generate shell completion scripts",
		Args:  cobra.ExactArgs(1),
		ValidArgs: []string{"bash", "zsh", "fish", "powershell"},
		RunE: func(cmd *cobra.Command, args []string) error {
			switch args[0] {
			case "bash":
				return cmd.Root().GenBashCompletion(f.IOStreams.Out)
			case "zsh":
				return cmd.Root().GenZshCompletion(f.IOStreams.Out)
			case "fish":
				return cmd.Root().GenFishCompletion(f.IOStreams.Out, true)
			case "powershell":
				return cmd.Root().GenPowerShellCompletionWithDesc(f.IOStreams.Out)
			}
			return nil
		},
	})

	// Subcommands
	cmd.AddCommand(auth.NewCmdAuth(f))
	cmd.AddCommand(org.NewCmdOrg(f))
	cmd.AddCommand(workspace.NewCmdWorkspace(f))
	cmd.AddCommand(automation.NewCmdAutomation(f))
	cmd.AddCommand(run.NewCmdRun(f))
	cmd.AddCommand(file.NewCmdFile(f))
	cmd.AddCommand(exception.NewCmdException(f))
	cmd.AddCommand(book.NewCmdBook(f))
	cmd.AddCommand(dashboard.NewCmdDashboard(f))
	cmd.AddCommand(event.NewCmdEvent(f))

	return cmd
}

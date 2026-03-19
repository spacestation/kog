package run

import (
	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/pkg/cmd/run/archive"
	"github.com/kognitos/kog-cli/pkg/cmd/run/cont"
	"github.com/kognitos/kog-cli/pkg/cmd/run/get"
	"github.com/kognitos/kog-cli/pkg/cmd/run/list"
	"github.com/kognitos/kog-cli/pkg/cmd/run/pause"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

func NewCmdRun(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "run <command>",
		Short: "Manage automation runs",
	}

	cmd.AddCommand(list.NewCmdList(f, nil))
	cmd.AddCommand(get.NewCmdGet(f, nil))
	cmd.AddCommand(pause.NewCmdPause(f, nil))
	cmd.AddCommand(cont.NewCmdContinue(f, nil))
	cmd.AddCommand(archive.NewCmdArchive(f, nil))

	return cmd
}

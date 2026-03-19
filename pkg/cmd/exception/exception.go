package exception

import (
	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/pkg/cmd/exception/count"
	"github.com/kognitos/kog-cli/pkg/cmd/exception/get"
	"github.com/kognitos/kog-cli/pkg/cmd/exception/list"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

func NewCmdException(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "exception <command>",
		Short: "Manage exceptions",
	}

	cmd.AddCommand(list.NewCmdList(f, nil))
	cmd.AddCommand(get.NewCmdGet(f, nil))
	cmd.AddCommand(count.NewCmdCount(f, nil))

	return cmd
}

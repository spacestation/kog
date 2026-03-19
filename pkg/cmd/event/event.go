package event

import (
	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/pkg/cmd/event/create"
	"github.com/kognitos/kog-cli/pkg/cmd/event/get"
	"github.com/kognitos/kog-cli/pkg/cmd/event/list"
	"github.com/kognitos/kog-cli/pkg/cmd/event/stream"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

func NewCmdEvent(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "event <command>",
		Short: "Manage agent events",
	}

	cmd.AddCommand(list.NewCmdList(f, nil))
	cmd.AddCommand(get.NewCmdGet(f, nil))
	cmd.AddCommand(stream.NewCmdStream(f, nil))
	cmd.AddCommand(create.NewCmdCreate(f, nil))

	return cmd
}

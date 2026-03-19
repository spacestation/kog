package book

import (
	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/pkg/cmd/book/concepts"
	"github.com/kognitos/kog-cli/pkg/cmd/book/get"
	"github.com/kognitos/kog-cli/pkg/cmd/book/list"
	"github.com/kognitos/kog-cli/pkg/cmd/book/procedures"
	"github.com/kognitos/kog-cli/pkg/cmd/book/versions"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

func NewCmdBook(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "book <command>",
		Short: "Manage books",
	}

	cmd.AddCommand(list.NewCmdList(f, nil))
	cmd.AddCommand(get.NewCmdGet(f, nil))
	cmd.AddCommand(versions.NewCmdVersions(f, nil))
	cmd.AddCommand(procedures.NewCmdProcedures(f, nil))
	cmd.AddCommand(concepts.NewCmdConcepts(f, nil))

	return cmd
}

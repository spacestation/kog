package list

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/api"
	"github.com/kognitos/kog-cli/internal/tableprinter"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

type Options struct {
	Factory    *cmdutil.Factory
	Latest     bool
	Workspace  string
	JSONOutput bool
}

func NewCmdList(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Factory: f}

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List books",
		RunE: func(cmd *cobra.Command, args []string) error {
			if runF != nil {
				return runF(opts)
			}
			return listRun(opts)
		},
	}

	cmd.Flags().BoolVar(&opts.Latest, "latest", false, "List only the latest version of each book")
	cmd.Flags().StringVar(&opts.Workspace, "workspace", "", "List books in a specific workspace")
	cmdutil.AddJSONFlag(cmd, &opts.JSONOutput)

	return cmd
}

func listRun(opts *Options) error {
	httpClient, err := opts.Factory.HttpClient()
	if err != nil {
		return err
	}
	client := api.NewClient(httpClient, opts.Factory.BaseURL())

	books, err := fetchBooks(client, opts.Latest, opts.Workspace)
	if err != nil {
		return err
	}

	ios := opts.Factory.IOStreams

	if opts.JSONOutput {
		return cmdutil.PrintJSON(ios.Out, books)
	}

	if len(books) == 0 {
		fmt.Fprintln(ios.Out, "No books found.")
		return nil
	}

	tp := tableprinter.NewWithHeaders(ios.Out, "NAME", "VERSION", "DESCRIPTION")
	for _, b := range books {
		tp.AddRow(b.Name, b.Version, b.Description)
	}
	return tp.Render()
}

package versions

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/api"
	"github.com/kognitos/kog-cli/internal/tableprinter"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

type Options struct {
	Factory    *cmdutil.Factory
	Name       string
	JSONOutput bool
}

func NewCmdVersions(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Factory: f}

	cmd := &cobra.Command{
		Use:   "versions <name>",
		Short: "List versions of a book",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			opts.Name = args[0]

			if runF != nil {
				return runF(opts)
			}
			return versionsRun(opts)
		},
	}

	cmdutil.AddJSONFlag(cmd, &opts.JSONOutput)

	return cmd
}

func versionsRun(opts *Options) error {
	httpClient, err := opts.Factory.HttpClient()
	if err != nil {
		return err
	}
	client := api.NewClient(httpClient, opts.Factory.BaseURL())

	versions, err := fetchVersions(client, opts.Name)
	if err != nil {
		return err
	}

	ios := opts.Factory.IOStreams

	if opts.JSONOutput {
		return cmdutil.PrintJSON(ios.Out, versions)
	}

	if len(versions) == 0 {
		fmt.Fprintln(ios.Out, "No versions found.")
		return nil
	}

	tp := tableprinter.NewWithHeaders(ios.Out, "VERSION", "CREATED_AT")
	for _, v := range versions {
		tp.AddRow(v.Version, v.CreatedAt)
	}
	return tp.Render()
}

package concepts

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
	Version    string
	JSONOutput bool
}

func NewCmdConcepts(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Factory: f}

	cmd := &cobra.Command{
		Use:   "concepts <name>",
		Short: "List concepts of a book",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			opts.Name = args[0]

			if opts.Version == "" {
				return cmdutil.FlagErrorf("--version is required")
			}

			if runF != nil {
				return runF(opts)
			}
			return conceptsRun(opts)
		},
	}

	cmd.Flags().StringVar(&opts.Version, "version", "", "Book version (required)")
	cmdutil.AddJSONFlag(cmd, &opts.JSONOutput)

	return cmd
}

func conceptsRun(opts *Options) error {
	httpClient, err := opts.Factory.HttpClient()
	if err != nil {
		return err
	}
	client := api.NewClient(httpClient, opts.Factory.BaseURL())

	concepts, err := fetchConcepts(client, opts.Name, opts.Version)
	if err != nil {
		return err
	}

	ios := opts.Factory.IOStreams

	if opts.JSONOutput {
		return cmdutil.PrintJSON(ios.Out, concepts)
	}

	if len(concepts) == 0 {
		fmt.Fprintln(ios.Out, "No concepts found.")
		return nil
	}

	tp := tableprinter.NewWithHeaders(ios.Out, "NAME", "DESCRIPTION")
	for _, c := range concepts {
		tp.AddRow(c.Name, c.Description)
	}
	return tp.Render()
}

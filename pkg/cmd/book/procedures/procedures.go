package procedures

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

func NewCmdProcedures(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Factory: f}

	cmd := &cobra.Command{
		Use:   "procedures <name>",
		Short: "List procedures of a book",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			opts.Name = args[0]

			if opts.Version == "" {
				return cmdutil.FlagErrorf("--version is required")
			}

			if runF != nil {
				return runF(opts)
			}
			return proceduresRun(opts)
		},
	}

	cmd.Flags().StringVar(&opts.Version, "version", "", "Book version (required)")
	cmdutil.AddJSONFlag(cmd, &opts.JSONOutput)

	return cmd
}

func proceduresRun(opts *Options) error {
	httpClient, err := opts.Factory.HttpClient()
	if err != nil {
		return err
	}
	client := api.NewClient(httpClient, opts.Factory.BaseURL())

	procs, err := fetchProcedures(client, opts.Name, opts.Version)
	if err != nil {
		return err
	}

	ios := opts.Factory.IOStreams

	if opts.JSONOutput {
		return cmdutil.PrintJSON(ios.Out, procs)
	}

	if len(procs) == 0 {
		fmt.Fprintln(ios.Out, "No procedures found.")
		return nil
	}

	tp := tableprinter.NewWithHeaders(ios.Out, "NAME", "DESCRIPTION")
	for _, p := range procs {
		tp.AddRow(p.Name, p.Description)
	}
	return tp.Render()
}

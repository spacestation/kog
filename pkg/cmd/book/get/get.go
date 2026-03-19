package get

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/api"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

type Options struct {
	Factory    *cmdutil.Factory
	Name       string
	Version    string
	JSONOutput bool
}

func NewCmdGet(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Factory: f}

	cmd := &cobra.Command{
		Use:   "get <name>",
		Short: "Get details of a book",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			opts.Name = args[0]

			if opts.Version == "" {
				return cmdutil.FlagErrorf("--version is required")
			}

			if runF != nil {
				return runF(opts)
			}
			return getRun(opts)
		},
	}

	cmd.Flags().StringVar(&opts.Version, "version", "", "Book version (required)")
	cmdutil.AddJSONFlag(cmd, &opts.JSONOutput)

	return cmd
}

func getRun(opts *Options) error {
	httpClient, err := opts.Factory.HttpClient()
	if err != nil {
		return err
	}
	client := api.NewClient(httpClient, opts.Factory.BaseURL())

	book, err := getBook(client, opts.Name, opts.Version)
	if err != nil {
		return err
	}

	ios := opts.Factory.IOStreams

	if opts.JSONOutput {
		return cmdutil.PrintJSON(ios.Out, book)
	}

	fmt.Fprintf(ios.Out, "Name:        %s\n", book.Name)
	fmt.Fprintf(ios.Out, "Version:     %s\n", book.Version)
	fmt.Fprintf(ios.Out, "Description: %s\n", book.Description)
	fmt.Fprintf(ios.Out, "Created:     %s\n", book.CreatedAt)
	fmt.Fprintf(ios.Out, "Updated:     %s\n", book.UpdatedAt)

	return nil
}

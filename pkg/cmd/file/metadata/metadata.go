package metadata

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

type Options struct {
	Factory *cmdutil.Factory
	Org     string
	FileID  string
	JSON    bool
}

func NewCmdMetadata(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Factory: f}

	cmd := &cobra.Command{
		Use:   "metadata",
		Short: "Get file metadata",
		RunE: func(cmd *cobra.Command, args []string) error {
			org, err := resolveOrg(cmd, f)
			if err != nil {
				return err
			}
			opts.Org = org

			if opts.FileID == "" {
				return cmdutil.FlagErrorf("--file is required")
			}

			opts.JSON, _ = cmd.Flags().GetBool("json")

			if runF != nil {
				return runF(opts)
			}
			return metadataRun(opts)
		},
	}

	cmd.Flags().StringVar(&opts.FileID, "file", "", "File ID (required)")

	return cmd
}

func resolveOrg(cmd *cobra.Command, f *cmdutil.Factory) (string, error) {
	org, _ := cmd.Flags().GetString("org")
	if org != "" {
		return org, nil
	}
	cfg, err := f.Config()
	if err != nil {
		return "", err
	}
	if o := cfg.Organization(); o != "" {
		return o, nil
	}
	return "", cmdutil.FlagErrorf("--org is required")
}

func metadataRun(opts *Options) error {
	httpClient, err := opts.Factory.HttpClient()
	if err != nil {
		return err
	}

	baseURL := opts.Factory.BaseURL()
	ios := opts.Factory.IOStreams

	result, err := getMetadata(httpClient, baseURL, opts.Org, opts.FileID)
	if err != nil {
		return err
	}

	if opts.JSON {
		return cmdutil.PrintJSON(ios.Out, result)
	}

	fmt.Fprintf(ios.Out, "File metadata:\n")
	for k, v := range result {
		fmt.Fprintf(ios.Out, "  %s: %v\n", k, v)
	}

	return nil
}

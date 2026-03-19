package download

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

type Options struct {
	Factory *cmdutil.Factory
	Org     string
	FileID  string
	Output  string
}

func NewCmdDownload(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Factory: f}

	cmd := &cobra.Command{
		Use:   "download",
		Short: "Download a file from an organization",
		RunE: func(cmd *cobra.Command, args []string) error {
			org, err := resolveOrg(cmd, f)
			if err != nil {
				return err
			}
			opts.Org = org

			if opts.FileID == "" {
				return cmdutil.FlagErrorf("--file is required")
			}

			if runF != nil {
				return runF(opts)
			}
			return downloadRun(opts)
		},
	}

	cmd.Flags().StringVar(&opts.FileID, "file", "", "File ID to download (required)")
	cmd.Flags().StringVarP(&opts.Output, "output", "o", "", "Output file path (defaults to stdout)")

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

func downloadRun(opts *Options) error {
	httpClient, err := opts.Factory.HttpClient()
	if err != nil {
		return err
	}

	baseURL := opts.Factory.BaseURL()
	ios := opts.Factory.IOStreams

	if opts.Output != "" {
		f, err := os.Create(opts.Output)
		if err != nil {
			return fmt.Errorf("failed to create output file: %w", err)
		}
		defer f.Close()

		if err := downloadFile(httpClient, baseURL, opts.Org, opts.FileID, f); err != nil {
			return err
		}
		fmt.Fprintf(ios.ErrOut, "Downloaded to %s\n", opts.Output)
		return nil
	}

	return downloadFile(httpClient, baseURL, opts.Org, opts.FileID, ios.Out)
}

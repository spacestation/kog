package delete

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

type Options struct {
	Factory *cmdutil.Factory
	Org     string
	FileID  string
}

func NewCmdDelete(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Factory: f}

	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete a file from an organization",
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
			return deleteRun(opts)
		},
	}

	cmd.Flags().StringVar(&opts.FileID, "file", "", "File ID to delete (required)")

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

func deleteRun(opts *Options) error {
	httpClient, err := opts.Factory.HttpClient()
	if err != nil {
		return err
	}

	baseURL := opts.Factory.BaseURL()
	ios := opts.Factory.IOStreams

	if err := deleteFile(httpClient, baseURL, opts.Org, opts.FileID); err != nil {
		return err
	}

	fmt.Fprintf(ios.Out, "File %s deleted successfully\n", opts.FileID)
	return nil
}

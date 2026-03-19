package upload

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

type Options struct {
	Factory  *cmdutil.Factory
	FilePath string
	Org      string
	JSON     bool
}

func NewCmdUpload(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Factory: f}

	cmd := &cobra.Command{
		Use:   "upload <file>",
		Short: "Upload a file to an organization",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			opts.FilePath = args[0]

			org, err := resolveOrg(cmd, f)
			if err != nil {
				return err
			}
			opts.Org = org

			opts.JSON, _ = cmd.Flags().GetBool("json")

			if runF != nil {
				return runF(opts)
			}
			return uploadRun(opts)
		},
	}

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

func uploadRun(opts *Options) error {
	httpClient, err := opts.Factory.HttpClient()
	if err != nil {
		return err
	}

	baseURL := opts.Factory.BaseURL()
	ios := opts.Factory.IOStreams

	result, err := uploadFile(httpClient, baseURL, opts.Org, opts.FilePath)
	if err != nil {
		return err
	}

	if opts.JSON {
		return cmdutil.PrintJSON(ios.Out, result)
	}

	fmt.Fprintf(ios.Out, "Uploaded file successfully\n")
	if id, ok := result["id"]; ok {
		fmt.Fprintf(ios.Out, "  ID:   %v\n", id)
	}
	if name, ok := result["name"]; ok {
		fmt.Fprintf(ios.Out, "  Name: %v\n", name)
	}
	if size, ok := result["size"]; ok {
		fmt.Fprintf(ios.Out, "  Size: %v\n", size)
	}

	return nil
}

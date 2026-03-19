package estimates

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/api"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

type Options struct {
	Factory     *cmdutil.Factory
	Org         string
	WorkspaceID string
	Configure   bool
	JSONOutput  bool
}

func NewCmdEstimates(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Factory: f}

	cmd := &cobra.Command{
		Use:   "estimates",
		Short: "Query or configure automation estimates",
		RunE: func(cmd *cobra.Command, args []string) error {
			var err error
			opts.Org, err = resolveOrg(cmd, f)
			if err != nil {
				return err
			}

			if opts.Configure {
				opts.WorkspaceID, _ = cmd.Flags().GetString("workspace")
				if opts.WorkspaceID == "" {
					return cmdutil.FlagErrorf("--workspace is required when using --configure")
				}
			}

			if runF != nil {
				return runF(opts)
			}
			return estimatesRun(opts)
		},
	}

	cmd.Flags().BoolVar(&opts.Configure, "configure", false, "Configure automation estimates (requires --workspace and JSON body on stdin)")
	cmdutil.AddJSONFlag(cmd, &opts.JSONOutput)

	return cmd
}

func estimatesRun(opts *Options) error {
	httpClient, err := opts.Factory.HttpClient()
	if err != nil {
		return err
	}
	client := api.NewClient(httpClient, opts.Factory.BaseURL())

	ios := opts.Factory.IOStreams

	if opts.Configure {
		body, err := readBody(ios.In)
		if err != nil {
			return fmt.Errorf("failed to read request body from stdin: %w", err)
		}

		result, err := configureAutomationEstimates(client, opts.Org, opts.WorkspaceID, body)
		if err != nil {
			return err
		}

		return cmdutil.PrintJSON(ios.Out, result)
	}

	result, err := queryAutomationEstimates(client, opts.Org)
	if err != nil {
		return err
	}

	return cmdutil.PrintJSON(ios.Out, result)
}

func readBody(r io.Reader) (interface{}, error) {
	if r == nil {
		r = os.Stdin
	}
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	var body interface{}
	if err := json.Unmarshal(data, &body); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	return body, nil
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

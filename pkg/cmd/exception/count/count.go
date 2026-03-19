package count

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/api"
	"github.com/kognitos/kog-cli/internal/tableprinter"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

type Options struct {
	Factory    *cmdutil.Factory
	Org        string
	Workspace  string
	By         string
	JSONOutput bool
}

func NewCmdCount(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Factory: f}

	cmd := &cobra.Command{
		Use:   "count",
		Short: "Count exceptions by group or automation",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			var err error
			opts.Org, err = resolveOrg(cmd, f)
			if err != nil {
				return err
			}
			opts.Workspace, err = resolveWorkspace(cmd, f)
			if err != nil {
				return err
			}

			if opts.By != "group" && opts.By != "automation" {
				return cmdutil.FlagErrorf("--by must be \"group\" or \"automation\"")
			}

			opts.JSONOutput, _ = cmd.Flags().GetBool("json")

			if runF != nil {
				return runF(opts)
			}
			return countRun(opts)
		},
	}

	cmd.Flags().StringVar(&opts.By, "by", "group", "Count by: \"group\" or \"automation\"")
	cmd.Flags().Bool("json", false, "Output in JSON format")

	return cmd
}

func countRun(opts *Options) error {
	httpClient, err := opts.Factory.HttpClient()
	if err != nil {
		return err
	}
	client := api.NewClient(httpClient, opts.Factory.BaseURL())

	out := opts.Factory.IOStreams.Out

	switch opts.By {
	case "group":
		counts, err := countByGroup(client, opts.Org, opts.Workspace)
		if err != nil {
			return err
		}
		if opts.JSONOutput {
			return cmdutil.PrintJSON(out, counts)
		}
		if len(counts) == 0 {
			_, _ = fmt.Fprintln(opts.Factory.IOStreams.ErrOut, "No exception groups found.")
			return nil
		}
		tp := tableprinter.NewWithHeaders(out, "GROUP", "COUNT")
		for _, c := range counts {
			tp.AddRow(c.Group, fmt.Sprintf("%d", c.Count))
		}
		return tp.Render()

	case "automation":
		counts, err := countByAutomation(client, opts.Org, opts.Workspace)
		if err != nil {
			return err
		}
		if opts.JSONOutput {
			return cmdutil.PrintJSON(out, counts)
		}
		if len(counts) == 0 {
			_, _ = fmt.Fprintln(opts.Factory.IOStreams.ErrOut, "No exception counts found.")
			return nil
		}
		tp := tableprinter.NewWithHeaders(out, "AUTOMATION", "COUNT")
		for _, c := range counts {
			tp.AddRow(c.AutomationID, fmt.Sprintf("%d", c.Count))
		}
		return tp.Render()
	}

	return nil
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

func resolveWorkspace(cmd *cobra.Command, f *cmdutil.Factory) (string, error) {
	ws, _ := cmd.Flags().GetString("workspace")
	if ws != "" {
		return ws, nil
	}
	cfg, err := f.Config()
	if err != nil {
		return "", err
	}
	if w := cfg.WorkspaceID(); w != "" {
		return w, nil
	}
	return "", cmdutil.FlagErrorf("--workspace is required")
}

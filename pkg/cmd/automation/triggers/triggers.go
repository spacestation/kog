package triggers

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/api"
	"github.com/kognitos/kog-cli/internal/tableprinter"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

type Options struct {
	Factory      *cmdutil.Factory
	OrgID        string
	WorkspaceID  string
	AutomationID string
	JSONOutput   bool
}

func NewCmdTriggers(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Factory: f}

	cmd := &cobra.Command{
		Use:   "triggers",
		Short: "List triggers for an automation",
		RunE: func(cmd *cobra.Command, args []string) error {
			var err error
			opts.OrgID, err = resolveOrg(cmd, f)
			if err != nil {
				return err
			}
			opts.WorkspaceID, err = resolveWorkspace(cmd, f)
			if err != nil {
				return err
			}

			opts.AutomationID, _ = cmd.Flags().GetString("automation")
			if opts.AutomationID == "" {
				return cmdutil.FlagErrorf("--automation is required")
			}

			opts.JSONOutput, _ = cmd.Flags().GetBool("json")

			if runF != nil {
				return runF(opts)
			}
			return triggersRun(opts)
		},
	}

	cmd.Flags().StringP("automation", "a", "", "Automation ID")
	cmdutil.AddJSONFlag(cmd, &opts.JSONOutput)

	return cmd
}

func triggersRun(opts *Options) error {
	httpClient, err := opts.Factory.HttpClient()
	if err != nil {
		return err
	}
	client := api.NewClient(httpClient, opts.Factory.BaseURL())

	triggerList, err := listTriggers(client, opts.OrgID, opts.WorkspaceID, opts.AutomationID)
	if err != nil {
		return err
	}

	ios := opts.Factory.IOStreams

	if opts.JSONOutput {
		return cmdutil.PrintJSON(ios.Out, triggerList)
	}

	if len(triggerList) == 0 {
		fmt.Fprintln(ios.Out, "No triggers found.")
		return nil
	}

	tp := tableprinter.NewWithHeaders(ios.Out, "TRIGGER_ID", "PHASE_TYPE", "PHASE_SUB_TYPE", "ACTIVE")
	for _, t := range triggerList {
		tp.AddRow(t.TriggerID, t.PhaseType, t.PhaseSubType, fmt.Sprintf("%v", t.IsActive))
	}
	return tp.Render()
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

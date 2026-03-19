package createtrigger

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/api"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

type Options struct {
	Factory      *cmdutil.Factory
	OrgID        string
	WorkspaceID  string
	AutomationID string
	TriggerID    string
	PhaseType    string
	PhaseSubType string
	JSONOutput   bool
}

func NewCmdCreateTrigger(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Factory: f}

	cmd := &cobra.Command{
		Use:   "create-trigger",
		Short: "Create a trigger for an automation",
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

			opts.TriggerID, _ = cmd.Flags().GetString("trigger-id")
			if opts.TriggerID == "" {
				return cmdutil.FlagErrorf("--trigger-id is required")
			}

			opts.PhaseType, _ = cmd.Flags().GetString("phase-type")
			if opts.PhaseType == "" {
				return cmdutil.FlagErrorf("--phase-type is required")
			}

			opts.PhaseSubType, _ = cmd.Flags().GetString("phase-sub-type")
			opts.JSONOutput, _ = cmd.Flags().GetBool("json")

			if runF != nil {
				return runF(opts)
			}
			return createTriggerRun(opts)
		},
	}

	cmd.Flags().StringP("automation", "a", "", "Automation ID")
	cmd.Flags().String("trigger-id", "", "External trigger ID")
	cmd.Flags().String("phase-type", "", "Phase type (PHASE_TYPE_PRE, PHASE_TYPE_MAIN, PHASE_TYPE_POST)")
	cmd.Flags().String("phase-sub-type", "", "Phase sub-type (PHASE_SUB_TYPE_EMAIL, PHASE_SUB_TYPE_SCHEDULE, PHASE_SUB_TYPE_WEBHOOK, PHASE_SUB_TYPE_API)")
	cmdutil.AddJSONFlag(cmd, &opts.JSONOutput)

	return cmd
}

func createTriggerRun(opts *Options) error {
	httpClient, err := opts.Factory.HttpClient()
	if err != nil {
		return err
	}
	client := api.NewClient(httpClient, opts.Factory.BaseURL())

	req := CreateTriggerRequest{
		TriggerID:    opts.TriggerID,
		PhaseType:    opts.PhaseType,
		PhaseSubType: opts.PhaseSubType,
	}

	trigger, err := createTrigger(client, opts.OrgID, opts.WorkspaceID, opts.AutomationID, req)
	if err != nil {
		return err
	}

	ios := opts.Factory.IOStreams

	if opts.JSONOutput {
		return cmdutil.PrintJSON(ios.Out, trigger)
	}

	fmt.Fprintf(ios.Out, "Trigger %s created successfully\n", trigger.TriggerID)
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

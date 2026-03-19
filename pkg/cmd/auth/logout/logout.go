package logout

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/internal/config"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

type Options struct {
	Factory *cmdutil.Factory
}

func NewCmdLogout(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Factory: f}

	cmd := &cobra.Command{
		Use:   "logout",
		Short: "Remove stored authentication token",
		RunE: func(cmd *cobra.Command, args []string) error {
			if runF != nil {
				return runF(opts)
			}
			return logoutRun(f)
		},
	}

	cmdutil.DisableAuthCheck(cmd)

	return cmd
}

func logoutRun(f *cmdutil.Factory) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	cfg.Token = ""
	if err := cfg.Save(); err != nil {
		return err
	}
	fmt.Fprintln(f.IOStreams.Out, "Logged out.")
	return nil
}

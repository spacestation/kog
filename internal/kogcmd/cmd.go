package kogcmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/kognitos/kog-cli/pkg/cmd/factory"
	"github.com/kognitos/kog-cli/pkg/cmd/root"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

func Main() int {
	f := factory.New()
	rootCmd := root.NewCmdRoot(f)

	if err := rootCmd.Execute(); err != nil {
		if errors.Is(err, cmdutil.SilentError) {
			return 1
		}
		var flagErr *cmdutil.FlagError
		if errors.As(err, &flagErr) {
			fmt.Fprintf(f.IOStreams.ErrOut, "Error: %s\n", err)
			return 2
		}
		var authErr *cmdutil.AuthError
		if errors.As(err, &authErr) {
			fmt.Fprintf(f.IOStreams.ErrOut, "Error: %s\n", err)
			return 4
		}
		fmt.Fprintf(f.IOStreams.ErrOut, "Error: %s\n", err)
		return 1
	}
	return 0
}

func Run() {
	os.Exit(Main())
}

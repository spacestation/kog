package login

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/internal/config"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

type Options struct {
	IO        *cmdutil.Factory
	WithToken string
}

func NewCmdLogin(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{IO: f}

	cmd := &cobra.Command{
		Use:   "login",
		Short: "Authenticate with a personal access token",
		Long:  "Store a personal access token for API authentication.\nUse --with-token to pass token via stdin (e.g., echo TOKEN | kog auth login --with-token).",
		RunE: func(cmd *cobra.Command, args []string) error {
			if runF != nil {
				return runF(opts)
			}
			return loginRun(f, opts)
		},
	}

	cmd.Flags().StringVar(&opts.WithToken, "with-token", "", "Read token from stdin")
	cmdutil.DisableAuthCheck(cmd)

	return cmd
}

func loginRun(f *cmdutil.Factory, opts *Options) error {
	ios := f.IOStreams
	var token string

	if opts.WithToken != "" {
		token = opts.WithToken
	} else if !ios.IsStdinTTY() {
		// Read from piped stdin
		scanner := bufio.NewScanner(ios.In)
		if scanner.Scan() {
			token = strings.TrimSpace(scanner.Text())
		}
	} else {
		fmt.Fprint(ios.Out, "Enter your personal access token: ")
		reader := bufio.NewReader(ios.In)
		line, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			return err
		}
		token = strings.TrimSpace(line)
	}

	if token == "" {
		return cmdutil.FlagErrorf("token cannot be empty")
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	cfg.Token = token
	if err := cfg.Save(); err != nil {
		return err
	}

	fmt.Fprintf(ios.Out, "Authentication token saved to %s\n", config.ConfigFile())
	return nil
}

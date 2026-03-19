package status

import (
	"fmt"
	"net/url"

	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/api"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

type Options struct {
	Factory *cmdutil.Factory
}

func NewCmdStatus(f *cmdutil.Factory, runF func(*Options) error) *cobra.Command {
	opts := &Options{Factory: f}

	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show authentication status",
		RunE: func(cmd *cobra.Command, args []string) error {
			if runF != nil {
				return runF(opts)
			}
			return statusRun(f)
		},
	}

	return cmd
}

func statusRun(f *cmdutil.Factory) error {
	httpClient, err := f.HttpClient()
	if err != nil {
		return err
	}

	client := api.NewClient(httpClient, f.BaseURL())

	var result struct {
		UserOrganizations []struct {
			Name  string `json:"name"`
			Title string `json:"title"`
		} `json:"user_organizations"`
	}

	if err := client.Get("/me/organizations", url.Values{}, &result); err != nil {
		return fmt.Errorf("authentication failed: %w", err)
	}

	ios := f.IOStreams
	fmt.Fprintln(ios.Out, "Authenticated.")
	if len(result.UserOrganizations) > 0 {
		fmt.Fprintf(ios.Out, "Organizations:\n")
		for _, o := range result.UserOrganizations {
			fmt.Fprintf(ios.Out, "  %s (%s)\n", o.Title, o.Name)
		}
	}
	return nil
}

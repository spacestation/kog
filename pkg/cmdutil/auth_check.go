package cmdutil

import "github.com/spf13/cobra"

const authCheckKey = "skipAuthCheck"

func DisableAuthCheck(cmd *cobra.Command) {
	if cmd.Annotations == nil {
		cmd.Annotations = map[string]string{}
	}
	cmd.Annotations[authCheckKey] = "true"
}

func IsAuthCheckEnabled(cmd *cobra.Command) bool {
	for c := cmd; c != nil; c = c.Parent() {
		if c.Annotations != nil && c.Annotations[authCheckKey] == "true" {
			return false
		}
	}
	return true
}

func CheckAuth(f *Factory) error {
	cfg, err := f.Config()
	if err != nil {
		return err
	}
	if cfg.AuthToken() == "" {
		return &AuthError{Message: "not logged in. Run `kog auth login` to authenticate."}
	}
	return nil
}

package file

import (
	"github.com/spf13/cobra"

	"github.com/kognitos/kog-cli/pkg/cmd/file/delete"
	"github.com/kognitos/kog-cli/pkg/cmd/file/download"
	"github.com/kognitos/kog-cli/pkg/cmd/file/metadata"
	"github.com/kognitos/kog-cli/pkg/cmd/file/upload"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
)

func NewCmdFile(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "file <command>",
		Short: "Manage files in an organization",
	}

	cmd.AddCommand(upload.NewCmdUpload(f, nil))
	cmd.AddCommand(download.NewCmdDownload(f, nil))
	cmd.AddCommand(metadata.NewCmdMetadata(f, nil))
	cmd.AddCommand(delete.NewCmdDelete(f, nil))

	return cmd
}

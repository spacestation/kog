package cmdutil

import (
	"net/http"

	"github.com/kognitos/kog-cli/internal/config"
	"github.com/kognitos/kog-cli/pkg/iostreams"
)

type Factory struct {
	IOStreams   *iostreams.IOStreams
	Config     func() (*config.Config, error)
	HttpClient func() (*http.Client, error)
	BaseURL    func() string
}

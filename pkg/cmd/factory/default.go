package factory

import (
	"net/http"

	"github.com/kognitos/kog-cli/api"
	"github.com/kognitos/kog-cli/internal/config"
	"github.com/kognitos/kog-cli/pkg/cmdutil"
	"github.com/kognitos/kog-cli/pkg/iostreams"
)

func New() *cmdutil.Factory {
	ios := iostreams.System()

	var cachedConfig *config.Config
	configFunc := func() (*config.Config, error) {
		if cachedConfig != nil {
			return cachedConfig, nil
		}
		cfg, err := config.Load()
		if err != nil {
			return nil, err
		}
		cachedConfig = cfg
		return cfg, nil
	}

	httpClientFunc := func() (*http.Client, error) {
		cfg, err := configFunc()
		if err != nil {
			return nil, err
		}
		return &http.Client{
			Transport: &api.AuthTransport{Token: cfg.AuthToken()},
		}, nil
	}

	baseURLFunc := func() string {
		cfg, _ := configFunc()
		if cfg != nil {
			return cfg.BaseURL()
		}
		return "https://app.us-1.kognitos.com/api/v1"
	}

	return &cmdutil.Factory{
		IOStreams:   ios,
		Config:     configFunc,
		HttpClient: httpClientFunc,
		BaseURL:    baseURLFunc,
	}
}

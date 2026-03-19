package config

import (
	"errors"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

const defaultAPIURL = "https://app.us-1.kognitos.com/api/v1"

type Config struct {
	Token     string `yaml:"token,omitempty"`
	Org       string `yaml:"org,omitempty"`
	Workspace string `yaml:"workspace,omitempty"`
	APIURL    string `yaml:"api_url,omitempty"`
}

func (c *Config) AuthToken() string {
	if v := os.Getenv("KOG_TOKEN"); v != "" {
		return v
	}
	return c.Token
}

func (c *Config) Organization() string {
	if v := os.Getenv("KOG_ORG"); v != "" {
		return v
	}
	return c.Org
}

func (c *Config) WorkspaceID() string {
	if v := os.Getenv("KOG_WORKSPACE"); v != "" {
		return v
	}
	return c.Workspace
}

func (c *Config) BaseURL() string {
	if v := os.Getenv("KOG_API_URL"); v != "" {
		return v
	}
	if c.APIURL != "" {
		return c.APIURL
	}
	return defaultAPIURL
}

func ConfigDir() string {
	if v := os.Getenv("KOG_CONFIG_DIR"); v != "" {
		return v
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "kognitos")
}

func ConfigFile() string {
	return filepath.Join(ConfigDir(), "config.yaml")
}

func Load() (*Config, error) {
	data, err := os.ReadFile(ConfigFile())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return &Config{}, nil
		}
		return nil, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (c *Config) Save() error {
	dir := ConfigDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	data, err := yaml.Marshal(c)
	if err != nil {
		return err
	}
	return os.WriteFile(ConfigFile(), data, 0o600)
}

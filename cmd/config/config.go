package config

import (
	"context"
	"fmt"
	"io"
	"os"
	"path"
	"time"

	"github.com/metal-stack/api/go/client"
	"github.com/metal-stack/cli/cmd/completion"
	"github.com/metal-stack/metal-lib/pkg/genericcli/printers"
	"github.com/spf13/afero"
	"github.com/spf13/viper"

	apiv2 "github.com/metal-stack/api/go/metalstack/api/v2"
)

const (
	// BinaryName is the name of the cli in all help texts
	BinaryName = "metalctlv2"
	// ConfigDir is the directory in either the homedir or in /etc where the cli searches for a file config.yaml
	// also used as prefix for environment based configuration, e.g. METAL_STACK_ will be the variable prefix.
	ConfigDir = "metal-stack"
)

type Config struct {
	Fs              *afero.Afero
	In              io.Reader
	Out             io.Writer
	PromptOut       io.Writer
	Client          client.Client
	ListPrinter     printers.Printer
	DescribePrinter printers.Printer
	Completion      *completion.Completion
	Context         Context
	EnvironmentName string
}

func (c *Config) NewRequestContext() (context.Context, context.CancelFunc) {
	timeout := c.Context.Timeout
	if timeout == nil {
		timeout = new(30 * time.Second)
	}
	if viper.IsSet("timeout") {
		timeout = new(viper.GetDuration("timeout"))
	}

	return context.WithTimeout(context.Background(), *timeout)
}

func DefaultConfigDirectory() (string, error) {
	h, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return path.Join(h, "."+ConfigDir), nil
}

func ConfigPath() (string, error) {
	if viper.IsSet("config") {
		return viper.GetString("config"), nil
	}

	dir, err := DefaultConfigDirectory()
	if err != nil {
		return "", err
	}

	return path.Join(dir, "config.yaml"), nil
}

func (c *Config) GetProject() string {
	if viper.IsSet("project") {
		return viper.GetString("project")
	}
	return c.Context.DefaultProject
}

func (c *Config) GetTenant() (string, error) {
	if viper.IsSet("tenant") {
		return viper.GetString("tenant"), nil
	}

	if c.GetProject() == "" {
		return "", fmt.Errorf("tenant is not set")
	}

	ctx, cancel := c.NewRequestContext()
	defer cancel()

	projectResp, err := c.Client.Apiv2().Project().Get(ctx, &apiv2.ProjectServiceGetRequest{
		Project: c.GetProject(),
	})
	if err != nil {
		return "", fmt.Errorf("unable to derive tenant from project: %w", err)
	}

	return projectResp.Project.Tenant, nil
}

func (c *Config) GetToken() string {
	if viper.GetString("api-token") != "" {
		return viper.GetString("api-token")
	}
	return c.Context.Token
}

func (c *Config) GetApiURL() string {
	if viper.GetString("api-url") != "" {
		return viper.GetString("api-url")
	}
	if c.Context.ApiURL != nil {
		return *c.Context.ApiURL
	}

	// fallback to the default specified by viper
	return viper.GetString("api-url")
}

func (c *Config) GetApiCA() string {
	if viper.GetString("api-ca") != "" {
		return viper.GetString("api-ca")
	}
	if c.Context.ApiCA != nil {
		return *c.Context.ApiCA
	}

	// fallback to the default specified by viper
	return viper.GetString("api-ca")
}

func (c *Config) GetProvider() string {
	if viper.GetString("provider") != "" {
		return viper.GetString("provider")
	}
	return c.Context.Provider
}

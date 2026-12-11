package cmd

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"

	client "github.com/metal-stack/api/go/client"
	"github.com/metal-stack/metal-lib/pkg/genericcli"

	adminv2 "github.com/metal-stack/cli/cmd/admin/v2"
	apiv2 "github.com/metal-stack/cli/cmd/api/v2"

	"github.com/metal-stack/cli/cmd/completion"
	"github.com/metal-stack/cli/cmd/config"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
	"github.com/spf13/cobra/doc"
	"github.com/spf13/viper"
)

func Execute() {
	cfg := &config.Config{
		Fs: &afero.Afero{
			Fs: afero.NewOsFs(),
		},
		Out:        os.Stdout,
		PromptOut:  os.Stdout,
		In:         os.Stdin,
		Completion: &completion.Completion{},
	}

	cmd := NewRootCmd(cfg)

	err := cmd.Execute()
	if err != nil {
		if viper.GetBool("debug") {
			panic(err)
		}

		os.Exit(1)
	}
}

func NewRootCmd(c *config.Config) *cobra.Command {

	rootCmd := &cobra.Command{
		Use:     config.BinaryName,
		Aliases: []string{"m"},
		Short:   "cli for managing entities in metal-stack",
		Long: `Global flags can also be set with environment variables.
The variable name is the flag name in uppercase with the prefix METALCTLV2_ and '-' replaced by '_', e.g. --api-url becomes METALCTLV2_API_URL.
The prefix METAL_STACK_ is still supported but deprecated.`,
		SilenceUsage: true,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			viper.SetFs(c.Fs)

			genericcli.Must(viper.BindPFlags(cmd.Flags()))
			genericcli.Must(viper.BindPFlags(cmd.PersistentFlags()))

			return initConfigWithViperCtx(c)
		},
	}
	rootCmd.PersistentFlags().StringP("config", "c", "", "alternative config file path, (default is ~/.metal-stack/config.yaml)")
	rootCmd.PersistentFlags().StringP("output-format", "o", "table", "output format (table|wide|markdown|json|yaml|template), wide is a table with more columns.")

	genericcli.Must(rootCmd.RegisterFlagCompletionFunc("output-format", cobra.FixedCompletions([]string{"table", "wide", "markdown", "json", "yaml", "template"}, cobra.ShellCompDirectiveNoFileComp)))

	rootCmd.PersistentFlags().StringP("template", "", "", `output template for template output-format, go template format. For property names inspect the output of -o json or -o yaml for reference.`)
	rootCmd.PersistentFlags().Bool("no-headers", false, "removes headers from table outputs")
	rootCmd.PersistentFlags().Bool("force-color", false, "force colored output even without tty")
	rootCmd.PersistentFlags().Bool("debug", false, "debug output")
	rootCmd.PersistentFlags().Duration("timeout", 0, "request timeout used for api requests")

	rootCmd.PersistentFlags().String("api-url", "", "the url to the metal-stack.io api")
	rootCmd.PersistentFlags().String("api-ca", "", "the path to a PEM file to trust for the api endpoint in addition to the system CAs")
	rootCmd.PersistentFlags().String("api-token", "", "the token used for api requests")

	genericcli.Must(viper.BindPFlags(rootCmd.PersistentFlags()))

	bindEnv("config")
	bindEnv("force-color")
	bindEnv("debug")
	bindEnv("timeout")
	bindEnv("api-url")
	bindEnv("api-ca")
	bindEnv("api-token")

	markdownCmd := &cobra.Command{
		Use:   "markdown",
		Short: "create markdown documentation",
		RunE: func(cmd *cobra.Command, args []string) error {
			err := os.MkdirAll("./docs", 0755)
			if err != nil {
				return err
			}
			err = doc.GenMarkdownTree(rootCmd, "./docs")
			if err != nil {
				return err
			}

			err = genAdminDocs(rootCmd)
			if err != nil {
				return err
			}

			return nil
		},
		DisableAutoGenTag: true,
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			recursiveAutoGenDisable(rootCmd)
		},
	}

	rootCmd.AddCommand(newContextCmd(c), markdownCmd, newLoginCmd(c), newLogoutCmd(c))
	adminv2.AddCmds(rootCmd, c)
	apiv2.AddCmds(rootCmd, c)

	return rootCmd
}

func initConfigWithViperCtx(c *config.Config) error {
	c.Context = c.MustDefaultContext()

	listPrinter, err := newPrinterFromCLI(c.Out)
	if err != nil {
		return err
	}
	describePrinter, err := defaultToYAMLPrinter(c.Out)
	if err != nil {
		return err
	}

	c.ListPrinter = listPrinter
	c.DescribePrinter = describePrinter

	if c.Client != nil {
		return nil
	}

	mc, err := newApiClient(c)
	if err != nil {
		return err
	}

	c.Client = mc
	c.Completion.Client = mc
	c.Completion.Proj = c.GetProject()
	return nil
}

func newApiClient(c *config.Config) (client.Client, error) {
	apiURL := c.GetApiURL()
	apiCA := c.GetApiCA()
	token := c.GetToken()

	logLevel := slog.LevelInfo
	if viper.GetBool("debug") {
		logLevel = slog.LevelDebug
	}

	dialConfig := &client.DialConfig{
		BaseURL:   apiURL,
		Token:     token,
		UserAgent: "metal-stack-cli",
		Log:       slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: logLevel})),
	}

	if apiCA != "" {
		caPEM, err := os.ReadFile(apiCA)

		if err != nil {
			return nil, fmt.Errorf("failed to read api-ca file: %w", err)
		}
		pool, err := x509.SystemCertPool()

		if err != nil {
			return nil, fmt.Errorf("failed to load system certificate: %w", err)
		}
		if ok := pool.AppendCertsFromPEM(caPEM); !ok {
			return nil, fmt.Errorf("no valid CA found: %q", apiCA)
		}
		tlsConfig := &tls.Config{
			RootCAs: pool,
		}
		transport := http.DefaultTransport.(*http.Transport).Clone()
		transport.TLSClientConfig = tlsConfig

		dialConfig.Transport = transport
	}
	return client.New(dialConfig)
}

func recursiveAutoGenDisable(cmd *cobra.Command) {
	cmd.DisableAutoGenTag = true
	for _, child := range cmd.Commands() {
		recursiveAutoGenDisable(child)
	}
}

func genAdminDocs(rootCmd *cobra.Command) error {
	adminCmd, _, err := rootCmd.Find([]string{"admin"})
	if err != nil {
		return err
	}

	err = os.MkdirAll("./docs/admin", 0755)
	if err != nil {
		return err
	}

	hidden := adminCmd.Hidden
	adminCmd.Hidden = false
	defer func() { adminCmd.Hidden = hidden }()

	return doc.GenMarkdownTree(adminCmd, "./docs/admin")
}

// bindEnv binds the setting to the env variables METALCTLV2_<KEY> and METAL_STACK_<KEY>.
// They are checked in this order and the first one that is set wins.
// METAL_STACK_ is only kept for backwards compatibility.
func bindEnv(key string) {
	suffix := strings.ToUpper(strings.ReplaceAll(key, "-", "_"))
	viper.MustBindEnv(key, strings.ToUpper(config.BinaryName)+"_"+suffix, "METAL_STACK_"+suffix)
}

package v2

import (
	"fmt"

	adminv2 "github.com/metal-stack/api/go/metalstack/admin/v2"
	apiv2 "github.com/metal-stack/api/go/metalstack/api/v2"
	"github.com/metal-stack/cli/cmd/config"
	"github.com/metal-stack/metal-lib/pkg/genericcli"
	"github.com/metal-stack/metal-lib/pkg/genericcli/printers"
	"github.com/metal-stack/metal-lib/pkg/pointer"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

type environment struct {
	c *config.Config
}

func newEnvironmentCmd(c *config.Config) *cobra.Command {
	w := &environment{
		c: c,
	}

	cmdsConfig := &genericcli.CmdsConfig[any, *adminv2.EnvironmentServiceUpdateRequest, *apiv2.Environment]{
		BinaryName:           config.BinaryName,
		GenericCLI:           genericcli.NewGenericCLI(w).WithFS(c.Fs),
		Singular:             "environment",
		Plural:               "environment",
		Aliases:              []string{"env"},
		Description:          "manage metal-stack environment details",
		DescribePrinter:      func() printers.Printer { return c.DescribePrinter },
		ListPrinter:          func() printers.Printer { return c.ListPrinter },
		UpdateRequestFromCLI: w.updateRequestFromCLI,
		UpdateCmdMutateFn: func(cmd *cobra.Command) {
			// the environment is a singleton, it is not addressed by an id
			cmd.Flags().String("name", "", "the name of this metal-stack environment")
			cmd.Flags().String("description", "", "a description of this metal-stack environment")
			cmd.Flags().String("contact-details", "", "the contact details for this metal-stack environment")
			cmd.Flags().String("after-login-url", "", "the url to redirect the browser after successful login")
		},
		DescribeCmdMutateFn: func(cmd *cobra.Command) {
			// the environment is a singleton, it is not addressed by an id
			cmd.Use = "describe"
			cmd.Args = cobra.NoArgs
			cmd.ValidArgsFunction = cobra.NoFileCompletions
			cmd.RunE = func(cmd *cobra.Command, args []string) error {
				env, err := w.Get("")
				if err != nil {
					return err
				}

				return c.DescribePrinter.Print(env)
			}
		},
		OnlyCmds: genericcli.OnlyCmds(genericcli.UpdateCmd, genericcli.DescribeCmd, genericcli.ApplyCmd),
	}

	cmd := genericcli.NewCmds(cmdsConfig)

	describeCmd, _, err := cmd.Find([]string{"describe"})
	if err != nil {
		panic(fmt.Errorf("environment describe command not found: %w", err))
	}

	// the environment is a singleton, calling the command without a sub command directly prints it
	cmd.Short = describeCmd.Short
	cmd.Args = describeCmd.Args
	cmd.ValidArgsFunction = describeCmd.ValidArgsFunction
	cmd.RunE = describeCmd.RunE

	return cmd
}

func (e *environment) Get(_ string) (*apiv2.Environment, error) {
	ctx, cancel := e.c.NewRequestContext()
	defer cancel()

	resp, err := e.c.Client.Adminv2().Environment().Get(ctx, &adminv2.EnvironmentServiceGetRequest{})
	if err != nil {
		return nil, fmt.Errorf("failed to get environment: %w", err)
	}

	return resp.Environment, nil
}

func (e *environment) List() ([]*apiv2.Environment, error) {
	return nil, fmt.Errorf("environment does not support list")
}

func (e *environment) Create(any) (*apiv2.Environment, error) {
	return nil, genericcli.AlreadyExistsError()
}

func (e *environment) Delete(string) (*apiv2.Environment, error) {
	return nil, fmt.Errorf("environment does not support delete")
}

func (e *environment) Convert(r *apiv2.Environment) (string, any, *adminv2.EnvironmentServiceUpdateRequest, error) {
	return r.Uuid, nil, &adminv2.EnvironmentServiceUpdateRequest{
		Name:           pointer.PointerOrNil(r.Name),
		Description:    pointer.PointerOrNil(r.Description),
		AfterLoginUrl:  r.AfterLoginUrl,
		ContactDetails: r.ContactDetails,
		UpdateMeta:     &apiv2.UpdateMeta{LockingStrategy: apiv2.OptimisticLockingStrategy_OPTIMISTIC_LOCKING_STRATEGY_SERVER},
	}, nil
}

func (e *environment) Update(rq *adminv2.EnvironmentServiceUpdateRequest) (*apiv2.Environment, error) {
	ctx, cancel := e.c.NewRequestContext()
	defer cancel()

	resp, err := e.c.Client.Adminv2().Environment().Update(ctx, rq)
	if err != nil {
		return nil, fmt.Errorf("failed to update environment: %w", err)
	}

	return resp.Environment, nil
}

func (e *environment) updateRequestFromCLI(_ []string) (*adminv2.EnvironmentServiceUpdateRequest, error) {
	return &adminv2.EnvironmentServiceUpdateRequest{
		Name:           pointer.PointerOrNil(viper.GetString("name")),
		Description:    pointer.PointerOrNil(viper.GetString("description")),
		ContactDetails: pointer.PointerOrNil(viper.GetString("contact-details")),
		AfterLoginUrl:  pointer.PointerOrNil(viper.GetString("after-login-url")),
		UpdateMeta:     &apiv2.UpdateMeta{LockingStrategy: apiv2.OptimisticLockingStrategy_OPTIMISTIC_LOCKING_STRATEGY_SERVER},
	}, nil
}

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
			cmd.Use = "update"
			cmd.ValidArgsFunction = cobra.NoFileCompletions
			cmd.Flags().String("name", "", "the name of this metal-stack environment")
			cmd.Flags().String("description", "", "a description of this metal-stack environment")
			cmd.Flags().String("contact-details", "", "the contact details for this metal-stack environment")
		},
		OnlyCmds: genericcli.OnlyCmds(genericcli.UpdateCmd),
	}

	// the generic describe command always requires an id argument, which does not make sense for a singleton
	describeCmd := &cobra.Command{
		Use:               "describe",
		Aliases:           []string{"get"},
		Short:             "describes the environment",
		Args:              cobra.NoArgs,
		ValidArgsFunction: cobra.NoFileCompletions,
		RunE: func(cmd *cobra.Command, args []string) error {
			env, err := w.Get("")
			if err != nil {
				return err
			}

			return c.DescribePrinter.Print(env)
		},
	}

	return genericcli.NewCmds(cmdsConfig, describeCmd)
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
	return nil, fmt.Errorf("environment does not support create")
}

func (e *environment) Delete(string) (*apiv2.Environment, error) {
	return nil, fmt.Errorf("environment does not support delete")
}

func (e *environment) Convert(r *apiv2.Environment) (string, any, *adminv2.EnvironmentServiceUpdateRequest, error) {
	return r.Uuid, nil, &adminv2.EnvironmentServiceUpdateRequest{
		Uuid:           r.Uuid,
		Name:           pointer.PointerOrNil(r.Name),
		Description:    pointer.PointerOrNil(r.Description),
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

func (e *environment) updateRequestFromCLI(args []string) (*adminv2.EnvironmentServiceUpdateRequest, error) {
	if len(args) > 0 {
		return nil, fmt.Errorf("no positional arguments allowed, the environment is a singleton")
	}

	// the uuid is generated once during installation, so we need to look it up first
	current, err := e.Get("")
	if err != nil {
		return nil, err
	}

	return &adminv2.EnvironmentServiceUpdateRequest{
		Uuid:           current.Uuid,
		Name:           pointer.PointerOrNil(viper.GetString("name")),
		Description:    pointer.PointerOrNil(viper.GetString("description")),
		ContactDetails: pointer.PointerOrNil(viper.GetString("contact-details")),
		UpdateMeta:     &apiv2.UpdateMeta{LockingStrategy: apiv2.OptimisticLockingStrategy_OPTIMISTIC_LOCKING_STRATEGY_SERVER},
	}, nil
}

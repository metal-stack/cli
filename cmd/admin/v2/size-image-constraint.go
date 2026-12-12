package v2

import (
	"fmt"

	adminv2 "github.com/metal-stack/api/go/metalstack/admin/v2"
	apiv2 "github.com/metal-stack/api/go/metalstack/api/v2"
	"github.com/metal-stack/cli/cmd/config"
	"github.com/metal-stack/cli/cmd/sorters"
	"github.com/metal-stack/metal-lib/pkg/genericcli"
	"github.com/metal-stack/metal-lib/pkg/genericcli/printers"
	"github.com/metal-stack/metal-lib/pkg/pointer"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

type sizeImageConstraint struct {
	c *config.Config
}

func newSizeImageConstraintCmd(c *config.Config) *cobra.Command {
	w := &sizeImageConstraint{
		c: c,
	}

	cmdsConfig := &genericcli.CmdsConfig[any, any, *apiv2.SizeImageConstraint]{
		BinaryName:      config.BinaryName,
		GenericCLI:      genericcli.NewGenericCLI(w).WithFS(c.Fs),
		Singular:        "imageconstraints",
		Plural:          "imageconstraints",
		Description:     "show size image-constraints which defines which image and size combinations are possible or not",
		Sorter:          sorters.SizeImageConstraintSorter(),
		DescribePrinter: func() printers.Printer { return c.DescribePrinter },
		ListPrinter:     func() printers.Printer { return c.ListPrinter },
		ValidArgsFn:     c.Completion.SizeReservation,
		OnlyCmds:        genericcli.OnlyCmds(genericcli.DescribeCmd, genericcli.ListCmd),
		ListCmdMutateFn: func(cmd *cobra.Command) {
			cmd.Flags().String("size", "", "size id to filter for")
			cmd.Flags().String("name", "", "name to filter for")
			cmd.Flags().String("description", "", "description to filter for")

			genericcli.Must(cmd.RegisterFlagCompletionFunc("size", c.Completion.Size))
		},
		DescribeCmdMutateFn: func(cmd *cobra.Command) {
			cmd.Flags().String("size", "", "size id to filter for")

			genericcli.Must(cmd.RegisterFlagCompletionFunc("size", c.Completion.Size))
		},
	}

	tryCmd := &cobra.Command{
		Use:   "try",
		Short: "try if size and image can be allocated",
		RunE: func(cmd *cobra.Command, args []string) error {
			return w.try()
		},
	}

	tryCmd.Flags().StringP("size", "", "", "size to check if allocaltion is possible")
	tryCmd.Flags().StringP("image", "", "", "image to check if allocaltion is possible")

	genericcli.Must(tryCmd.MarkFlagRequired("size"))
	genericcli.Must(tryCmd.MarkFlagRequired("image"))

	genericcli.Must(tryCmd.RegisterFlagCompletionFunc("size", c.Completion.Size))
	genericcli.Must(tryCmd.RegisterFlagCompletionFunc("image", c.Completion.Image))

	return genericcli.NewCmds(cmdsConfig, tryCmd)
}

func (c *sizeImageConstraint) Get(id string) (*apiv2.SizeImageConstraint, error) {
	ctx, cancel := c.c.NewRequestContext()
	defer cancel()

	resp, err := c.c.Client.Adminv2().SizeImageConstraint().Get(ctx, &adminv2.SizeImageConstraintServiceGetRequest{
		Size: id,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get size image constraint: %w", err)
	}

	return resp.SizeImageConstraint, nil
}

func (c *sizeImageConstraint) List() ([]*apiv2.SizeImageConstraint, error) {
	ctx, cancel := c.c.NewRequestContext()
	defer cancel()

	req := &adminv2.SizeImageConstraintServiceListRequest{
		Query: &apiv2.SizeImageConstraintQuery{
			Size:        pointer.PointerOrNil(viper.GetString("id")),
			Name:        pointer.PointerOrNil(viper.GetString("name")),
			Description: pointer.PointerOrNil(viper.GetString("description")),
		},
	}

	resp, err := c.c.Client.Adminv2().SizeImageConstraint().List(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to list size image constraints: %w", err)
	}

	return resp.SizeImageConstraints, nil
}

func (c *sizeImageConstraint) Create(rq any) (*apiv2.SizeImageConstraint, error) {
	panic("unimplemented")
}

func (c *sizeImageConstraint) Update(rq any) (*apiv2.SizeImageConstraint, error) {
	panic("unimplemented")
}

func (c *sizeImageConstraint) Delete(id string) (*apiv2.SizeImageConstraint, error) {
	panic("unimplemented")
}

func (c *sizeImageConstraint) Convert(r *apiv2.SizeImageConstraint) (string, any, any, error) {
	panic("unimplemented")
}

func (c *sizeImageConstraint) try() error {
	ctx, cancel := c.c.NewRequestContext()
	defer cancel()

	_, err := c.c.Client.Apiv2().SizeImageConstraint().Try(ctx, &apiv2.SizeImageConstraintServiceTryRequest{
		Size:  viper.GetString("size"),
		Image: viper.GetString("image"),
	})
	if err != nil {
		return err
	}

	_, _ = fmt.Fprintln(c.c.Out, "allocation is possible")

	return nil
}

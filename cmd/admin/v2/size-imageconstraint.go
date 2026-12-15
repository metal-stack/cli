package v2

import (
	"fmt"
	"strings"

	"github.com/metal-stack/api/go/errorutil"
	adminv2 "github.com/metal-stack/api/go/metalstack/admin/v2"
	apiv2 "github.com/metal-stack/api/go/metalstack/api/v2"
	"github.com/metal-stack/cli/cmd/config"
	"github.com/metal-stack/cli/cmd/sorters"
	"github.com/metal-stack/cli/pkg/helpers"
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

	cmdsConfig := &genericcli.CmdsConfig[*adminv2.SizeImageConstraintServiceCreateRequest, *adminv2.SizeImageConstraintServiceUpdateRequest, *apiv2.SizeImageConstraint]{
		BinaryName:      config.BinaryName,
		GenericCLI:      genericcli.NewGenericCLI(w).WithFS(c.Fs),
		Singular:        "imageconstraints",
		Plural:          "imageconstraints",
		Description:     "manage size image-constraints which define which image and size combinations are possible or not, identified by the size id",
		Sorter:          sorters.SizeImageConstraintSorter(),
		DescribePrinter: func() printers.Printer { return c.DescribePrinter },
		ListPrinter:     func() printers.Printer { return c.ListPrinter },
		ValidArgsFn:     c.Completion.Size,
		ListCmdMutateFn: func(cmd *cobra.Command) {
			cmd.Flags().String("size", "", "size id to filter for")
			cmd.Flags().String("name", "", "name to filter for")
			cmd.Flags().String("description", "", "description to filter for")

			genericcli.Must(cmd.RegisterFlagCompletionFunc("size", c.Completion.Size))
		},
		CreateCmdMutateFn: func(cmd *cobra.Command) {
			cmd.Flags().String("size", "", "the size id the image constraints apply to")
			cmd.Flags().String("name", "", "the name of the size image constraint")
			cmd.Flags().String("description", "", "the description of the size image constraint")
			cmd.Flags().StringArray("image-constraint", nil, `image constraint in the form <image>=<semver-match>, e.g. ubuntu=">= 24.04", can be given multiple times`)
			cmd.Flags().StringSlice("labels", nil, "labels to add to the size image constraint")

			genericcli.Must(cmd.RegisterFlagCompletionFunc("size", c.Completion.Size))
		},
		CreateRequestFromCLI: w.createRequestFromCLI,
		UpdateCmdMutateFn: func(cmd *cobra.Command) {
			cmd.Flags().String("name", "", "the name of the size image constraint")
			cmd.Flags().String("description", "", "the description of the size image constraint")
			cmd.Flags().StringArray("image-constraint", nil, `image constraint in the form <image>=<semver-match>, e.g. ubuntu=">= 24.04", can be given multiple times, replaces all existing image constraints`)
		},
		UpdateRequestFromCLI: w.updateRequestFromCLI,
	}

	tryCmd := &cobra.Command{
		Use:   "try",
		Short: "try if size and image can be allocated",
		RunE: func(cmd *cobra.Command, args []string) error {
			return w.try()
		},
	}

	tryCmd.Flags().String("size", "", "size to check if allocation is possible")
	tryCmd.Flags().String("image", "", "image to check if allocation is possible")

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

	return resp.GetSizeImageConstraint(), nil
}

func (c *sizeImageConstraint) List() ([]*apiv2.SizeImageConstraint, error) {
	ctx, cancel := c.c.NewRequestContext()
	defer cancel()

	req := &adminv2.SizeImageConstraintServiceListRequest{
		Query: &apiv2.SizeImageConstraintQuery{
			Size:        pointer.PointerOrNil(viper.GetString("size")),
			Name:        pointer.PointerOrNil(viper.GetString("name")),
			Description: pointer.PointerOrNil(viper.GetString("description")),
		},
	}

	resp, err := c.c.Client.Adminv2().SizeImageConstraint().List(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to list size image constraints: %w", err)
	}

	return resp.GetSizeImageConstraints(), nil
}

func (c *sizeImageConstraint) Create(rq *adminv2.SizeImageConstraintServiceCreateRequest) (*apiv2.SizeImageConstraint, error) {
	ctx, cancel := c.c.NewRequestContext()
	defer cancel()

	resp, err := c.c.Client.Adminv2().SizeImageConstraint().Create(ctx, rq)
	if err != nil {
		if errorutil.IsConflict(err) {
			return nil, genericcli.AlreadyExistsError()
		}

		return nil, fmt.Errorf("failed to create size image constraint: %w", err)
	}

	return resp.GetSizeImageConstraint(), nil
}

func (c *sizeImageConstraint) Update(rq *adminv2.SizeImageConstraintServiceUpdateRequest) (*apiv2.SizeImageConstraint, error) {
	ctx, cancel := c.c.NewRequestContext()
	defer cancel()

	resp, err := c.c.Client.Adminv2().SizeImageConstraint().Update(ctx, rq)
	if err != nil {
		return nil, fmt.Errorf("failed to update size image constraint: %w", err)
	}

	return resp.GetSizeImageConstraint(), nil
}

func (c *sizeImageConstraint) Delete(id string) (*apiv2.SizeImageConstraint, error) {
	ctx, cancel := c.c.NewRequestContext()
	defer cancel()

	resp, err := c.c.Client.Adminv2().SizeImageConstraint().Delete(ctx, &adminv2.SizeImageConstraintServiceDeleteRequest{
		Size: id,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to delete size image constraint: %w", err)
	}

	return resp.GetSizeImageConstraint(), nil
}

func (c *sizeImageConstraint) Convert(r *apiv2.SizeImageConstraint) (string, *adminv2.SizeImageConstraintServiceCreateRequest, *adminv2.SizeImageConstraintServiceUpdateRequest, error) {
	return r.Size,
		&adminv2.SizeImageConstraintServiceCreateRequest{
			Size:             r.Size,
			ImageConstraints: r.ImageConstraints,
			Meta:             r.Meta,
			Name:             r.Name,
			Description:      r.Description,
		},
		&adminv2.SizeImageConstraintServiceUpdateRequest{
			Size:             r.Size,
			UpdateMeta:       helpers.UpdateMetaFromMeta(r.Meta),
			ImageConstraints: r.ImageConstraints,
			Name:             r.Name,
			Description:      r.Description,
		}, nil
}

func (c *sizeImageConstraint) createRequestFromCLI() (*adminv2.SizeImageConstraintServiceCreateRequest, error) {
	constraints, err := imageConstraintsFromCLI()
	if err != nil {
		return nil, err
	}

	req := &adminv2.SizeImageConstraintServiceCreateRequest{
		Size:             viper.GetString("size"),
		ImageConstraints: constraints,
		Name:             pointer.PointerOrNil(viper.GetString("name")),
		Description:      pointer.PointerOrNil(viper.GetString("description")),
	}

	labels, err := helpers.LabelsFromSlice(viper.GetStringSlice("labels"))
	if err != nil {
		return nil, err
	}
	if labels != nil {
		req.Meta = &apiv2.Meta{Labels: labels}
	}

	return req, nil
}

func (c *sizeImageConstraint) updateRequestFromCLI(args []string) (*adminv2.SizeImageConstraintServiceUpdateRequest, error) {
	id, err := genericcli.GetExactlyOneArg(args)
	if err != nil {
		return nil, err
	}

	constraints, err := imageConstraintsFromCLI()
	if err != nil {
		return nil, err
	}

	return &adminv2.SizeImageConstraintServiceUpdateRequest{
		Size: id,
		UpdateMeta: &apiv2.UpdateMeta{
			LockingStrategy: apiv2.OptimisticLockingStrategy_OPTIMISTIC_LOCKING_STRATEGY_SERVER,
		},
		ImageConstraints: constraints,
		Name:             pointer.PointerOrNil(viper.GetString("name")),
		Description:      pointer.PointerOrNil(viper.GetString("description")),
	}, nil
}

func imageConstraintsFromCLI() ([]*apiv2.ImageConstraint, error) {
	var constraints []*apiv2.ImageConstraint

	for _, raw := range viper.GetStringSlice("image-constraint") {
		image, semver, ok := strings.Cut(raw, "=")
		image = strings.TrimSpace(image)
		semver = strings.TrimSpace(semver)

		if !ok || image == "" || semver == "" {
			return nil, fmt.Errorf("invalid image constraint %q, must be in the form <image>=<semver-match>", raw)
		}

		constraints = append(constraints, &apiv2.ImageConstraint{
			Image:       image,
			SemverMatch: semver,
		})
	}

	return constraints, nil
}

func (c *sizeImageConstraint) try() error {
	ctx, cancel := c.c.NewRequestContext()
	defer cancel()

	_, err := c.c.Client.Apiv2().SizeImageConstraint().Try(ctx, &apiv2.SizeImageConstraintServiceTryRequest{
		Size:  viper.GetString("size"),
		Image: viper.GetString("image"),
	})
	if err != nil {
		return fmt.Errorf("allocation is not possible: %w", err)
	}

	_, _ = fmt.Fprintln(c.c.Out, "allocation is possible")

	return nil
}

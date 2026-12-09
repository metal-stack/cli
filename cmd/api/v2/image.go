package v2

import (
	"fmt"

	apiv2 "github.com/metal-stack/api/go/metalstack/api/v2"
	"github.com/metal-stack/cli/cmd/config"
	"github.com/metal-stack/cli/pkg/helpers"
	"github.com/metal-stack/metal-lib/pkg/genericcli"
	"github.com/metal-stack/metal-lib/pkg/genericcli/printers"
	"github.com/metal-stack/metal-lib/pkg/pointer"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

type image struct {
	c *config.Config
}

func newImageCmd(c *config.Config) *cobra.Command {
	w := &image{
		c: c,
	}

	gcli := genericcli.NewGenericCLI(w).WithFS(c.Fs)

	cmdsConfig := &genericcli.CmdsConfig[any, any, *apiv2.Image]{
		BinaryName:      config.BinaryName,
		GenericCLI:      gcli,
		Singular:        "image",
		Plural:          "images",
		Aliases:         []string{"img", "imgs"},
		Description:     "manage images which are used to be installed on machines and firewalls",
		DescribePrinter: func() printers.Printer { return c.DescribePrinter },
		ListPrinter:     func() printers.Printer { return c.ListPrinter },
		OnlyCmds:        genericcli.OnlyCmds(genericcli.DescribeCmd, genericcli.ListCmd),
		ListCmdMutateFn: func(cmd *cobra.Command) {
			cmd.Flags().StringP("id", "", "", "image id to filter for")
			cmd.Flags().StringP("os", "", "", "image os to filter for")
			cmd.Flags().StringP("version", "", "", "image version to filter for")
			cmd.Flags().StringP("name", "", "", "image name to filter for")
			cmd.Flags().StringP("description", "", "", "image description to filter for")
			cmd.Flags().StringP("feature", "", "", "image feature to filter for, can be either machine|firewall")
			cmd.Flags().String("classification", "", "image classification")

			genericcli.Must(cmd.RegisterFlagCompletionFunc("feature", c.Completion.ImageFeatures))
			genericcli.Must(cmd.RegisterFlagCompletionFunc("classification", c.Completion.ImageClassification))
		},
	}

	latestCmd := &cobra.Command{
		Use:   "latest",
		Short: "find latest image of one kind",
		RunE: func(cmd *cobra.Command, args []string) error {
			return w.latest()
		},
	}

	latestCmd.Flags().StringP("os", "", "", "find latest image for this os")

	return genericcli.NewCmds(cmdsConfig, latestCmd)
}

func (c *image) Get(id string) (*apiv2.Image, error) {
	ctx, cancel := c.c.NewRequestContext()
	defer cancel()

	req := &apiv2.ImageServiceGetRequest{Id: id}

	resp, err := c.c.Client.Apiv2().Image().Get(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get image: %w", err)
	}

	return resp.Image, nil
}

func (c *image) List() ([]*apiv2.Image, error) {
	ctx, cancel := c.c.NewRequestContext()
	defer cancel()

	feature, err := helpers.ImageFeatureFromString(viper.GetString("feature"))
	if err != nil {
		return nil, err
	}

	req := &apiv2.ImageServiceListRequest{Query: &apiv2.ImageQuery{
		Id:          pointer.PointerOrNil(viper.GetString("id")),
		Os:          pointer.PointerOrNil(viper.GetString("os")),
		Version:     pointer.PointerOrNil(viper.GetString("version")),
		Name:        pointer.PointerOrNil(viper.GetString("name")),
		Description: pointer.PointerOrNil(viper.GetString("description")),
		Feature:     feature,
	}}

	if viper.IsSet("classification") {
		classification, err := helpers.ImageClassificationFromString(viper.GetString("classification"))
		if err != nil {
			return nil, err
		}

		req.Query.Classification = &classification
	}

	resp, err := c.c.Client.Apiv2().Image().List(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get images: %w", err)
	}

	return resp.Images, nil
}

func (c *image) latest() error {
	ctx, cancel := c.c.NewRequestContext()
	defer cancel()

	req := &apiv2.ImageServiceLatestRequest{Os: viper.GetString("os")}

	resp, err := c.c.Client.Apiv2().Image().Latest(ctx, req)
	if err != nil {
		return fmt.Errorf("failed to get images: %w", err)
	}

	return c.c.ListPrinter.Print(resp.Image)
}

func (c *image) Create(rq any) (*apiv2.Image, error) {
	panic("unimplemented")
}

func (c *image) Delete(id string) (*apiv2.Image, error) {
	panic("unimplemented")
}

func (t *image) Convert(r *apiv2.Image) (string, any, any, error) {
	panic("unimplemented")
}

func (t *image) Update(rq any) (*apiv2.Image, error) {
	panic("unimplemented")
}

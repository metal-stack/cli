package v2

import (
	"fmt"

	apiv2 "github.com/metal-stack/api/go/metalstack/api/v2"
	"github.com/metal-stack/cli/cmd/config"
	"github.com/metal-stack/metal-lib/pkg/genericcli"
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

	cmd := &cobra.Command{
		Use:   "imageconstraints",
		Short: "size image-constraints which define which image and size combinations are possible or not",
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

	cmd.AddCommand(tryCmd)

	return cmd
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

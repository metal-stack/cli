package api_e2e

import (
	"fmt"
	"testing"

	"connectrpc.com/connect"
	"github.com/metal-stack/api/go/client"
	apiv2 "github.com/metal-stack/api/go/metalstack/api/v2"
	e2erootcmd "github.com/metal-stack/cli/testing/e2e"
	"github.com/metal-stack/cli/tests/e2e/testresources"
	e2e "github.com/metal-stack/metal-lib/pkg/genericcli/e2e"
)

func Test_SizeImageConstraintCmd_Try(t *testing.T) {
	tests := []*e2e.Test[apiv2.SizeImageConstraintServiceTryResponse, any]{
		{
			Name: "try possible",
			CmdArgs: []string{"size", "imageconstraints", "try",
				"--size", testresources.Size1().Id,
				"--image", testresources.Image1().Id,
			},
			NewRootCmd: e2erootcmd.NewRootCmd(t, &e2erootcmd.TestConfig{
				ClientCalls: []client.ClientCall{
					{
						WantRequest: &apiv2.SizeImageConstraintServiceTryRequest{
							Size:  testresources.Size1().Id,
							Image: testresources.Image1().Id,
						},
						WantResponse: func() connect.AnyResponse {
							return connect.NewResponse(&apiv2.SizeImageConstraintServiceTryResponse{})
						},
					},
				},
			}),
			AssertExhaustiveArgs: true,
			WantDefault:          new("allocation is possible"),
		},
		{
			Name: "try not possible",
			CmdArgs: []string{"size", "imageconstraints", "try",
				"--size", testresources.Size1().Id,
				"--image", testresources.Image1().Id,
			},
			NewRootCmd: e2erootcmd.NewRootCmd(t, &e2erootcmd.TestConfig{
				ClientCalls: []client.ClientCall{
					{
						WantRequest: &apiv2.SizeImageConstraintServiceTryRequest{
							Size:  testresources.Size1().Id,
							Image: testresources.Image1().Id,
						},
						WantError: connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("no matching image constraint")),
					},
				},
			}),
			WantErr: fmt.Errorf("allocation is not possible: %w", connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("no matching image constraint"))),
		},
		{
			Name:       "try without required flags",
			CmdArgs:    []string{"size", "imageconstraints", "try"},
			NewRootCmd: e2erootcmd.NewRootCmd(t, &e2erootcmd.TestConfig{}),
			WantErr:    fmt.Errorf(`required flag(s) "image", "size" not set`),
		},
	}
	for _, tt := range tests {
		tt.TestCmd(t)
	}
}

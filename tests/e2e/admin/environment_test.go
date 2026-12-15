package admin_e2e

import (
	"fmt"
	"testing"

	"connectrpc.com/connect"
	"github.com/metal-stack/api/go/client"
	adminv2 "github.com/metal-stack/api/go/metalstack/admin/v2"
	apiv2 "github.com/metal-stack/api/go/metalstack/api/v2"
	e2erootcmd "github.com/metal-stack/cli/testing/e2e"
	"github.com/metal-stack/cli/tests/e2e/testresources"
	e2e "github.com/metal-stack/metal-lib/pkg/genericcli/e2e"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/require"
)

func Test_AdminEnvironmentCmd_Describe(t *testing.T) {
	tests := []*e2e.Test[adminv2.EnvironmentServiceGetResponse, *apiv2.Environment]{
		{
			Name:    "describe",
			CmdArgs: []string{"admin", "environment"},
			NewRootCmd: e2erootcmd.NewRootCmd(t, &e2erootcmd.TestConfig{
				ClientCalls: []client.ClientCall{
					{
						WantRequest: &adminv2.EnvironmentServiceGetRequest{},
						WantResponse: func() connect.AnyResponse {
							return connect.NewResponse(&adminv2.EnvironmentServiceGetResponse{
								Environment: testresources.Environment1(),
							})
						},
					},
				},
			}),
			WantProtoObject: testresources.Environment1(),
			WantTable: new(`
			ID                                    NAME             DESCRIPTION                          CONTACT DETAILS
			e1a2b3c4-d5e6-7890-abcd-ef1234567890  metal-stack-dev  metal-stack development environment  ops@example.com
			`),
			WantWideTable: new(`
			ID                                    NAME             DESCRIPTION                          CONTACT DETAILS  CONSOLE PORT  AFTER LOGIN URL
			e1a2b3c4-d5e6-7890-abcd-ef1234567890  metal-stack-dev  metal-stack development environment  ops@example.com  5222          https://console.example.com
			`),
			Template: new("{{ .uuid }} {{ .name }}"),
			WantTemplate: new(`
			e1a2b3c4-d5e6-7890-abcd-ef1234567890 metal-stack-dev
			`),
			WantMarkdown: new(`
			| ID                                   | NAME            | DESCRIPTION                         | CONTACT DETAILS |
			|--------------------------------------|-----------------|-------------------------------------|-----------------|
			| e1a2b3c4-d5e6-7890-abcd-ef1234567890 | metal-stack-dev | metal-stack development environment | ops@example.com |
			`),
		},
		{
			Name:    "describe with alias",
			CmdArgs: []string{"admin", "env"},
			NewRootCmd: e2erootcmd.NewRootCmd(t, &e2erootcmd.TestConfig{
				ClientCalls: []client.ClientCall{
					{
						WantRequest: &adminv2.EnvironmentServiceGetRequest{},
						WantResponse: func() connect.AnyResponse {
							return connect.NewResponse(&adminv2.EnvironmentServiceGetResponse{
								Environment: testresources.Environment1(),
							})
						},
					},
				},
			}),
			WantProtoObject: testresources.Environment1(),
		},
		{
			Name:       "describe rejects positional args",
			CmdArgs:    []string{"admin", "environment", "some-id"},
			NewRootCmd: e2erootcmd.NewRootCmd(t, &e2erootcmd.TestConfig{}),
			WantErr:    fmt.Errorf(`unknown command "some-id" for "metalctlv2 admin environment"`),
		},
	}
	for _, tt := range tests {
		tt.TestCmd(t)
	}
}

func Test_AdminEnvironmentCmd_Update(t *testing.T) {
	tests := []*e2e.Test[adminv2.EnvironmentServiceUpdateResponse, *apiv2.Environment]{
		{
			Name: "update",
			CmdArgs: []string{"admin", "environment", "update",
				"--name", testresources.Environment1().Name,
				"--description", testresources.Environment1().Description,
				"--contact-details", *testresources.Environment1().ContactDetails,
				"--after-login-url", *testresources.Environment1().AfterLoginUrl,
			},
			NewRootCmd: e2erootcmd.NewRootCmd(t, &e2erootcmd.TestConfig{
				ClientCalls: []client.ClientCall{
					{
						WantRequest: &adminv2.EnvironmentServiceUpdateRequest{
							Name:           new(testresources.Environment1().Name),
							Description:    new(testresources.Environment1().Description),
							ContactDetails: testresources.Environment1().ContactDetails,
							AfterLoginUrl:  testresources.Environment1().AfterLoginUrl,
							UpdateMeta: &apiv2.UpdateMeta{
								LockingStrategy: apiv2.OptimisticLockingStrategy_OPTIMISTIC_LOCKING_STRATEGY_SERVER,
							},
						},
						WantResponse: func() connect.AnyResponse {
							return connect.NewResponse(&adminv2.EnvironmentServiceUpdateResponse{
								Environment: testresources.Environment1(),
							})
						},
					},
				},
			}),
			WantProtoObject: testresources.Environment1(),
			WantTable: new(`
			ID                                    NAME             DESCRIPTION                          CONTACT DETAILS
			e1a2b3c4-d5e6-7890-abcd-ef1234567890  metal-stack-dev  metal-stack development environment  ops@example.com
			`),
		},
		{
			Name:    "update only name",
			CmdArgs: []string{"admin", "env", "update", "--name", "new-name"},
			NewRootCmd: e2erootcmd.NewRootCmd(t, &e2erootcmd.TestConfig{
				ClientCalls: []client.ClientCall{
					{
						WantRequest: &adminv2.EnvironmentServiceUpdateRequest{
							Name: new("new-name"),
							UpdateMeta: &apiv2.UpdateMeta{
								LockingStrategy: apiv2.OptimisticLockingStrategy_OPTIMISTIC_LOCKING_STRATEGY_SERVER,
							},
						},
						WantResponse: func() connect.AnyResponse {
							env := testresources.Environment1()
							env.Name = "new-name"
							return connect.NewResponse(&adminv2.EnvironmentServiceUpdateResponse{
								Environment: env,
							})
						},
					},
				},
			}),
			WantTable: new(`
			ID                                    NAME      DESCRIPTION                          CONTACT DETAILS
			e1a2b3c4-d5e6-7890-abcd-ef1234567890  new-name  metal-stack development environment  ops@example.com
			`),
		},
		{
			Name:    "update from file",
			CmdArgs: append([]string{"admin", "environment", "update"}, e2e.AppendFromFileCommonArgs()...),
			NewRootCmd: e2erootcmd.NewRootCmd(t, &e2erootcmd.TestConfig{
				FsMocks: func(fs *afero.Afero) {
					require.NoError(t, fs.WriteFile(e2e.InputFilePath, e2e.MustMarshal(t, testresources.Environment1()), 0755))
				},
				ClientCalls: []client.ClientCall{
					{
						WantRequest: &adminv2.EnvironmentServiceUpdateRequest{
							Name:           new(testresources.Environment1().Name),
							Description:    new(testresources.Environment1().Description),
							ContactDetails: testresources.Environment1().ContactDetails,
							AfterLoginUrl:  testresources.Environment1().AfterLoginUrl,
							UpdateMeta: &apiv2.UpdateMeta{
								LockingStrategy: apiv2.OptimisticLockingStrategy_OPTIMISTIC_LOCKING_STRATEGY_SERVER,
							},
						},
						WantResponse: func() connect.AnyResponse {
							return connect.NewResponse(&adminv2.EnvironmentServiceUpdateResponse{
								Environment: testresources.Environment1(),
							})
						},
					},
				},
			}),
			WantTable: new(`
			ID                                    NAME             DESCRIPTION                          CONTACT DETAILS
			e1a2b3c4-d5e6-7890-abcd-ef1234567890  metal-stack-dev  metal-stack development environment  ops@example.com
			`),
			WantWideTable: new(`
			ID                                    NAME             DESCRIPTION                          CONTACT DETAILS  CONSOLE PORT  AFTER LOGIN URL
			e1a2b3c4-d5e6-7890-abcd-ef1234567890  metal-stack-dev  metal-stack development environment  ops@example.com  5222          https://console.example.com
			`),
			Template: new("{{ .uuid }} {{ .name }}"),
			WantTemplate: new(`
			e1a2b3c4-d5e6-7890-abcd-ef1234567890 metal-stack-dev
			`),
			WantMarkdown: new(`
			| ID                                   | NAME            | DESCRIPTION                         | CONTACT DETAILS |
			|--------------------------------------|-----------------|-------------------------------------|-----------------|
			| e1a2b3c4-d5e6-7890-abcd-ef1234567890 | metal-stack-dev | metal-stack development environment | ops@example.com |
			`),
		},
	}
	for _, tt := range tests {
		tt.TestCmd(t)
	}
}

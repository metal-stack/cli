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

const sizeImageConstraint1Table = `
ID             NAME          DESCRIPTION       IMAGE   CONSTRAINT
v1-medium-x86  constraint-a  first constraint  ubuntu  >= 24.04
`

func Test_AdminSizeImageConstraintCmd_List(t *testing.T) {
	tests := []*e2e.Test[adminv2.SizeImageConstraintServiceListResponse, []*apiv2.SizeImageConstraint]{
		{
			Name:    "list",
			CmdArgs: []string{"admin", "size", "imageconstraints", "list"},
			NewRootCmd: e2erootcmd.NewRootCmd(t, &e2erootcmd.TestConfig{
				ClientCalls: []client.ClientCall{
					{
						WantRequest: &adminv2.SizeImageConstraintServiceListRequest{
							Query: &apiv2.SizeImageConstraintQuery{},
						},
						WantResponse: func() connect.AnyResponse {
							return connect.NewResponse(&adminv2.SizeImageConstraintServiceListResponse{
								SizeImageConstraints: []*apiv2.SizeImageConstraint{
									testresources.SizeImageConstraint1(),
									testresources.SizeImageConstraint2(),
								},
							})
						},
					},
				},
			}),
			WantTable: new(`
ID             NAME          DESCRIPTION        IMAGE   CONSTRAINT
g1-medium-x86  constraint-b  second constraint  debian  >= 12
v1-medium-x86  constraint-a  first constraint   ubuntu  >= 24.04
			`),
			WantMarkdown: new(`
| ID            | NAME         | DESCRIPTION       | IMAGE  | CONSTRAINT |
|---------------|--------------|-------------------|--------|------------|
| g1-medium-x86 | constraint-b | second constraint | debian | >= 12      |
| v1-medium-x86 | constraint-a | first constraint  | ubuntu | >= 24.04   |
			`),
			Template: new("{{ .size }} {{ .name }}"),
			WantTemplate: new(`
g1-medium-x86 constraint-b
v1-medium-x86 constraint-a
			`),
		},
		{
			Name:    "list with filters",
			CmdArgs: []string{"admin", "size", "imageconstraints", "list", "--size", testresources.Size1().Id, "--name", "constraint-a", "--description", "first constraint"},
			NewRootCmd: e2erootcmd.NewRootCmd(t, &e2erootcmd.TestConfig{
				ClientCalls: []client.ClientCall{
					{
						WantRequest: &adminv2.SizeImageConstraintServiceListRequest{
							Query: &apiv2.SizeImageConstraintQuery{
								Size:        new(testresources.Size1().Id),
								Name:        new("constraint-a"),
								Description: new("first constraint"),
							},
						},
						WantResponse: func() connect.AnyResponse {
							return connect.NewResponse(&adminv2.SizeImageConstraintServiceListResponse{
								SizeImageConstraints: []*apiv2.SizeImageConstraint{
									testresources.SizeImageConstraint1(),
								},
							})
						},
					},
				},
			}),
			AssertExhaustiveArgs:     true,
			AssertExhaustiveExcludes: []string{"sort-by"},
			WantTable:                new(sizeImageConstraint1Table),
		},
	}
	for _, tt := range tests {
		tt.TestCmd(t)
	}
}

func Test_AdminSizeImageConstraintCmd_Describe(t *testing.T) {
	tests := []*e2e.Test[adminv2.SizeImageConstraintServiceGetResponse, *apiv2.SizeImageConstraint]{
		{
			Name:    "describe",
			CmdArgs: []string{"admin", "size", "imageconstraints", "describe", testresources.Size1().Id},
			NewRootCmd: e2erootcmd.NewRootCmd(t, &e2erootcmd.TestConfig{
				ClientCalls: []client.ClientCall{
					{
						WantRequest: &adminv2.SizeImageConstraintServiceGetRequest{
							Size: testresources.Size1().Id,
						},
						WantResponse: func() connect.AnyResponse {
							return connect.NewResponse(&adminv2.SizeImageConstraintServiceGetResponse{
								SizeImageConstraint: testresources.SizeImageConstraint1(),
							})
						},
					},
				},
			}),
			WantProtoObject: testresources.SizeImageConstraint1(),
			WantTable:       new(sizeImageConstraint1Table),
		},
	}
	for _, tt := range tests {
		tt.TestCmd(t)
	}
}

func Test_AdminSizeImageConstraintCmd_Delete(t *testing.T) {
	tests := []*e2e.Test[adminv2.SizeImageConstraintServiceDeleteResponse, *apiv2.SizeImageConstraint]{
		{
			Name:    "delete",
			CmdArgs: []string{"admin", "size", "imageconstraints", "delete", testresources.Size1().Id},
			NewRootCmd: e2erootcmd.NewRootCmd(t, &e2erootcmd.TestConfig{
				ClientCalls: []client.ClientCall{
					{
						WantRequest: &adminv2.SizeImageConstraintServiceDeleteRequest{
							Size: testresources.Size1().Id,
						},
						WantResponse: func() connect.AnyResponse {
							return connect.NewResponse(&adminv2.SizeImageConstraintServiceDeleteResponse{
								SizeImageConstraint: testresources.SizeImageConstraint1(),
							})
						},
					},
				},
			}),
			WantProtoObject: testresources.SizeImageConstraint1(),
			WantTable:       new(sizeImageConstraint1Table),
		},
	}
	for _, tt := range tests {
		tt.TestCmd(t)
	}
}

func Test_AdminSizeImageConstraintCmd_Create(t *testing.T) {
	createRequestFromResource := func() *adminv2.SizeImageConstraintServiceCreateRequest {
		r := testresources.SizeImageConstraint1()
		return &adminv2.SizeImageConstraintServiceCreateRequest{
			Size:             r.Size,
			ImageConstraints: r.ImageConstraints,
			Meta:             r.Meta,
			Name:             r.Name,
			Description:      r.Description,
		}
	}

	tests := []*e2e.Test[adminv2.SizeImageConstraintServiceCreateResponse, *apiv2.SizeImageConstraint]{
		{
			Name:    "create from file",
			CmdArgs: append([]string{"admin", "size", "imageconstraints", "create"}, e2e.AppendFromFileCommonArgs()...),
			NewRootCmd: e2erootcmd.NewRootCmd(t, &e2erootcmd.TestConfig{
				FsMocks: func(fs *afero.Afero) {
					require.NoError(t, fs.WriteFile(e2e.InputFilePath, e2e.MustMarshal(t, testresources.SizeImageConstraint1()), 0755))
				},
				ClientCalls: []client.ClientCall{
					{
						WantRequest: createRequestFromResource(),
						WantResponse: func() connect.AnyResponse {
							return connect.NewResponse(&adminv2.SizeImageConstraintServiceCreateResponse{
								SizeImageConstraint: testresources.SizeImageConstraint1(),
							})
						},
					},
				},
			}),
			WantTable: new(sizeImageConstraint1Table),
		},
		{
			Name: "create from flags",
			CmdArgs: []string{"admin", "size", "imageconstraints", "create",
				"--size", testresources.Size1().Id,
				"--name", "constraint-a",
				"--description", "first constraint",
				"--image-constraint", "ubuntu=>= 24.04",
				"--labels", "a=b",
			},
			NewRootCmd: e2erootcmd.NewRootCmd(t, &e2erootcmd.TestConfig{
				ClientCalls: []client.ClientCall{
					{
						WantRequest: createRequestFromResource(),
						WantResponse: func() connect.AnyResponse {
							return connect.NewResponse(&adminv2.SizeImageConstraintServiceCreateResponse{
								SizeImageConstraint: testresources.SizeImageConstraint1(),
							})
						},
					},
				},
			}),
			WantProtoObject: testresources.SizeImageConstraint1(),
			WantTable:       new(sizeImageConstraint1Table),
		},
		{
			Name:       "create with invalid image constraint",
			CmdArgs:    []string{"admin", "size", "imageconstraints", "create", "--size", testresources.Size1().Id, "--image-constraint", "ubuntu"},
			NewRootCmd: e2erootcmd.NewRootCmd(t, &e2erootcmd.TestConfig{}),
			WantErr:    fmt.Errorf(`invalid image constraint "ubuntu", must be in the form <image>=<semver-match>`),
		},
	}
	for _, tt := range tests {
		tt.TestCmd(t)
	}
}

func Test_AdminSizeImageConstraintCmd_Update(t *testing.T) {
	tests := []*e2e.Test[adminv2.SizeImageConstraintServiceUpdateResponse, *apiv2.SizeImageConstraint]{
		{
			Name:    "update from file",
			CmdArgs: append([]string{"admin", "size", "imageconstraints", "update"}, e2e.AppendFromFileCommonArgs()...),
			NewRootCmd: e2erootcmd.NewRootCmd(t, &e2erootcmd.TestConfig{
				FsMocks: func(fs *afero.Afero) {
					require.NoError(t, fs.WriteFile(e2e.InputFilePath, e2e.MustMarshal(t, testresources.SizeImageConstraint1()), 0755))
				},
				ClientCalls: []client.ClientCall{
					{
						WantRequest: &adminv2.SizeImageConstraintServiceUpdateRequest{
							Size: testresources.Size1().Id,
							UpdateMeta: &apiv2.UpdateMeta{
								LockingStrategy: apiv2.OptimisticLockingStrategy_OPTIMISTIC_LOCKING_STRATEGY_SERVER,
							},
							ImageConstraints: testresources.SizeImageConstraint1().ImageConstraints,
							Name:             testresources.SizeImageConstraint1().Name,
							Description:      testresources.SizeImageConstraint1().Description,
						},
						WantResponse: func() connect.AnyResponse {
							return connect.NewResponse(&adminv2.SizeImageConstraintServiceUpdateResponse{
								SizeImageConstraint: testresources.SizeImageConstraint1(),
							})
						},
					},
				},
			}),
			WantTable: new(sizeImageConstraint1Table),
		},
		{
			Name: "update from flags",
			CmdArgs: []string{"admin", "size", "imageconstraints", "update", testresources.Size1().Id,
				"--name", "constraint-a",
				"--description", "updated constraint",
				"--image-constraint", "ubuntu=>= 24.04",
				"--image-constraint", "debian=>= 12, < 14",
			},
			NewRootCmd: e2erootcmd.NewRootCmd(t, &e2erootcmd.TestConfig{
				ClientCalls: []client.ClientCall{
					{
						WantRequest: &adminv2.SizeImageConstraintServiceUpdateRequest{
							Size: testresources.Size1().Id,
							UpdateMeta: &apiv2.UpdateMeta{
								LockingStrategy: apiv2.OptimisticLockingStrategy_OPTIMISTIC_LOCKING_STRATEGY_SERVER,
							},
							ImageConstraints: []*apiv2.ImageConstraint{
								{Image: "ubuntu", SemverMatch: ">= 24.04"},
								{Image: "debian", SemverMatch: ">= 12, < 14"},
							},
							Name:        new("constraint-a"),
							Description: new("updated constraint"),
						},
						WantResponse: func() connect.AnyResponse {
							return connect.NewResponse(&adminv2.SizeImageConstraintServiceUpdateResponse{
								SizeImageConstraint: testresources.SizeImageConstraint1(),
							})
						},
					},
				},
			}),
			WantProtoObject: testresources.SizeImageConstraint1(),
			WantTable:       new(sizeImageConstraint1Table),
		},
	}
	for _, tt := range tests {
		tt.TestCmd(t)
	}
}

func Test_AdminSizeImageConstraintCmd_Apply(t *testing.T) {
	tests := []*e2e.Test[adminv2.SizeImageConstraintServiceUpdateResponse, *apiv2.SizeImageConstraint]{
		{
			Name:    "apply already exists",
			CmdArgs: append([]string{"admin", "size", "imageconstraints", "apply"}, e2e.AppendFromFileCommonArgs()...),
			NewRootCmd: e2erootcmd.NewRootCmd(t, &e2erootcmd.TestConfig{
				FsMocks: func(fs *afero.Afero) {
					require.NoError(t, fs.WriteFile(e2e.InputFilePath, e2e.MustMarshal(t, testresources.SizeImageConstraint1()), 0755))
				},
				ClientCalls: []client.ClientCall{
					{
						WantRequest: &adminv2.SizeImageConstraintServiceCreateRequest{
							Size:             testresources.Size1().Id,
							ImageConstraints: testresources.SizeImageConstraint1().ImageConstraints,
							Meta:             testresources.SizeImageConstraint1().Meta,
							Name:             testresources.SizeImageConstraint1().Name,
							Description:      testresources.SizeImageConstraint1().Description,
						},
						WantError: connect.NewError(connect.CodeAlreadyExists, fmt.Errorf("already exists")),
					},
					{
						WantRequest: &adminv2.SizeImageConstraintServiceUpdateRequest{
							Size: testresources.Size1().Id,
							UpdateMeta: &apiv2.UpdateMeta{
								LockingStrategy: apiv2.OptimisticLockingStrategy_OPTIMISTIC_LOCKING_STRATEGY_SERVER,
							},
							ImageConstraints: testresources.SizeImageConstraint1().ImageConstraints,
							Name:             testresources.SizeImageConstraint1().Name,
							Description:      testresources.SizeImageConstraint1().Description,
						},
						WantResponse: func() connect.AnyResponse {
							return connect.NewResponse(&adminv2.SizeImageConstraintServiceUpdateResponse{
								SizeImageConstraint: testresources.SizeImageConstraint1(),
							})
						},
					},
				},
			}),
			WantTable: new(sizeImageConstraint1Table),
		},
	}
	for _, tt := range tests {
		tt.TestCmd(t)
	}
}

func Test_AdminSizeImageConstraintCmd_Try(t *testing.T) {
	tests := []*e2e.Test[apiv2.SizeImageConstraintServiceTryResponse, any]{
		{
			Name:    "try possible",
			CmdArgs: []string{"admin", "size", "imageconstraints", "try", "--size", testresources.Size1().Id, "--image", testresources.Image1().Id},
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
			WantDefault: new("allocation is possible"),
		},
	}
	for _, tt := range tests {
		tt.TestCmd(t)
	}
}

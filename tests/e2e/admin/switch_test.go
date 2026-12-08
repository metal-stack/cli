package admin_e2e

import (
	"testing"

	"connectrpc.com/connect"
	"github.com/metal-stack/api/go/client"
	adminv2 "github.com/metal-stack/api/go/metalstack/admin/v2"
	apiv2 "github.com/metal-stack/api/go/metalstack/api/v2"
	e2erootcmd "github.com/metal-stack/cli/testing/e2e"
	"github.com/metal-stack/cli/tests/e2e/testresources"
	e2e "github.com/metal-stack/metal-lib/pkg/genericcli/e2e"
	"github.com/metal-stack/metal-lib/pkg/pointer"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/require"
)

func Test_AdminSwitchCmd_Describe(t *testing.T) {
	tests := []*e2e.Test[adminv2.SwitchServiceGetResponse, *apiv2.Switch]{
		{
			Name:    "describe",
			CmdArgs: []string{"admin", "switch", "describe", testresources.Switch2().Id},
			NewRootCmd: e2erootcmd.NewRootCmd(t, &e2erootcmd.TestConfig{
				ClientCalls: []client.ClientCall{
					{
						WantRequest: &adminv2.SwitchServiceGetRequest{
							Id: testresources.Switch2().Id,
						},
						WantResponse: func() connect.AnyResponse {
							return connect.NewResponse(&adminv2.SwitchServiceGetResponse{
								Switch: testresources.Switch2(),
							})
						},
					},
				},
			}),
			WantProtoObject: testresources.Switch2(),
			WantDefault: new(`
id: leaf02
meta:
    createdAt: "2000-01-01T00:00:00Z"
description: leaf switch 2
rack: rack-1
room: room-2
partition: fra-equ01
managementIp: 10.0.0.2
managementUser: admin
os:
    vendor: SWITCH_OS_VENDOR_SONIC
    version: 4.2.0
    metalCoreVersion: v0.9.1 (abc1234), tags/v0.9.1
lastSync:
    time: "2000-01-01T00:00:00Z"
    duration: 0.200s
            `),
		},
	}
	for _, tt := range tests {
		tt.TestCmd(t)
	}
}

func Test_AdminSwitchCmd_List(t *testing.T) {
	tests := []*e2e.Test[adminv2.SwitchServiceListResponse, apiv2.Switch]{
		{
			Name:    "list",
			CmdArgs: []string{"admin", "switch", "list"},
			NewRootCmd: e2erootcmd.NewRootCmd(t, &e2erootcmd.TestConfig{
				ClientCalls: []client.ClientCall{
					{
						WantRequest: &adminv2.SwitchServiceListRequest{
							Query: &apiv2.SwitchQuery{
								Os: &apiv2.SwitchOSQuery{},
							},
						},
						WantResponse: func() connect.AnyResponse {
							return connect.NewResponse(&adminv2.SwitchServiceListResponse{
								Switches: []*apiv2.Switch{
									testresources.Switch1(),
									testresources.Switch2(),
								},
							})
						},
					},
				},
			}),
			WantTable: new(`
            ID      PARTITION  RACK    OS  METALCORE         STATUS  LAST SYNC
            leaf01  fra-equ01  rack-1  🦔  v0.9.1 (abc1234)  ●
            leaf02  fra-equ01  rack-1  🦔  v0.9.1 (abc1234)  ●
            `),
			WantWideTable: new(`
            ID      PARTITION  RACK    OS             METALCORE         IP        MODE         LAST SYNC  SYNC DURATION  LAST ERROR
            leaf01  fra-equ01  rack-1  SONiC (4.2.0)  v0.9.1 (abc1234)  10.0.0.1  operational             100ms
            leaf02  fra-equ01  rack-1  SONiC (4.2.0)  v0.9.1 (abc1234)  10.0.0.2  operational             200ms
            `),
			Template: new("{{ .id }} {{ .partition }}"),
			WantTemplate: new(`
leaf01 fra-equ01
leaf02 fra-equ01
            `),
			WantMarkdown: new(`
            | ID     | PARTITION | RACK   | OS | METALCORE        | STATUS | LAST SYNC |
            |--------|-----------|--------|----|------------------|--------|-----------|
            | leaf01 | fra-equ01 | rack-1 | 🦔 | v0.9.1 (abc1234) | ●      |           |
            | leaf02 | fra-equ01 | rack-1 | 🦔 | v0.9.1 (abc1234) | ●      |           |
            `),
		},
	}
	for _, tt := range tests {
		tt.TestCmd(t)
	}
}

func Test_AdminSwitchCmd_Delete(t *testing.T) {
	tests := []*e2e.Test[adminv2.SwitchServiceDeleteResponse, *apiv2.Switch]{
		{
			Name:    "delete",
			CmdArgs: []string{"admin", "switch", "delete", testresources.Switch2().Id},
			NewRootCmd: e2erootcmd.NewRootCmd(t, &e2erootcmd.TestConfig{
				ClientCalls: []client.ClientCall{
					{
						WantRequest: &adminv2.SwitchServiceDeleteRequest{
							Id: testresources.Switch2().Id,
						},
						WantResponse: func() connect.AnyResponse {
							return connect.NewResponse(&adminv2.SwitchServiceDeleteResponse{
								Switch: testresources.Switch2(),
							})
						},
					},
				},
			}),
			WantProtoObject: testresources.Switch2(),
		},
	}
	for _, tt := range tests {
		tt.TestCmd(t)
	}
}

func Test_AdminSwitchCmd_Update(t *testing.T) {
	tests := []*e2e.Test[adminv2.SwitchServiceUpdateResponse, *apiv2.Switch]{
		{
			Name:    "update from file",
			CmdArgs: append([]string{"admin", "switch", "update"}, e2e.AppendFromFileCommonArgs()...),
			NewRootCmd: e2erootcmd.NewRootCmd(t,
				&e2erootcmd.TestConfig{
					FsMocks: func(fs *afero.Afero) {
						require.NoError(t, fs.WriteFile(e2e.InputFilePath, e2e.MustMarshal(t, testresources.Switch2()), 0755))
					},
					ClientCalls: []client.ClientCall{
						{
							WantRequest: &adminv2.SwitchServiceUpdateRequest{
								UpdateMeta: &apiv2.UpdateMeta{
									LockingStrategy: apiv2.OptimisticLockingStrategy_OPTIMISTIC_LOCKING_STRATEGY_SERVER,
								},
								Id:             testresources.Switch2().Id,
								Description:    new(testresources.Switch2().Description),
								ManagementIp:   new(testresources.Switch2().ManagementIp),
								ManagementUser: testresources.Switch2().ManagementUser,
								Os:             testresources.Switch2().Os,
								ReplaceMode:    new(testresources.Switch2().ReplaceMode),
							},
							WantResponse: func() connect.AnyResponse {
								return connect.NewResponse(&adminv2.SwitchServiceUpdateResponse{
									Switch: testresources.Switch2(),
								})
							},
						},
					},
				}),
			WantTable: new(`
            ID      PARTITION  RACK    OS  METALCORE         STATUS  LAST SYNC
            leaf02  fra-equ01  rack-1  🦔  v0.9.1 (abc1234)  ●
                    `),
			WantWideTable: new(`
            ID      PARTITION  RACK    OS             METALCORE         IP        MODE         LAST SYNC  SYNC DURATION  LAST ERROR
            leaf02  fra-equ01  rack-1  SONiC (4.2.0)  v0.9.1 (abc1234)  10.0.0.2  operational             200ms
                    `),
			Template:     new("{{ .id }} {{ .os.metal_core_version }}"),
			WantTemplate: new(`leaf02 v0.9.1 (abc1234), tags/v0.9.1`),
			WantMarkdown: new(`
            | ID     | PARTITION | RACK   | OS | METALCORE        | STATUS | LAST SYNC |
            |--------|-----------|--------|----|------------------|--------|-----------|
            | leaf02 | fra-equ01 | rack-1 | 🦔 | v0.9.1 (abc1234) | ●      |           |
                    `),
		},
	}
	for _, tt := range tests {
		tt.TestCmd(t)
	}
}

func Test_AdminSwitchCmd_ConnectedMachines(t *testing.T) {
	tests := []*e2e.Test[adminv2.SwitchServiceConnectedMachinesResponse, *apiv2.Switch]{
		{
			Name: "connected machines",
			CmdArgs: []string{
				"admin",
				"switch",
				"connected-machines",
				"--id", testresources.Switch1().Id,
				"--machine-id", testresources.SwitchWithMachines1().Connections[0].Machine.Uuid,
				"--partition", testresources.Switch1().Partition,
				"--rack", pointer.SafeDeref(testresources.Switch1().Rack),
				"--size", testresources.SwitchWithMachines1().Connections[0].Machine.Size.Id,
				"--last-event-error-threshold=8h",
			},
			AssertExhaustiveArgs: true,
			NewRootCmd: e2erootcmd.NewRootCmd(t, &e2erootcmd.TestConfig{
				ClientCalls: []client.ClientCall{
					{
						WantRequest: &adminv2.SwitchServiceConnectedMachinesRequest{
							Query: &apiv2.SwitchQuery{
								Partition:          &testresources.Switch1().Partition,
								Id:                 &testresources.Switch1().Id,
								Rack:               testresources.Switch1().Rack,
								ConnectedMachineId: nil, // machine query uuid is already sufficient
							},
							MachineQuery: &apiv2.MachineQuery{
								Uuid:      &testresources.SwitchWithMachines1().Connections[0].Machine.Uuid,
								Partition: &testresources.Switch1().Partition,
								Size:      &testresources.SwitchWithMachines1().Connections[0].Machine.Size.Id,
								Rack:      testresources.Switch1().Rack,
							},
						},
						WantResponse: func() connect.AnyResponse {
							return connect.NewResponse(&adminv2.SwitchServiceConnectedMachinesResponse{
								SwitchesWithMachines: []*apiv2.SwitchWithMachines{testresources.SwitchWithMachines1()},
							})
						},
					},
				},
			}),
			WantTable: new(`
            ID                                       NIC NAME        IDENTIFIER           PARTITION  RACK    SIZE      PRODUCT SERIAL  CHASSIS SERIAL
            leaf01                                                                        fra-equ01  rack-1
            └─╴d1a30c48-f2a7-4b6b-955c-579d93c67677  Ethernet0 (up)  oid:0x1000000000001  fra-equ01  rack-1  m1-small  ps-1            cs-1
            `),
		},
	}
	for _, tt := range tests {
		tt.TestCmd(t)
	}
}

func Test_AdminSwitchCmd_Detail(t *testing.T) {
	tests := []*e2e.Test[adminv2.SwitchServiceListResponse, apiv2.Switch]{
		{
			Name:    "list",
			CmdArgs: []string{"admin", "switch", "detail", testresources.Switch1().Id},
			NewRootCmd: e2erootcmd.NewRootCmd(t, &e2erootcmd.TestConfig{
				ClientCalls: []client.ClientCall{
					{
						WantRequest: &adminv2.SwitchServiceListRequest{
							Query: &apiv2.SwitchQuery{
								Os: &apiv2.SwitchOSQuery{},
							},
						},
						WantResponse: func() connect.AnyResponse {
							return connect.NewResponse(&adminv2.SwitchServiceListResponse{
								Switches: []*apiv2.Switch{
									testresources.Switch1(),
								},
							})
						},
					},
				},
			}),
			WantTable: new(`
            PARTITION  RACK    SWITCH  PORT       MACHINE  VNI - FILTER  CIDR - FILTER
            fra-equ01  rack-1  leaf01  Ethernet0  id1      10001         10.0.0.0/24
                                                           10002         192.168.100.0/24
            `),
			Template:     new("{{ .id }} {{ .partition }} {{ .rack }}"),
			WantTemplate: new(`leaf01 fra-equ01 rack-1`),
			WantMarkdown: new(`
            | PARTITION | RACK   | SWITCH | PORT      | MACHINE | VNI - FILTER | CIDR - FILTER    |
            |-----------|--------|--------|-----------|---------|--------------|------------------|
            | fra-equ01 | rack-1 | leaf01 | Ethernet0 | id1     | 10001        | 10.0.0.0/24      |
            |           |        |        |           |         | 10002        | 192.168.100.0/24 |
            `),
		},
	}
	for _, tt := range tests {
		tt.TestCmd(t)
	}
}

func Test_AdminSwitchCmd_Migrate(t *testing.T) {
	tests := []*e2e.Test[adminv2.SwitchServiceMigrateResponse, *apiv2.Switch]{
		{
			Name:    "describe",
			CmdArgs: []string{"admin", "switch", "migrate", testresources.Switch1().Id, testresources.Switch2().Id},
			NewRootCmd: e2erootcmd.NewRootCmd(t, &e2erootcmd.TestConfig{
				ClientCalls: []client.ClientCall{
					{
						WantRequest: &adminv2.SwitchServiceMigrateRequest{
							OldSwitch: testresources.Switch1().Id,
							NewSwitch: testresources.Switch2().Id,
						},
						WantResponse: func() connect.AnyResponse {
							return connect.NewResponse(&adminv2.SwitchServiceMigrateResponse{
								Switch: testresources.Switch2(),
							})
						},
					},
				},
			}),
			WantDefault: new(`
switch:
    id: leaf02
    meta:
        createdAt: "2000-01-01T00:00:00Z"
    description: leaf switch 2
    rack: rack-1
    room: room-2
    partition: fra-equ01
    managementIp: 10.0.0.2
    managementUser: admin
    os:
        vendor: SWITCH_OS_VENDOR_SONIC
        version: 4.2.0
        metalCoreVersion: v0.9.1 (abc1234), tags/v0.9.1
    lastSync:
        time: "2000-01-01T00:00:00Z"
        duration: 0.200s
`),
		},
	}
	for _, tt := range tests {
		tt.TestCmd(t)
	}
}

func Test_AdminSwitchCmd_Port(t *testing.T) {
	tests := []*e2e.Test[adminv2.SwitchServicePortResponse, *apiv2.Switch]{
		{
			Name:    "port up",
			CmdArgs: []string{"admin", "switch", "port", "up", testresources.Switch1().Id, "--port", testresources.Nic1().Name},
			NewRootCmd: e2erootcmd.NewRootCmd(t, &e2erootcmd.TestConfig{
				ClientCalls: []client.ClientCall{
					{
						WantRequest: &adminv2.SwitchServicePortRequest{
							Id:      testresources.Switch1().Id,
							NicName: testresources.Nic1().Name,
							Status:  apiv2.SwitchPortStatus_SWITCH_PORT_STATUS_UP,
						},
						WantResponse: func() connect.AnyResponse {
							return connect.NewResponse(&adminv2.SwitchServicePortResponse{
								Switch: testresources.Switch1(),
							})
						},
					},
				},
			}),
			Template:     new("{{ .Actual.machine_id }} {{ .Actual.nic.name }} {{ .Desired.name }}"),
			WantTemplate: new(`id1 Ethernet0 Ethernet0`),
			WantDefault: new(`
---
Actual:
  machine_id: id1
  nic:
    bgp_filter:
      cidrs:
      - 10.0.0.0/24
      - 192.168.100.0/24
      vnis:
      - "10001"
      - "10002"
    bgp_port_state:
      accepted_prefix_counter: 118
      bgp_state: 6
      bgp_timer_up_established:
        seconds: 946677600
      neighbor: 10.0.0.2
      peer_group: TOR-LEAFS
      sent_prefix_counter: 120
      vrf_name: default
    identifier: oid:0x1000000000001
    name: Ethernet0
    state:
      actual: 1
      desired: 1
    vrf: default
Desired:
  bgp_filter:
    cidrs:
    - 10.0.0.0/24
    - 192.168.100.0/24
    vnis:
    - "10001"
    - "10002"
  bgp_port_state:
    accepted_prefix_counter: 118
    bgp_state: 6
    bgp_timer_up_established:
      seconds: 946677600
    neighbor: 10.0.0.2
    peer_group: TOR-LEAFS
    sent_prefix_counter: 120
    vrf_name: default
  identifier: oid:0x1000000000001
  name: Ethernet0
  state:
    actual: 1
    desired: 1
  vrf: default
`),
		},
		{
			Name:    "down",
			CmdArgs: []string{"admin", "switch", "port", "down", testresources.Switch1().Id, "--port", testresources.Nic1().Name},
			NewRootCmd: e2erootcmd.NewRootCmd(t, &e2erootcmd.TestConfig{
				ClientCalls: []client.ClientCall{
					{
						WantRequest: &adminv2.SwitchServicePortRequest{
							Id:      testresources.Switch1().Id,
							NicName: testresources.Nic1().Name,
							Status:  apiv2.SwitchPortStatus_SWITCH_PORT_STATUS_DOWN,
						},
						WantResponse: func() connect.AnyResponse {
							return connect.NewResponse(&adminv2.SwitchServicePortResponse{
								Switch: testresources.Switch1(),
							})
						},
					},
				},
			}),
			Template:     new("{{ .Actual.machine_id }} {{ .Actual.nic.name }} {{ .Desired.name }}"),
			WantTemplate: new(`id1 Ethernet0 Ethernet0`),
			WantDefault: new(`
---
Actual:
  machine_id: id1
  nic:
    bgp_filter:
      cidrs:
      - 10.0.0.0/24
      - 192.168.100.0/24
      vnis:
      - "10001"
      - "10002"
    bgp_port_state:
      accepted_prefix_counter: 118
      bgp_state: 6
      bgp_timer_up_established:
        seconds: 946677600
      neighbor: 10.0.0.2
      peer_group: TOR-LEAFS
      sent_prefix_counter: 120
      vrf_name: default
    identifier: oid:0x1000000000001
    name: Ethernet0
    state:
      actual: 1
      desired: 1
    vrf: default
Desired:
  bgp_filter:
    cidrs:
    - 10.0.0.0/24
    - 192.168.100.0/24
    vnis:
    - "10001"
    - "10002"
  bgp_port_state:
    accepted_prefix_counter: 118
    bgp_state: 6
    bgp_timer_up_established:
      seconds: 946677600
    neighbor: 10.0.0.2
    peer_group: TOR-LEAFS
    sent_prefix_counter: 120
    vrf_name: default
  identifier: oid:0x1000000000001
  name: Ethernet0
  state:
    actual: 1
    desired: 1
  vrf: default
            `),
		},
	}
	for _, tt := range tests {
		tt.TestCmd(t)
	}
}

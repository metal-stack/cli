package tableprinters

import (
	"fmt"
	"math"
	"strings"
	"time"

	adminv2 "github.com/metal-stack/api/go/metalstack/admin/v2"
	apiv2 "github.com/metal-stack/api/go/metalstack/api/v2"

	"github.com/metal-stack/cli/cmd/config"
	"github.com/metal-stack/metal-lib/pkg/genericcli/printers"
	"github.com/metal-stack/metal-lib/pkg/pointer"
)

const (
	dot             = "●"
	nbr             = " "
	halfpie         = "◒"
	threequarterpie = "◕"
	poweron         = "⏻"
	powersleep      = "⏾"
	ledon           = "🟒"
)

type TablePrinter struct {
	t                       *printers.TablePrinter
	lastEventErrorThreshold time.Duration
}

func New() *TablePrinter {
	return &TablePrinter{}
}

func (t *TablePrinter) SetPrinter(printer *printers.TablePrinter) {
	t.t = printer
}

func (t *TablePrinter) SetLastEventErrorThreshold(threshold time.Duration) {
	t.lastEventErrorThreshold = threshold
}

func (t *TablePrinter) ToHeaderAndRows(data any, wide bool) ([]string, [][]string, error) {
	switch d := data.(type) {

	case *apiv2.AuditTrace:
		return t.AuditTable(pointer.WrapInSlice(d), wide)
	case []*apiv2.AuditTrace:
		return t.AuditTable(d, wide)

	case *config.Contexts:
		return t.ContextTable(d, wide)

	case *apiv2.Component:
		return t.ComponentTable(pointer.WrapInSlice(d), wide)
	case []*apiv2.Component:
		return t.ComponentTable(d, wide)

	case *apiv2.Environment:
		return t.EnvironmentTable(pointer.WrapInSlice(d), wide)
	case []*apiv2.Environment:
		return t.EnvironmentTable(d, wide)

	case *apiv2.FilesystemLayout:
		return t.FilesystemTable(pointer.WrapInSlice(d), wide)
	case []*apiv2.FilesystemLayout:
		return t.FilesystemTable(d, wide)

	case *apiv2.Network:
		return t.NetworkTable(pointer.WrapInSlice(d), wide)
	case []*apiv2.Network:
		return t.NetworkTable(d, wide)

	case *apiv2.Machine:
		return t.MachineTable(pointer.WrapInSlice(d), wide)
	case []*apiv2.Machine:
		return t.MachineTable(d, wide)

	case *apiv2.MachineBMCDetails:
		return t.MachineBMCTable(pointer.WrapInSlice(d), wide)
	case []*apiv2.MachineBMCDetails:
		return t.MachineBMCTable(d, wide)

	case *adminv2.MachineWithLiveliness:
		return t.HousekeepingMachineLivelinessTable(pointer.WrapInSlice(d), wide)
	case []*adminv2.MachineWithLiveliness:
		return t.HousekeepingMachineLivelinessTable(d, wide)

	case *apiv2.IP:
		return t.IPTable(pointer.WrapInSlice(d), wide)
	case []*apiv2.IP:
		return t.IPTable(d, wide)

	case *apiv2.Image:
		return t.ImageTable(pointer.WrapInSlice(d), wide)
	case []*apiv2.Image:
		return t.ImageTable(d, wide)
	case *apiv2.ImageUsage:
		return t.ImageUsageTable(pointer.WrapInSlice(d), wide)
	case []*apiv2.ImageUsage:
		return t.ImageUsageTable(d, wide)

	case *apiv2.Project:
		return t.ProjectTable(pointer.WrapInSlice(d), wide)
	case []*apiv2.Project:
		return t.ProjectTable(d, wide)
	case *apiv2.ProjectInvite:
		return t.ProjectInviteTable(pointer.WrapInSlice(d), wide)
	case []*apiv2.ProjectInvite:
		return t.ProjectInviteTable(d, wide)
	case *apiv2.ProjectMember:
		return t.ProjectMemberTable(pointer.WrapInSlice(d), wide)
	case []*apiv2.ProjectMember:
		return t.ProjectMemberTable(d, wide)

	case *adminv2.TaskInfo:
		return t.TaskTable(pointer.WrapInSlice(d), wide)
	case []*adminv2.TaskInfo:
		return t.TaskTable(d, wide)
	case *adminv2.TaskServiceQueuesResponse:
		return t.TaskQueueTable(d, wide)

	case *apiv2.Partition:
		return t.PartitionTable(pointer.WrapInSlice(d), wide)
	case []*apiv2.Partition:
		return t.PartitionTable(d, wide)
	case *adminv2.PartitionCapacity:
		return t.PartitionCapacityTable(pointer.WrapInSlice(d), wide)
	case []*adminv2.PartitionCapacity:
		return t.PartitionCapacityTable(d, wide)

	case *apiv2.Token:
		return t.TokenTable(pointer.WrapInSlice(d), wide)
	case []*apiv2.Token:
		return t.TokenTable(d, wide)

	case *apiv2.Tenant:
		return t.TenantTable(pointer.WrapInSlice(d), wide)
	case []*apiv2.Tenant:
		return t.TenantTable(d, wide)
	case *apiv2.TenantInvite:
		return t.TenantInviteTable(pointer.WrapInSlice(d), wide)
	case []*apiv2.TenantInvite:
		return t.TenantInviteTable(d, wide)
	case *apiv2.TenantMember:
		return t.TenantMemberTable(pointer.WrapInSlice(d), wide)
	case []*apiv2.TenantMember:
		return t.TenantMemberTable(d, wide)

	case *apiv2.Health:
		return t.HealthTable(pointer.WrapInSlice(d), wide)
	case []*apiv2.Health:
		return t.HealthTable(d, wide)

	case *apiv2.Size:
		return t.SizeTable(pointer.WrapInSlice(d), wide)
	case []*apiv2.Size:
		return t.SizeTable(d, wide)

	case *apiv2.SizeImageConstraint:
		return t.SizeImageConstraintTable(pointer.WrapInSlice(d), wide)
	case []*apiv2.SizeImageConstraint:
		return t.SizeImageConstraintTable(d, wide)

	case *apiv2.SizeReservation:
		return t.SizeReservationTable(pointer.WrapInSlice(d), wide)
	case []*apiv2.SizeReservation:
		return t.SizeReservationTable(d, wide)

	case []*apiv2.Switch:
		return t.SwitchTable(d, wide)
	case []SwitchDetail:
		return t.SwitchDetailTable(d)
	case *adminv2.SwitchServiceConnectedMachinesResponse:
		return t.SwitchWithConnectedMachinesTable(d.SwitchesWithMachines, wide)

	case *apiv2.User:
		return t.UserTable(pointer.WrapInSlice(d), wide)
	case []*apiv2.User:
		return t.UserTable(d, wide)

	case *apiv2.VPNNode:
		return t.VPNTable(pointer.WrapInSlice(d), wide)
	case []*apiv2.VPNNode:
		return t.VPNTable(d, wide)

	default:
		return nil, nil, fmt.Errorf("unknown table printer for type: %T", d)
	}
}

func humanizeDuration(duration time.Duration) string {
	days := int64(duration.Hours() / 24)
	hours := int64(math.Mod(duration.Hours(), 24))
	minutes := int64(math.Mod(duration.Minutes(), 60))
	seconds := int64(math.Mod(duration.Seconds(), 60))

	chunks := []struct {
		singularName string
		amount       int64
	}{
		{"d", days},
		{"h", hours},
		{"m", minutes},
		{"s", seconds},
	}

	parts := []string{}

	for _, chunk := range chunks {
		switch chunk.amount {
		case 0:
			continue
		default:
			parts = append(parts, fmt.Sprintf("%d%s", chunk.amount, chunk.singularName))
		}
	}

	if len(parts) == 0 {
		return "0s"
	}
	if len(parts) > 2 {
		parts = parts[:2]
	}
	return strings.Join(parts, " ")
}

package completion

import (
	adminv2 "github.com/metal-stack/api/go/metalstack/admin/v2"
	apiv2 "github.com/metal-stack/api/go/metalstack/api/v2"
	"github.com/spf13/cobra"
)

func (c *Completion) Machine(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	req := &apiv2.MachineServiceListRequest{
		Project: c.Proj,
	}

	if project, _ := cmd.Flags().GetString("project"); project != "" {
		req.Project = project
	}

	resp, err := c.Client.Apiv2().Machine().List(cmd.Context(), req)
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}

	var names []string

	for _, m := range resp.Machines {
		name := m.Uuid
		if m.Allocation != nil {
			name = m.Uuid + "\t" + m.Allocation.Hostname
		}
		names = append(names, name)
	}

	return names, cobra.ShellCompDirectiveNoFileComp
}

func (c *Completion) AdminMachine(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	q := &adminv2.MachineServiceListRequest{}

	// this is a bit rough from the approach, but I have no better idea
	if partitionID, _ := cmd.Flags().GetString("partition"); partitionID != "" {
		q.Query = &apiv2.MachineQuery{
			Partition: &partitionID,
		}
	}

	resp, err := c.Client.Adminv2().Machine().List(cmd.Context(), q)
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}

	var names []string

	for _, m := range resp.Machines {
		name := m.Uuid
		if m.Allocation != nil {
			name = m.Uuid + "\t" + m.Allocation.Hostname
		}
		names = append(names, name)
	}

	return names, cobra.ShellCompDirectiveNoFileComp
}

func (c *Completion) Firewall(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	resp, err := c.Client.Adminv2().Machine().List(cmd.Context(), &adminv2.MachineServiceListRequest{
		Query: &apiv2.MachineQuery{
			Allocation: &apiv2.MachineAllocationQuery{
				AllocationType: apiv2.MachineAllocationType_MACHINE_ALLOCATION_TYPE_FIREWALL.Enum(),
			},
		},
	})
	if err != nil {
		return nil, cobra.ShellCompDirectiveError
	}

	var names []string

	for _, m := range resp.Machines {
		name := m.Uuid + "\t" + m.Allocation.Hostname
		names = append(names, name)
	}

	return names, cobra.ShellCompDirectiveNoFileComp
}

func (c *Completion) BMCCommands(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	return c.genericEnums(apiv2.MachineBMCCommand_name)
}

func (c *Completion) MachineState(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	return c.genericEnums(apiv2.MachineState_name)
}

func (c *Completion) MachineAllocationType(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	return c.genericEnums(apiv2.MachineAllocationType_name)
}

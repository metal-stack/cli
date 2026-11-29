package mcp

import (
	"log"
	"os/exec"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
)

func TestMCPServer(t *testing.T) {
	t.SkipNow()
	ctx := t.Context()
	// Create a new client, with no features.
	client := mcp.NewClient(&mcp.Implementation{Name: "mcp-client", Version: "v1.0.0"}, nil)

	// Connect to a server over stdin/stdout.
	transport := &mcp.CommandTransport{Command: exec.Command("/home/stefan/bin/m", "mcp")}
	session, err := client.Connect(ctx, transport, nil)
	require.NoError(t, err)
	defer func() {
		_ = session.Close()
	}()

	tools, err := session.ListTools(ctx, &mcp.ListToolsParams{})
	require.NoError(t, err)
	for _, tool := range tools.Tools {
		t.Logf("%s: %s", tool.Name, tool.Description)
		require.NotEmpty(t, tool.Description)
		require.NotContains(t, tool.Description, "Calls the ", "no proto comment found for %s", tool.Name)
	}

	// Call a tool on the server.
	params := &mcp.CallToolParams{
		Name:      "api_v2_partition_list",
		Arguments: map[string]any{},
	}
	res, err := session.CallTool(ctx, params)
	require.NoError(t, err)
	if res.IsError {
		t.Logf("tool failed %v", res.Content)
	}
	for _, c := range res.Content {
		log.Print(c.(*mcp.TextContent).Text)
	}
	t.Fail()
}

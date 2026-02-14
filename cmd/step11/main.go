// Step 11: Your First MCP Client
//
// This step demonstrates:
// - Connecting to an MCP server
// - Discovering available tools at runtime
// - Calling tools through the MCP protocol
// - Using CommandTransport to launch stdio servers
//
// MCP clients discover tools dynamically - they never see the server's code.
// Any MCP client can talk to any MCP server through the standard protocol.
//
// Run: go run ./cmd/step11
//
// This will:
// 1. Launch the step 10 MCP server as a subprocess
// 2. Connect to it via stdio
// 3. Discover available tools
// 4. Call the weather tool
// 5. Display the results

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os/exec"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	fmt.Println("🔌 Step 11: MCP Client")
	fmt.Println("=" + string(make([]byte, 50)))
	fmt.Println()

	ctx := context.Background()

	// Launch the step 10 MCP server as a subprocess
	// The server communicates via stdin/stdout
	fmt.Println("1. Launching MCP server (step 10)...")
	serverCmd := exec.Command("go", "run", "./cmd/step10")
	transport := &mcp.CommandTransport{Command: serverCmd}

	// Create MCP client
	client := mcp.NewClient(&mcp.Implementation{
		Name:    "weather-client",
		Version: "1.0.0",
	}, nil)

	// Connect to the server
	fmt.Println("2. Connecting to server...")
	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer session.Close()

	fmt.Printf("   ✓ Connected to: %s v%s\n",
		session.InitializeResult().ServerInfo.Name,
		session.InitializeResult().ServerInfo.Version)
	fmt.Println()

	// Discover available tools
	fmt.Println("3. Discovering available tools...")
	if session.InitializeResult().Capabilities.Tools == nil {
		log.Fatal("Server does not support tools")
	}

	toolCount := 0
	for tool, err := range session.Tools(ctx, nil) {
		if err != nil {
			log.Fatalf("Failed to list tools: %v", err)
		}
		toolCount++
		fmt.Printf("   • %s: %s\n", tool.Name, tool.Description)

		// Print input schema
		if tool.InputSchema != nil {
			schemaJSON, _ := json.MarshalIndent(tool.InputSchema, "     ", "  ")
			fmt.Printf("     Input: %s\n", schemaJSON)
		}
	}
	fmt.Printf("   ✓ Found %d tool(s)\n", toolCount)
	fmt.Println()

	// Call the weather tool
	fmt.Println("4. Calling tool: get_weather")
	fmt.Println("   Location: Tokyo")

	// Marshal arguments to JSON
	args, _ := json.Marshal(map[string]any{
		"location": "Tokyo",
	})

	result, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "get_weather",
		Arguments: json.RawMessage(args),
	})
	if err != nil {
		log.Fatalf("Failed to call tool: %v", err)
	}

	// Display results
	fmt.Println()
	fmt.Println("5. Tool Result:")
	if result.IsError {
		fmt.Println("   ❌ Error occurred")
	}

	for _, content := range result.Content {
		switch c := content.(type) {
		case *mcp.TextContent:
			fmt.Printf("   📝 %s\n", c.Text)
		case *mcp.ImageContent:
			fmt.Printf("   🖼️  Image: %s\n", c.MIMEType)
		case *mcp.EmbeddedResource:
			fmt.Printf("   📄 Resource: %s\n", c.Resource.URI)
		}
	}
	fmt.Println()

	fmt.Println("✅ MCP client demo complete!")
	fmt.Println()
	fmt.Println("What you learned:")
	fmt.Println("  • MCP clients discover tools dynamically via tools/list")
	fmt.Println("  • Tool calls use the standardized tools/call protocol")
	fmt.Println("  • The client never sees the server's implementation")
	fmt.Println("  • Any MCP client can talk to any MCP server")
}

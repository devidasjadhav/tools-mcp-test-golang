// Step 10: Your First MCP Server
//
// This step demonstrates:
// - Building a tool server using MCP (Model Context Protocol)
// - Auto-generating JSON Schema from Go structs
// - Exposing tools via stdio transport
// - One MCP tool definition replaces manual JSON Schema
//
// MCP is a standard protocol for exposing tools to AI systems.
// Servers expose tools, clients discover and call them.
//
// Run: go run ./cmd/step10
//
// The server runs in stdio mode - it communicates via stdin/stdout
// using JSON-RPC 2.0 protocol. Test it with an MCP client (step 11).

package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// WeatherArgs defines the input schema for the weather tool
type WeatherArgs struct {
	Location string `json:"location" jsonschema:"The city name (e.g. 'Tokyo', 'Paris', 'London')"`
}

func main() {
	// Create MCP server with implementation info
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "weather-server",
		Version: "1.0.0",
	}, nil)

	// Register the weather tool
	// MCP auto-generates JSON Schema from the WeatherArgs struct
	// using 'json' and 'jsonschema' struct tags
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_weather",
		Description: "Get current weather information for a location. Use this for weather-related questions.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args WeatherArgs) (*mcp.CallToolResult, any, error) {
		// Mock weather data
		weatherData := map[string]map[string]string{
			"tokyo":    {"location": "Tokyo", "temperature": "24°C", "condition": "Sunny", "humidity": "55%"},
			"paris":    {"location": "Paris", "temperature": "18°C", "condition": "Partly Cloudy", "humidity": "65%"},
			"new york": {"location": "New York", "temperature": "15°C", "condition": "Rainy", "humidity": "80%"},
			"london":   {"location": "London", "temperature": "12°C", "condition": "Overcast", "humidity": "75%"},
			"sydney":   {"location": "Sydney", "temperature": "28°C", "condition": "Sunny", "humidity": "45%"},
			"beijing":  {"location": "Beijing", "temperature": "20°C", "condition": "Clear", "humidity": "50%"},
		}

		location := strings.ToLower(args.Location)

		// Find matching city
		for city, data := range weatherData {
			if strings.Contains(location, city) {
				text := fmt.Sprintf("Weather in %s: %s, %s, %s humidity",
					data["location"], data["temperature"], data["condition"], data["humidity"])

				return &mcp.CallToolResult{
					Content: []mcp.Content{
						&mcp.TextContent{Text: text},
					},
				}, data, nil
			}
		}

		// Default response for unknown cities
		text := fmt.Sprintf("Weather in %s: 22°C, Clear, 60%% humidity", args.Location)
		defaultData := map[string]string{
			"location":    args.Location,
			"temperature": "22°C",
			"condition":   "Clear",
			"humidity":    "60%",
		}

		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: text},
			},
		}, defaultData, nil
	})

	fmt.Fprintln(os.Stderr, "🌤️  Step 10: MCP Weather Server")
	fmt.Fprintln(os.Stderr, "📡 Server running in stdio mode")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "MCP Tool Available:")
	fmt.Fprintln(os.Stderr, "  • get_weather(location) - Weather lookup")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "The server communicates via stdin/stdout using JSON-RPC 2.0.")
	fmt.Fprintln(os.Stderr, "Connect with an MCP client (step 11) to discover and call tools.")
	fmt.Fprintln(os.Stderr, "")

	// Start stdio transport server
	// This listens on stdin/stdout for JSON-RPC messages
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Printf("Server failed: %v", err)
	}
}

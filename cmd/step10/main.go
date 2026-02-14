// Step 10: Your First MCP Server
//
// This step demonstrates:
// - Building a tool server using MCP (Model Context Protocol)
// - Using the decorator-like pattern for tool registration
// - Auto-generating JSON Schema from struct tags
// - Exposing tools via stdio transport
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

	"c6-api-2/internal/tools"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// WeatherArgs defines the input schema for the weather tool
// The `json` tag defines the parameter name
// The `description` tag provides the parameter description (auto-generates schema)
type WeatherArgs struct {
	City string `json:"city" description:"The city name (e.g. 'Tokyo', 'Paris', 'London')"`
}

func main() {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "weather-server",
		Version: "1.0.0",
	}, nil)

	// Decorator-like pattern using RegisterMCPTool
	// This is similar to Python's @mcp.tool decorator
	//
	// Python:                          Go:
	// @mcp.tool                        tools.RegisterMCPTool(server,
	// def get_weather(city: str):          "get_weather",
	//     """Get weather..."""             "Get current weather...",
	//     return data                      func(ctx, args WeatherArgs) {...})
	//
	tools.RegisterMCPTool(server, "get_weather",
		"Get current weather for a city. Use this for weather-related questions.",
		func(ctx context.Context, args WeatherArgs) (string, error) {
			return getWeather(args.City), nil
		})

	fmt.Fprintln(os.Stderr, "Step 10: MCP Weather Server")
	fmt.Fprintln(os.Stderr, "Server running in stdio mode")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "MCP Tool Available:")
	fmt.Fprintln(os.Stderr, "  get_weather(city) - Get weather for a city")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "Compare with Python @mcp.tool decorator - same simplicity!")
	fmt.Fprintln(os.Stderr, "")

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Printf("Server failed: %v", err)
	}
}

func getWeather(city string) string {
	weatherData := map[string]map[string]string{
		"tokyo":    {"location": "Tokyo", "temperature": "24C", "condition": "Sunny", "humidity": "55%"},
		"paris":    {"location": "Paris", "temperature": "18C", "condition": "Partly Cloudy", "humidity": "65%"},
		"new york": {"location": "New York", "temperature": "15C", "condition": "Rainy", "humidity": "80%"},
		"london":   {"location": "London", "temperature": "12C", "condition": "Overcast", "humidity": "75%"},
		"sydney":   {"location": "Sydney", "temperature": "28C", "condition": "Sunny", "humidity": "45%"},
		"beijing":  {"location": "Beijing", "temperature": "20C", "condition": "Clear", "humidity": "50%"},
	}

	cityLower := strings.ToLower(city)

	for loc, data := range weatherData {
		if strings.Contains(cityLower, loc) {
			return fmt.Sprintf("Weather in %s: %s, %s, %s humidity",
				data["location"], data["temperature"], data["condition"], data["humidity"])
		}
	}

	return fmt.Sprintf("Weather in %s: 22C, Clear, 60%% humidity (mock data)", city)
}

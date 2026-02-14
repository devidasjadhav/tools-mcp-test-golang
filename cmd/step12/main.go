// Step 12: Multi-Tool MCP Server
//
// This step demonstrates:
// - Multiple tools in one MCP server (weather, calculator, contacts)
// - Minimal boilerplate compared to step 8's manual JSON Schema
// - MCP's composability and scalability
//
// Compare with step 8: same tools, but 1/10th the code.
// Add a tool = add a function with proper signature. That's it!
//
// Run: go run ./cmd/step12
//
// The server runs in stdio mode and exposes three tools:
// - get_weather: Weather lookup for cities
// - calculate: Mathematical expression evaluator
// - get_contact: Contact information lookup

package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Weather tool
type WeatherArgs struct {
	Location string `json:"location" jsonschema:"The city name (e.g. 'Tokyo', 'Paris', 'London')"`
}

func weatherHandler(ctx context.Context, req *mcp.CallToolRequest, args WeatherArgs) (*mcp.CallToolResult, any, error) {
	fmt.Fprintf(os.Stderr, "🌤️  MCP call_tool: get_weather(location=%q)\n", args.Location)

	weatherData := map[string]map[string]string{
		"tokyo":    {"location": "Tokyo", "temperature": "24°C", "condition": "Sunny", "humidity": "55%"},
		"paris":    {"location": "Paris", "temperature": "18°C", "condition": "Partly Cloudy", "humidity": "65%"},
		"new york": {"location": "New York", "temperature": "15°C", "condition": "Rainy", "humidity": "80%"},
		"london":   {"location": "London", "temperature": "12°C", "condition": "Overcast", "humidity": "75%"},
		"sydney":   {"location": "Sydney", "temperature": "28°C", "condition": "Sunny", "humidity": "45%"},
		"beijing":  {"location": "Beijing", "temperature": "20°C", "condition": "Clear", "humidity": "50%"},
	}

	location := strings.ToLower(args.Location)
	for city, data := range weatherData {
		if strings.Contains(location, city) {
			text := fmt.Sprintf("Weather in %s: %s, %s, %s humidity",
				data["location"], data["temperature"], data["condition"], data["humidity"])
			fmt.Fprintf(os.Stderr, "   → %s\n", text)
			return &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: text}},
			}, data, nil
		}
	}

	// Default response
	text := fmt.Sprintf("Weather in %s: 22°C, Clear, 60%% humidity", args.Location)
	fmt.Fprintf(os.Stderr, "   → %s\n", text)
	defaultData := map[string]string{
		"location": args.Location, "temperature": "22°C", "condition": "Clear", "humidity": "60%",
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: text}},
	}, defaultData, nil
}

// Calculator tool
type CalculatorArgs struct {
	Expression string `json:"expression" jsonschema:"The mathematical expression to evaluate (e.g. '25 * 4 + 10')"`
}

func calculateHandler(ctx context.Context, req *mcp.CallToolRequest, args CalculatorArgs) (*mcp.CallToolResult, any, error) {
	fmt.Fprintf(os.Stderr, "🧮 MCP call_tool: calculate(expression=%q)\n", args.Expression)

	expr := strings.ReplaceAll(args.Expression, " ", "")
	result := evaluateExpr(expr)

	text := fmt.Sprintf("%s = %.2f", args.Expression, result)
	fmt.Fprintf(os.Stderr, "   → Result: %.2f\n", result)
	data := map[string]any{"expression": args.Expression, "result": result}

	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: text}},
	}, data, nil
}

// Simple expression evaluator for +, -, *, /
func evaluateExpr(expr string) float64 {
	// Handle addition and subtraction
	for i := len(expr) - 1; i >= 0; i-- {
		c := expr[i]
		if c == '+' || c == '-' {
			left := evaluateExpr(expr[:i])
			right := evaluateExpr(expr[i+1:])
			if c == '+' {
				return left + right
			}
			return left - right
		}
	}

	// Handle multiplication and division
	for i := len(expr) - 1; i >= 0; i-- {
		c := expr[i]
		if c == '*' || c == '/' {
			left := evaluateExpr(expr[:i])
			right := evaluateExpr(expr[i+1:])
			if c == '*' {
				return left * right
			}
			if right != 0 {
				return left / right
			}
			return 0
		}
	}

	// Must be a number
	val, _ := strconv.ParseFloat(expr, 64)
	return val
}

// Contacts tool
type ContactArgs struct {
	Name string `json:"name" jsonschema:"The name of the person to look up"`
}

func contactHandler(ctx context.Context, req *mcp.CallToolRequest, args ContactArgs) (*mcp.CallToolResult, any, error) {
	fmt.Fprintf(os.Stderr, "👤 MCP call_tool: get_contact(name=%q)\n", args.Name)

	contacts := map[string]map[string]string{
		"alice":   {"name": "Alice Johnson", "email": "alice@example.com", "phone": "+1-555-0101", "role": "Engineering Manager"},
		"bob":     {"name": "Bob Smith", "email": "bob@example.com", "phone": "+1-555-0102", "role": "Senior Developer"},
		"charlie": {"name": "Charlie Brown", "email": "charlie@example.com", "phone": "+1-555-0103", "role": "Product Manager"},
		"diana":   {"name": "Diana Prince", "email": "diana@example.com", "phone": "+1-555-0104", "role": "UX Designer"},
		"eve":     {"name": "Eve Wilson", "email": "eve@example.com", "phone": "+1-555-0105", "role": "Data Scientist"},
	}

	nameLower := strings.ToLower(args.Name)
	for n, contact := range contacts {
		if strings.Contains(nameLower, n) {
			text := fmt.Sprintf("%s (%s)\n  Email: %s\n  Phone: %s",
				contact["name"], contact["role"], contact["email"], contact["phone"])
			fmt.Fprintf(os.Stderr, "   → Found: %s\n", contact["name"])
			return &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: text}},
			}, contact, nil
		}
	}

	// Contact not found
	text := fmt.Sprintf("Contact not found: %s", args.Name)
	fmt.Fprintf(os.Stderr, "   → %s\n", text)
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: text}},
		IsError: true,
	}, map[string]string{"error": "Contact not found", "name": args.Name}, nil
}

func main() {
	// Create MCP server
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "multi-tool-server",
		Version: "1.0.0",
	}, nil)

	// Register weather tool
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_weather",
		Description: "Get current weather for a location. Use this for weather-related questions.",
	}, weatherHandler)

	// Register calculator tool
	mcp.AddTool(server, &mcp.Tool{
		Name:        "calculate",
		Description: "Perform mathematical calculations. Use this for arithmetic operations.",
	}, calculateHandler)

	// Register contacts tool
	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_contact",
		Description: "Look up contact information for a person by name. Use this for contact lookups.",
	}, contactHandler)

	fmt.Fprintln(os.Stderr, "🛠️  Step 12: Multi-Tool MCP Server")
	fmt.Fprintln(os.Stderr, "📡 Server running in stdio mode")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "MCP Tools Available:")
	fmt.Fprintln(os.Stderr, "  1. get_weather(location) - Weather lookup")
	fmt.Fprintln(os.Stderr, "  2. calculate(expression) - Math calculator")
	fmt.Fprintln(os.Stderr, "  3. get_contact(name) - Contact lookup")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "Compare with step 8: same tools, minimal code!")
	fmt.Fprintln(os.Stderr, "MCP auto-generates JSON Schemas from struct tags.")
	fmt.Fprintln(os.Stderr, "Add a tool = add a function. That's it!")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "--- MCP Protocol Messages ---")

	// Start stdio transport server
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Printf("Server failed: %v", err)
	}
}

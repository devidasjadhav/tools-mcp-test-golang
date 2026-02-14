// Step 12: Multi-Tool MCP Server
//
// This step demonstrates:
// - Multiple tools in one MCP server (weather, calculator, contacts)
// - Decorator-like pattern for cleaner tool registration
// - Minimal boilerplate compared to step 8's manual JSON Schema
// - MCP's composability and scalability
//
// Compare with step 8: same tools, but 1/10th the code.
// Compare with Python: same @mcp.tool decorator simplicity!
//
// Run: go run ./cmd/step12

package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"c6-api-2/internal/tools"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// WeatherArgs - struct tags auto-generate JSON Schema
type WeatherArgs struct {
	City string `json:"city" description:"The city name (e.g. 'Tokyo', 'Paris', 'London')"`
}

// CalculatorArgs - struct tags auto-generate JSON Schema
type CalculatorArgs struct {
	Expression string `json:"expression" description:"The math expression to evaluate (e.g. '25 * 4 + 10')"`
}

// ContactArgs - struct tags auto-generate JSON Schema
type ContactArgs struct {
	Name string `json:"name" description:"The name of the person to look up"`
}

func main() {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "multi-tool-server",
		Version: "1.0.0",
	}, nil)

	// Register tools using decorator-like pattern
	// Compare with Python @mcp.tool decorator:
	//
	// Python:
	//   @mcp.tool
	//   def get_weather(city: str) -> dict:
	//       """Get weather for a city"""
	//       return data
	//
	// Go:
	//   tools.RegisterMCPTool(server, "get_weather", "Get weather for a city",
	//       func(ctx context.Context, args WeatherArgs) (string, error) {
	//           return getWeather(args.City), nil
	//       })

	tools.RegisterMCPTool(server, "get_weather",
		"Get current weather for a city. Use this for weather-related questions.",
		func(ctx context.Context, args WeatherArgs) (string, error) {
			return getWeather(args.City), nil
		})

	tools.RegisterMCPTool(server, "calculate",
		"Perform mathematical calculations. Use this for arithmetic operations.",
		func(ctx context.Context, args CalculatorArgs) (string, error) {
			return calculate(args.Expression), nil
		})

	tools.RegisterMCPTool(server, "get_contact",
		"Look up contact information for a person by name.",
		func(ctx context.Context, args ContactArgs) (string, error) {
			return getContact(args.Name), nil
		})

	fmt.Fprintln(os.Stderr, "Step 12: Multi-Tool MCP Server")
	fmt.Fprintln(os.Stderr, "Server running in stdio mode")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "MCP Tools Available:")
	fmt.Fprintln(os.Stderr, "  1. get_weather(city) - Weather lookup")
	fmt.Fprintln(os.Stderr, "  2. calculate(expression) - Math calculator")
	fmt.Fprintln(os.Stderr, "  3. get_contact(name) - Contact lookup")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "Compare with Python @mcp.tool decorator - same simplicity!")
	fmt.Fprintln(os.Stderr, "")

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Printf("Server failed: %v", err)
	}
}

func getWeather(city string) string {
	fmt.Fprintf(os.Stderr, "[MCP] get_weather(city=%q)\n", city)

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

func calculate(expression string) string {
	fmt.Fprintf(os.Stderr, "[MCP] calculate(expression=%q)\n", expression)

	expr := strings.ReplaceAll(expression, " ", "")
	result := evaluateExpr(expr)

	return fmt.Sprintf("%s = %.2f", expression, result)
}

func evaluateExpr(expr string) float64 {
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

	val, _ := strconv.ParseFloat(expr, 64)
	return val
}

func getContact(name string) string {
	fmt.Fprintf(os.Stderr, "[MCP] get_contact(name=%q)\n", name)

	contacts := map[string]map[string]string{
		"alice":   {"name": "Alice Johnson", "email": "alice@example.com", "phone": "+1-555-0101", "role": "Engineering Manager"},
		"bob":     {"name": "Bob Smith", "email": "bob@example.com", "phone": "+1-555-0102", "role": "Senior Developer"},
		"charlie": {"name": "Charlie Brown", "email": "charlie@example.com", "phone": "+1-555-0103", "role": "Product Manager"},
		"diana":   {"name": "Diana Prince", "email": "diana@example.com", "phone": "+1-555-0104", "role": "UX Designer"},
		"eve":     {"name": "Eve Wilson", "email": "eve@example.com", "phone": "+1-555-0105", "role": "Data Scientist"},
	}

	nameLower := strings.ToLower(name)
	for n, contact := range contacts {
		if strings.Contains(nameLower, n) {
			return fmt.Sprintf("%s (%s)\n  Email: %s\n  Phone: %s",
				contact["name"], contact["role"], contact["email"], contact["phone"])
		}
	}

	return fmt.Sprintf("Contact not found: %s", name)
}

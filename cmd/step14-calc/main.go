// Step 14 Calculator: Standalone MCP Calculator Server
//
// This is part of Step 14's multi-server architecture.
// It provides a dedicated MCP server that exposes only the calculate tool.
// The server runs via stdio transport and can be connected to by MCP clients.
//
// This server is designed to work alongside other specialized MCP servers
// (weather, contacts) in a multi-server MCP client setup.
//
// Run: go run ./cmd/step14-calc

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

type CalculatorArgs struct {
	Expression string `json:"expression" description:"The math expression to evaluate (e.g. '25 * 4 + 10')"`
}

func main() {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "calculator-server",
		Version: "1.0.0",
	}, nil)

	tools.RegisterMCPTool(server, "calculate",
		"Perform mathematical calculations. Use this for arithmetic operations.",
		func(ctx context.Context, args CalculatorArgs) (string, error) {
			return calculate(args.Expression), nil
		})

	fmt.Fprintln(os.Stderr, "Step 14: Calculator MCP Server")
	fmt.Fprintln(os.Stderr, "Server running in stdio mode")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "MCP Tool Available:")
	fmt.Fprintln(os.Stderr, "  calculate(expression) - Perform mathematical calculations")
	fmt.Fprintln(os.Stderr, "    Supports: +, -, *, / with proper operator precedence")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "Part of multi-server architecture (see step14 for client)")
	fmt.Fprintln(os.Stderr, "")

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Printf("Server failed: %v", err)
	}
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

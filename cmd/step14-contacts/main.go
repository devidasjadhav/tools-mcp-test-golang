// Step 14 Contacts: MCP Contact Server
//
// This is part of Step 14's multi-server architecture.
// This standalone MCP server exposes a single tool: get_contact(name).
//
// Run: go run ./cmd/step14-contacts
//
// The server runs in stdio mode - it communicates via stdin/stdout
// using JSON-RPC 2.0 protocol.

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

type ContactArgs struct {
	Name string `json:"name" description:"The name of the person to look up"`
}

type Contact struct {
	Name  string
	Email string
	Phone string
	Role  string
}

func main() {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "contacts-server",
		Version: "1.0.0",
	}, nil)

	tools.RegisterMCPTool(server, "get_contact",
		"Look up contact information for a person by name",
		func(ctx context.Context, args ContactArgs) (string, error) {
			return getContact(args.Name), nil
		})

	fmt.Fprintln(os.Stderr, "Step 14 Contacts: MCP Contact Server")
	fmt.Fprintln(os.Stderr, "Server running in stdio mode")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "MCP Tool Available:")
	fmt.Fprintln(os.Stderr, "  get_contact(name) - Look up contact information")
	fmt.Fprintln(os.Stderr, "")

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Printf("Server failed: %v", err)
	}
}

func getContact(name string) string {
	contacts := map[string]Contact{
		"alice":   {Name: "Alice Johnson", Email: "alice@example.com", Phone: "+1-555-0101", Role: "Engineering Manager"},
		"bob":     {Name: "Bob Smith", Email: "bob@example.com", Phone: "+1-555-0102", Role: "Senior Developer"},
		"charlie": {Name: "Charlie Brown", Email: "charlie@example.com", Phone: "+1-555-0103", Role: "Product Manager"},
		"diana":   {Name: "Diana Prince", Email: "diana@example.com", Phone: "+1-555-0104", Role: "UX Designer"},
		"eve":     {Name: "Eve Wilson", Email: "eve@example.com", Phone: "+1-555-0105", Role: "Data Scientist"},
	}

	nameLower := strings.ToLower(name)
	contact, found := contacts[nameLower]
	if !found {
		return fmt.Sprintf("Contact not found: %s", name)
	}

	return fmt.Sprintf("%s (%s)\n  Email: %s\n  Phone: %s",
		contact.Name, contact.Role, contact.Email, contact.Phone)
}

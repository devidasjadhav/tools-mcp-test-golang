// Step 14: Multi-Server MCP Client with LLM Integration
//
// This step demonstrates the full power of MCP architecture:
// - Connect to multiple specialized MCP servers (weather, calc, contacts)
// - Aggregate tools from all servers with namespacing
// - LLM uses tools across all servers through unified interface
// - Agentic loop handles tool routing automatically
//
// Architecture:
//   [User] → [Web UI] → [LLM Agent + Multi-Server MCP Client]
//                              ↓
//        ┌──────────────────────┼──────────────────────┐
//        ↓                      ↓                      ↓
//   [Weather Server]      [Calc Server]        [Contacts Server]
//   get_weather           calculate            get_contact
//
// Tool namespacing: Tools are prefixed with server name to avoid collisions:
//   - weather server's "get_weather" → "weather_get_weather"
//   - calc server's "calculate" → "calc_calculate"
//   - contacts server's "get_contact" → "contacts_get_contact"
//
// Setup:
//   1. Build the MCP servers:
//      go build -o bin/step14-weather ./cmd/step14-weather
//      go build -o bin/step14-calc ./cmd/step14-calc
//      go build -o bin/step14-contacts ./cmd/step14-contacts
//   2. Set API key: export DEEPSEEK_API_KEY=your_key_here
//   3. Run: go run ./cmd/step14
//   4. Open: http://localhost:7860

package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

//go:embed templates/*.html
var templatesFS embed.FS

// ChatRequest represents the incoming chat message from the UI
type ChatRequest struct {
	Message string `json:"message"`
}

// TraceItem represents a single step in the execution trace for UI display
type TraceItem struct {
	Type    string `json:"type"`    // "user", "llm", "tool", "result"
	Label   string `json:"label"`   // Human-readable label
	Content string `json:"content"` // The actual content
}

// ChatResponse is sent back to the UI with the result and trace
type ChatResponse struct {
	Response   string                   `json:"response"`
	Trace      []TraceItem              `json:"trace,omitempty"`
	Iterations int                      `json:"iterations,omitempty"`
	ToolCalls  []map[string]interface{} `json:"tool_calls,omitempty"`
	ToolsUsed  int                      `json:"tools_used,omitempty"`
}

// ServerConnection represents a connection to a single MCP server
type ServerConnection struct {
	name    string             // Human-readable name (e.g., "weather", "calc")
	cmd     *exec.Cmd          // The subprocess command
	session *mcp.ClientSession // The MCP client session
}

// MultiServerClient manages connections to multiple MCP servers and aggregates their tools
type MultiServerClient struct {
	servers    map[string]*ServerConnection // serverName -> connection
	allTools   []map[string]interface{}     // All tools in OpenAI format (with prefixed names)
	toolSource map[string]string            // prefixedToolName -> serverName (for routing)
	llmClient  openai.Client                // LLM client for agentic loop
	maxIter    int                          // Maximum iterations for agentic loop
}

// NewMultiServerClient creates a multi-server MCP client
// It launches each server as a subprocess, connects via MCP, and discovers tools
func NewMultiServerClient(apiKey string, serverPaths map[string]string) (*MultiServerClient, error) {
	// Initialize LLM client
	llmClient := openai.NewClient(
		option.WithAPIKey(apiKey),
		option.WithBaseURL("https://api.deepseek.com"),
	)

	client := &MultiServerClient{
		servers:    make(map[string]*ServerConnection),
		allTools:   make([]map[string]interface{}, 0),
		toolSource: make(map[string]string),
		llmClient:  llmClient,
		maxIter:    10,
	}

	// Connect to each MCP server
	for serverName, binaryPath := range serverPaths {
		log.Printf("🔌 Connecting to %s server at %s...", serverName, binaryPath)

		conn, err := client.connectToServer(serverName, binaryPath)
		if err != nil {
			// Clean up any already-connected servers on error
			client.Close()
			return nil, fmt.Errorf("failed to connect to %s server: %w", serverName, err)
		}

		client.servers[serverName] = conn

		// Discover and register tools from this server
		client.registerTools(conn)
	}

	return client, nil
}

// connectToServer launches a server subprocess and establishes MCP connection
func (c *MultiServerClient) connectToServer(name string, binaryPath string) (*ServerConnection, error) {
	// Launch the server as a subprocess
	serverCmd := exec.Command(binaryPath)
	serverCmd.Stderr = os.Stderr // Forward server logs to our stderr

	// Create MCP transport using the subprocess
	transport := &mcp.CommandTransport{Command: serverCmd}

	// Connect as MCP client
	mcpClient := mcp.NewClient(&mcp.Implementation{
		Name:    "multi-server-client",
		Version: "1.0.0",
	}, nil)

	session, err := mcpClient.Connect(context.Background(), transport, nil)
	if err != nil {
		return nil, fmt.Errorf("MCP connection failed: %w", err)
	}

	log.Printf("✓ Connected to: %s", session.InitializeResult().ServerInfo.Name)

	return &ServerConnection{
		name:    name,
		cmd:     serverCmd,
		session: session,
	}, nil
}

// registerTools discovers tools from a server and adds them to the aggregated list
// Tool names are prefixed with server name to avoid collisions
func (c *MultiServerClient) registerTools(conn *ServerConnection) {
	ctx := context.Background()

	for tool, err := range conn.session.Tools(ctx, nil) {
		if err != nil {
			log.Printf("⚠️ Error discovering tool from %s: %v", conn.name, err)
			continue
		}

		// Create prefixed tool name for namespacing
		prefixedName := fmt.Sprintf("%s_%s", conn.name, tool.Name)

		log.Printf("📋 Discovered tool: %s → %s (from %s server)", tool.Name, prefixedName, conn.name)

		// Store the mapping: prefixedName -> serverName
		// This lets us route tool calls to the correct server
		c.toolSource[prefixedName] = conn.name

		// Convert MCP tool to OpenAI format with prefixed name
		openaiTool := map[string]interface{}{
			"type": "function",
			"function": map[string]interface{}{
				"name":        prefixedName, // Use prefixed name
				"description": fmt.Sprintf("[%s] %s", conn.name, tool.Description),
				"parameters":  tool.InputSchema,
			},
		}

		c.allTools = append(c.allTools, openaiTool)
	}
}

// RunAgenticLoop executes the agentic loop: call LLM → execute tools → repeat
// This is similar to step13's agent.run() but routes tools to correct servers
func (c *MultiServerClient) RunAgenticLoop(ctx context.Context, userMessage string) (string, []TraceItem, int, int, error) {
	trace := []TraceItem{
		{Type: "user", Label: "User Query", Content: userMessage},
	}

	// Initialize conversation with system prompt
	messages := []openai.ChatCompletionMessageParamUnion{
		openai.SystemMessage("You are a helpful assistant with access to multiple specialized tool servers (weather, calculator, contacts). Use tools when needed. When calling tools, use the full prefixed names (e.g., weather_get_weather, calc_calculate, contacts_get_contact)."),
		openai.UserMessage(userMessage),
	}

	totalToolCalls := 0

	for iter := 0; iter < c.maxIter; iter++ {
		trace = append(trace, TraceItem{
			Type:    "llm",
			Label:   fmt.Sprintf("Iteration %d", iter+1),
			Content: "Calling LLM with conversation history",
		})

		// Call LLM with all aggregated tools
		params := openai.ChatCompletionNewParams{
			Model:    openai.ChatModel("deepseek-chat"),
			Messages: messages,
		}
		params.SetExtraFields(map[string]interface{}{
			"tools": c.allTools,
		})

		resp, err := c.llmClient.Chat.Completions.New(ctx, params)
		if err != nil {
			return "", trace, iter, totalToolCalls, fmt.Errorf("LLM call failed: %w", err)
		}

		if len(resp.Choices) == 0 {
			return "", trace, iter, totalToolCalls, fmt.Errorf("no response from LLM")
		}

		choice := resp.Choices[0]

		// If no tool calls, we have the final answer
		if len(choice.Message.ToolCalls) == 0 {
			trace = append(trace, TraceItem{
				Type:    "result",
				Label:   "Final Answer",
				Content: choice.Message.Content,
			})
			return choice.Message.Content, trace, iter + 1, totalToolCalls, nil
		}

		// Add assistant message with tool calls to history
		messages = append(messages, choice.Message.ToParam())

		// Execute each tool call
		for _, tc := range choice.Message.ToolCalls {
			prefixedToolName := tc.Function.Name
			toolArgs := tc.Function.Arguments

			totalToolCalls++

			trace = append(trace, TraceItem{
				Type:    "tool",
				Label:   fmt.Sprintf("Tool Call: %s", prefixedToolName),
				Content: toolArgs,
			})

			// Route the tool call to the correct server
			resultText, err := c.executeTool(ctx, prefixedToolName, toolArgs)

			if err != nil {
				resultText = fmt.Sprintf("Error: %v", err)
				log.Printf("⚠️ Tool execution error: %v", err)
			}

			trace = append(trace, TraceItem{
				Type:    "result",
				Label:   "Tool Result",
				Content: resultText,
			})

			// Add tool result to conversation history
			messages = append(messages, openai.ToolMessage(resultText, tc.ID))
		}
	}

	return "Max iterations reached", trace, c.maxIter, totalToolCalls, nil
}

// executeTool routes a tool call to the correct MCP server and executes it
func (c *MultiServerClient) executeTool(ctx context.Context, prefixedToolName string, argsJSON string) (string, error) {
	// Look up which server handles this tool
	serverName, exists := c.toolSource[prefixedToolName]
	if !exists {
		return "", fmt.Errorf("unknown tool: %s", prefixedToolName)
	}

	// Get the server connection
	conn, exists := c.servers[serverName]
	if !exists {
		return "", fmt.Errorf("server not found: %s", serverName)
	}

	// Strip the prefix to get the original tool name
	// e.g., "weather_get_weather" → "get_weather"
	originalToolName := strings.TrimPrefix(prefixedToolName, serverName+"_")

	log.Printf("📡 Routing %s to %s server (original: %s)", prefixedToolName, serverName, originalToolName)

	// Call the tool via MCP on the correct server
	result, err := conn.session.CallTool(ctx, &mcp.CallToolParams{
		Name:      originalToolName,
		Arguments: json.RawMessage(argsJSON),
	})

	if err != nil {
		return "", fmt.Errorf("MCP call failed: %w", err)
	}

	// Extract text content from result
	if len(result.Content) > 0 {
		if text, ok := result.Content[0].(*mcp.TextContent); ok {
			return text.Text, nil
		}
		return "", fmt.Errorf("non-text result from tool")
	}

	return "", fmt.Errorf("empty result from tool")
}

// Close gracefully shuts down all MCP server connections
func (c *MultiServerClient) Close() {
	for name, conn := range c.servers {
		log.Printf("🔌 Closing connection to %s server...", name)
		if conn.session != nil {
			conn.session.Close()
		}
		if conn.cmd != nil && conn.cmd.Process != nil {
			conn.cmd.Process.Kill()
		}
	}
}

// GetToolNames returns a list of all available tool names (for display)
func (c *MultiServerClient) GetToolNames() []string {
	names := make([]string, 0, len(c.allTools))
	for _, tool := range c.allTools {
		if fn, ok := tool["function"].(map[string]interface{}); ok {
			if name, ok := fn["name"].(string); ok {
				names = append(names, name)
			}
		}
	}
	return names
}

func main() {
	// Check for required API key
	apiKey := os.Getenv("DEEPSEEK_API_KEY")
	if apiKey == "" {
		fmt.Println("❌ Error: DEEPSEEK_API_KEY environment variable is required")
		os.Exit(1)
	}

	// Define paths to MCP server binaries
	serverPaths := map[string]string{
		"weather":  "./bin/step14-weather",
		"calc":     "./bin/step14-calc",
		"contacts": "./bin/step14-contacts",
	}

	// Check that all server binaries exist
	fmt.Println()
	fmt.Println("Step 14: Multi-Server MCP Client")
	fmt.Println()
	for name, path := range serverPaths {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			fmt.Printf("❌ Error: Server binary not found: %s\n", path)
			fmt.Printf("   Build it with: go build -o %s ./cmd/step14-%s\n", path, name)
			os.Exit(1)
		}
	}

	// Create multi-server client
	fmt.Println("Architecture:")
	fmt.Println("  [User] → [Web UI] → [LLM Agent + Multi-Server MCP Client]")
	fmt.Println("                              ↓")
	fmt.Println("       ┌──────────────────────┼──────────────────────┐")
	fmt.Println("       ↓                      ↓                      ↓")
	fmt.Println("  [Weather Server]      [Calc Server]        [Contacts Server]")
	fmt.Println("  get_weather           calculate            get_contact")
	fmt.Println()

	client, err := NewMultiServerClient(apiKey, serverPaths)
	if err != nil {
		log.Fatalf("Failed to create multi-server client: %v", err)
	}
	defer client.Close()

	fmt.Println()
	fmt.Printf("Servers connected: %d\n", len(client.servers))
	fmt.Printf("Tools available: %s\n", strings.Join(client.GetToolNames(), ", "))
	fmt.Println()

	// Set up Gin web server
	r := gin.Default()

	// Load HTML templates from embedded FS
	tmpl := template.Must(template.ParseFS(templatesFS, "templates/*.html"))
	r.SetHTMLTemplate(tmpl)

	// Route: Serve the UI
	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", nil)
	})

	// Route: Handle chat requests
	r.POST("/api/chat", func(c *gin.Context) {
		var req ChatRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		ctx := context.Background()
		response, trace, iterations, toolsUsed, err := client.RunAgenticLoop(ctx, req.Message)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, ChatResponse{
			Response:   response,
			Trace:      trace,
			Iterations: iterations,
			ToolsUsed:  toolsUsed,
		})
	})

	// Start the server
	port := 7860
	fmt.Printf("🚀 Server running at http://localhost:%d\n", port)
	fmt.Println()
	fmt.Println("Try these multi-tool queries:")
	fmt.Println("  \"What's the weather in Tokyo and calculate 25 * 4\"")
	fmt.Println("  \"Get contact info for Alice and tell me the weather in Paris\"")
	fmt.Println("  \"Calculate 100 + 200, then get weather for London\"")
	fmt.Println()

	if err := r.Run(fmt.Sprintf(":%d", port)); err != nil {
		panic(err)
	}
}

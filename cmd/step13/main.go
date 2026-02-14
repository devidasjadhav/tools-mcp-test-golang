// Step 13: MCP + LLM — The Complete Picture
//
// This step demonstrates:
// - MCP server provides tools (auto-generated schemas)
// - MCP client discovers tools (list_tools)
// - Convert MCP schemas to DeepSeek format
// - LLM decides which tool to call
// - Execute via MCP (call_tool)
// - Agentic loop: Call → Execute → Repeat
//
// This is the production pattern used by Claude Desktop, Cursor, and modern AI systems.
// MCP decouples tools from the agent. The agentic loop is identical to step 9 — only the tool source changed.
//
// Setup:
//   export DEEPSEEK_API_KEY=your_key_here
//
// Run: go run ./cmd/step13
// Open: http://localhost:7860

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

	"github.com/gin-gonic/gin"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

//go:embed templates/*.html
var templatesFS embed.FS

type ChatRequest struct {
	Message string `json:"message"`
}

type TraceItem struct {
	Type    string `json:"type"`
	Label   string `json:"label"`
	Content string `json:"content"`
}

type ChatResponse struct {
	Response       string                   `json:"response"`
	Trace          []TraceItem              `json:"trace,omitempty"`
	Iterations     int                      `json:"iterations,omitempty"`
	ToolCalls      []map[string]interface{} `json:"tool_calls,omitempty"`
	StructuredData map[string]interface{}   `json:"structured_data,omitempty"`
}

// MCPAgent combines MCP client with LLM for agentic loop
type MCPAgent struct {
	llmClient  openai.Client
	mcpSession *mcp.ClientSession
	tools      []map[string]interface{}
	maxIter    int
}

func newMCPAgent(apiKey string, mcpSession *mcp.ClientSession) (*MCPAgent, error) {
	llmClient := openai.NewClient(
		option.WithAPIKey(apiKey),
		option.WithBaseURL("https://api.deepseek.com"),
	)

	// Discover tools from MCP server
	tools := []map[string]interface{}{}
	for tool, err := range mcpSession.Tools(context.Background(), nil) {
		if err != nil {
			return nil, fmt.Errorf("failed to list tools: %w", err)
		}

		log.Printf("📋 Discovered MCP tool: %s - %s", tool.Name, tool.Description)

		// Convert MCP tool to OpenAI format
		tools = append(tools, map[string]interface{}{
			"type": "function",
			"function": map[string]interface{}{
				"name":        tool.Name,
				"description": tool.Description,
				"parameters":  tool.InputSchema,
			},
		})
	}

	return &MCPAgent{
		llmClient:  llmClient,
		mcpSession: mcpSession,
		tools:      tools,
		maxIter:    10,
	}, nil
}

func (a *MCPAgent) run(ctx context.Context, userMessage string) (string, []TraceItem, int, error) {
	trace := []TraceItem{
		{Type: "user", Label: "User Query", Content: userMessage},
	}

	messages := []openai.ChatCompletionMessageParamUnion{
		openai.SystemMessage("You are a helpful assistant. Use tools when needed. Continue calling tools until you have all information to answer fully."),
		openai.UserMessage(userMessage),
	}

	for iter := 0; iter < a.maxIter; iter++ {
		trace = append(trace, TraceItem{
			Type:    "llm",
			Label:   fmt.Sprintf("Iteration %d", iter+1),
			Content: "Calling LLM with conversation history",
		})

		// Call LLM with tools
		params := openai.ChatCompletionNewParams{
			Model:    openai.ChatModel("deepseek-chat"),
			Messages: messages,
		}
		params.SetExtraFields(map[string]interface{}{
			"tools": a.tools,
		})

		resp, err := a.llmClient.Chat.Completions.New(ctx, params)
		if err != nil {
			return "", trace, iter, err
		}

		if len(resp.Choices) == 0 {
			return "", trace, iter, fmt.Errorf("no response")
		}

		choice := resp.Choices[0]

		// Check if LLM wants to call tools
		if len(choice.Message.ToolCalls) == 0 {
			// No more tool calls - we have final answer
			trace = append(trace, TraceItem{
				Type:    "result",
				Label:   "Final Answer",
				Content: choice.Message.Content,
			})
			return choice.Message.Content, trace, iter + 1, nil
		}

		// Add assistant's message with tool_calls to history
		messages = append(messages, choice.Message.ToParam())

		// Execute all tool calls via MCP
		for _, tc := range choice.Message.ToolCalls {
			toolName := tc.Function.Name
			toolArgs := tc.Function.Arguments

			trace = append(trace, TraceItem{
				Type:    "tool",
				Label:   fmt.Sprintf("Tool Call: %s", toolName),
				Content: toolArgs,
			})

			// Call tool via MCP
			log.Printf("📡 Calling MCP server: %s(%s)", toolName, toolArgs)
			result, err := a.mcpSession.CallTool(ctx, &mcp.CallToolParams{
				Name:      toolName,
				Arguments: json.RawMessage(toolArgs),
			})
			log.Printf("📥 MCP response received for %s", toolName)

			var resultText string
			if err != nil {
				resultText = fmt.Sprintf("Error: %v", err)
			} else if len(result.Content) > 0 {
				if text, ok := result.Content[0].(*mcp.TextContent); ok {
					resultText = text.Text
				} else {
					resultText = "Non-text result"
				}
			} else {
				resultText = "No result"
			}

			trace = append(trace, TraceItem{
				Type:    "result",
				Label:   "Tool Result",
				Content: resultText,
			})

			// Add tool result to messages
			messages = append(messages, openai.ToolMessage(resultText, tc.ID))
		}
	}

	return "Max iterations reached", trace, a.maxIter, nil
}

func main() {
	apiKey := os.Getenv("DEEPSEEK_API_KEY")
	if apiKey == "" {
		fmt.Println("❌ Error: DEEPSEEK_API_KEY environment variable is required")
		os.Exit(1)
	}

	// Launch MCP server (step 12) as subprocess
	fmt.Println("🚀 Launching MCP server...")
	serverCmd := exec.Command("./bin/step12")
	serverCmd.Stderr = os.Stderr // Forward server logs to our stderr
	transport := &mcp.CommandTransport{Command: serverCmd}

	// Connect MCP client
	fmt.Println("🔌 Connecting to MCP server...")
	client := mcp.NewClient(&mcp.Implementation{Name: "llm-agent", Version: "1.0.0"}, nil)
	session, err := client.Connect(context.Background(), transport, nil)
	if err != nil {
		log.Fatalf("Failed to connect to MCP server: %v", err)
	}
	defer session.Close()

	fmt.Printf("✓ Connected to: %s\n", session.InitializeResult().ServerInfo.Name)

	// Create agent with MCP tools
	agent, err := newMCPAgent(apiKey, session)
	if err != nil {
		log.Fatalf("Failed to create agent: %v", err)
	}

	fmt.Printf("✓ Discovered %d tools from MCP server\n", len(agent.tools))

	// Set up web server
	r := gin.Default()

	tmpl := template.Must(template.ParseFS(templatesFS, "templates/*.html"))
	r.SetHTMLTemplate(tmpl)

	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", nil)
	})

	r.POST("/api/chat", func(c *gin.Context) {
		var req ChatRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		ctx := context.Background()
		response, trace, iterations, err := agent.run(ctx, req.Message)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, ChatResponse{
			Response:   response,
			Trace:      trace,
			Iterations: iterations,
		})
	})

	port := 7860
	fmt.Println()
	fmt.Println("🤖 Step 13: MCP + LLM — The Complete Picture")
	fmt.Printf("📡 Server running at http://localhost:%d\n", port)
	fmt.Println()
	fmt.Println("The Flow:")
	fmt.Println("  MCP server exposes tools (auto-generated schemas)")
	fmt.Println("  → MCP client discovers tools (list_tools)")
	fmt.Println("  → Convert to DeepSeek format (MCP → OpenAI schema)")
	fmt.Println("  → LLM decides which tool to call")
	fmt.Println("  → Execute via MCP (call_tool)")
	fmt.Println("  → Send result back to LLM")
	fmt.Println("  → Repeat until final answer")
	fmt.Println()
	fmt.Println("This is the production pattern!")
	fmt.Println()

	if err := r.Run(fmt.Sprintf(":%d", port)); err != nil {
		panic(err)
	}
}

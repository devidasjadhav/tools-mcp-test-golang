// Step 15: Remote MCP Client via HTTP
//
// This step demonstrates connecting to MCP servers running as HTTP services
// rather than local stdio subprocesses. This enables:
// - Distributed architecture (servers on different machines)
// - Cloud deployment of MCP servers
// - Better scalability and resource management
//
// Architecture:
//   [User] → [Web UI] → [LLM Agent + HTTP MCP Client]
//                              ↓
//        ┌──────────────────────┼──────────────────────┐
//        ↓                      ↓                      ↓
//   [Weather HTTP]        [Calc HTTP]          [Contacts HTTP]
//   :8081                  :8082                 :8083
//
// This is Phase 1 of the roadmap: Enhanced MCP Transport
//
// Setup:
//   1. Start the HTTP weather server:
//      go run ./cmd/step15-weather-http
//   2. In another terminal, set your API key:
//      export DEEPSEEK_API_KEY=your_key_here
//   3. Run this client:
//      go run ./cmd/step15
//   4. Open: http://localhost:7860
//
// Note: This is a simplified demonstration showing the HTTP transport concept.
// Full MCP-over-HTTP with JSON-RPC would require implementing the complete
// MCP protocol over HTTP/SSE.

package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

//go:embed templates/*.html
var templatesFS embed.FS

// ChatRequest represents the incoming chat message from the UI
type ChatRequest struct {
	Message string `json:"message"`
}

// ChatResponse is sent back to the UI
type ChatResponse struct {
	Response   string `json:"response"`
	Iterations int    `json:"iterations,omitempty"`
	ToolsUsed  int    `json:"tools_used,omitempty"`
}

// RemoteTool represents a tool available on a remote HTTP server
type RemoteTool struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	ServerURL   string `json:"server_url"`
}

// RemoteToolCall represents a call to a remote tool
type RemoteToolCall struct {
	Name      string                 `json:"name"`
	Arguments map[string]interface{} `json:"arguments"`
}

// RemoteToolResult represents the result from a remote tool
type RemoteToolResult struct {
	Result string `json:"result"`
	Error  string `json:"error,omitempty"`
}

// RemoteMCPClient manages connections to remote HTTP MCP servers
type RemoteMCPClient struct {
	servers   map[string]string // server name -> base URL
	tools     []RemoteTool
	llmClient openai.Client
	maxIter   int
}

// NewRemoteMCPClient creates a client for remote MCP servers
func NewRemoteMCPClient(apiKey string, servers map[string]string) (*RemoteMCPClient, error) {
	llmClient := openai.NewClient(
		option.WithAPIKey(apiKey),
		option.WithBaseURL("https://api.deepseek.com"),
	)

	client := &RemoteMCPClient{
		servers:   servers,
		llmClient: llmClient,
		maxIter:   10,
	}

	// Discover tools from all servers
	if err := client.discoverTools(); err != nil {
		return nil, fmt.Errorf("failed to discover tools: %w", err)
	}

	return client, nil
}

// discoverTools queries all remote servers for available tools
func (c *RemoteMCPClient) discoverTools() error {
	for serverName, serverURL := range c.servers {
		tools, err := c.fetchTools(serverURL)
		if err != nil {
			log.Printf("Warning: failed to fetch tools from %s: %v", serverName, err)
			continue
		}

		for _, tool := range tools {
			tool.ServerURL = serverURL
			c.tools = append(c.tools, tool)
		}
	}

	return nil
}

// fetchTools retrieves tools from a remote server
func (c *RemoteMCPClient) fetchTools(serverURL string) ([]RemoteTool, error) {
	resp, err := http.Get(serverURL + "/tools")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("server returned status %d", resp.StatusCode)
	}

	var result struct {
		Tools []RemoteTool `json:"tools"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result.Tools, nil
}

// callTool invokes a remote tool via HTTP
func (c *RemoteMCPClient) callTool(ctx context.Context, toolName string, arguments map[string]interface{}) (string, error) {
	// Find the tool's server
	var serverURL string
	for _, tool := range c.tools {
		if tool.Name == toolName {
			serverURL = tool.ServerURL
			break
		}
	}

	if serverURL == "" {
		return "", fmt.Errorf("tool not found: %s", toolName)
	}

	// Call the tool endpoint
	url := fmt.Sprintf("%s/tools/%s", serverURL, toolName)

	body, err := json.Marshal(arguments)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result RemoteToolResult
	if err := json.Unmarshal(respBody, &result); err != nil {
		return "", err
	}

	if result.Error != "" {
		return "", fmt.Errorf(result.Error)
	}

	return result.Result, nil
}

// convertToOpenAITools converts our tools to OpenAI format
func (c *RemoteMCPClient) convertToOpenAITools() []map[string]interface{} {
	var openaiTools []map[string]interface{}

	for _, tool := range c.tools {
		openaiTool := map[string]interface{}{
			"type": "function",
			"function": map[string]interface{}{
				"name":        tool.Name,
				"description": tool.Description,
				"parameters": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"city": map[string]interface{}{
							"type":        "string",
							"description": "The city name",
						},
					},
					"required": []string{"city"},
				},
			},
		}
		openaiTools = append(openaiTools, openaiTool)
	}

	return openaiTools
}

// Chat performs agentic chat with remote tools
func (c *RemoteMCPClient) Chat(ctx context.Context, userMessage string) (*ChatResponse, error) {
	messages := []openai.ChatCompletionMessageParamUnion{
		openai.SystemMessage("You are a helpful assistant with access to remote tools via HTTP. Use the get_weather tool when users ask about weather."),
		openai.UserMessage(userMessage),
	}

	iterations := 0
	toolsUsed := 0

	for iterations < c.maxIter {
		iterations++

		// Call LLM with tools
		params := openai.ChatCompletionNewParams{
			Model:    openai.ChatModel("deepseek-chat"),
			Messages: messages,
		}

		if len(c.tools) > 0 {
			params.SetExtraFields(map[string]interface{}{
				"tools": c.convertToOpenAITools(),
			})
		}

		completion, err := c.llmClient.Chat.Completions.New(ctx, params)
		if err != nil {
			return nil, fmt.Errorf("LLM request failed: %w", err)
		}

		choice := completion.Choices[0]

		// Check if LLM wants to use tools
		if choice.FinishReason == "tool_calls" && len(choice.Message.ToolCalls) > 0 {
			toolsUsed += len(choice.Message.ToolCalls)

			// Add assistant message with tool calls
			messages = append(messages, openai.AssistantMessage(choice.Message.Content))

			// Execute each tool call
			for _, toolCall := range choice.Message.ToolCalls {
				var args map[string]interface{}
				if err := json.Unmarshal([]byte(toolCall.Function.Arguments), &args); err != nil {
					return nil, fmt.Errorf("failed to parse tool arguments: %w", err)
				}

				// Call the remote tool
				result, err := c.callTool(ctx, toolCall.Function.Name, args)
				if err != nil {
					result = fmt.Sprintf("Error: %v", err)
				}

				// Add tool result to messages
				messages = append(messages, openai.ToolMessage(toolCall.ID, result))
			}

			continue // Loop back to LLM with results
		}

		// LLM has final response
		return &ChatResponse{
			Response:   choice.Message.Content,
			Iterations: iterations,
			ToolsUsed:  toolsUsed,
		}, nil
	}

	return nil, fmt.Errorf("max iterations reached")
}

func main() {
	apiKey := os.Getenv("DEEPSEEK_API_KEY")
	if apiKey == "" {
		log.Fatal("DEEPSEEK_API_KEY environment variable is required")
	}

	// Configure remote servers
	servers := map[string]string{
		"weather": "http://localhost:8081",
		// Add more servers here as they're implemented
		// "calc":    "http://localhost:8082",
		// "contacts": "http://localhost:8083",
	}

	// Create remote MCP client
	client, err := NewRemoteMCPClient(apiKey, servers)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	log.Printf("Connected to %d remote servers with %d tools", len(servers), len(client.tools))

	// Setup Gin
	r := gin.Default()

	// Load templates
	tmpl := template.Must(template.ParseFS(templatesFS, "templates/*.html"))
	r.SetHTMLTemplate(tmpl)

	// Routes
	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"title": "Step 15: Remote MCP Client",
		})
	})

	r.POST("/api/chat", func(c *gin.Context) {
		var req ChatRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		response, err := client.Chat(c.Request.Context(), req.Message)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, response)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "7860"
	}

	log.Printf("Step 15: Remote MCP Client")
	log.Printf("Listening on http://localhost:%s", port)
	log.Printf("Make sure the weather server is running: go run ./cmd/step15-weather-http")

	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

// Step 9: Agentic Loop
// 
// This step demonstrates:
// - The core pattern of all AI agents
// - Call LLM → execute tools → send results → repeat
// - Max iterations safeguard
// - Multi-step reasoning
// - Tool failure handling
//
// Setup:
//   export DEEPSEEK_API_KEY=your_key_here
//
// Run: go run ./cmd/step9
// Open: http://localhost:7860

package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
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
	Response    string      `json:"response"`
	Iterations  int         `json:"iterations"`
	ToolsCalled int         `json:"tools_called"`
	TokensUsed  int64       `json:"tokens_used"`
	Trace       []TraceItem `json:"trace"`
}

// Agent represents an AI agent with tools
type Agent struct {
	client       openai.Client
	tools        []map[string]interface{}
	maxIter      int
	executors    map[string]func(map[string]interface{}) string
}

func NewAgent(client openai.Client) *Agent {
	tools := []map[string]interface{}{
		{
			"type": "function",
			"function": map[string]interface{}{
				"name":        "get_weather",
				"description": "Get the current weather for a location",
				"parameters": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"location": map[string]string{"type": "string", "description": "City name"},
					},
					"required": []string{"location"},
				},
			},
		},
		{
			"type": "function",
			"function": map[string]interface{}{
				"name":        "calculate",
				"description": "Perform mathematical calculations",
				"parameters": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"expression": map[string]string{"type": "string", "description": "Math expression"},
					},
					"required": []string{"expression"},
				},
			},
		},
		{
			"type": "function",
			"function": map[string]interface{}{
				"name":        "get_contact",
				"description": "Look up contact information",
				"parameters": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"name": map[string]string{"type": "string", "description": "Person's name"},
					},
					"required": []string{"name"},
				},
			},
		},
	}

	executors := map[string]func(map[string]interface{}) string{
		"get_weather": execWeather,
		"calculate":   execCalculator,
		"get_contact": execContact,
	}

	return &Agent{
		client:    client,
		tools:     tools,
		maxIter:   10, // Safeguard
		executors: executors,
	}
}

// Run executes the agentic loop
func (a *Agent) Run(ctx context.Context, userMessage string) (string, []TraceItem, int, int64, error) {
	trace := []TraceItem{}
	var totalTokens int64
	toolsCalled := 0

	// Build message history
	messages := []openai.ChatCompletionMessageParamUnion{
		openai.SystemMessage("You are a helpful assistant. Use tools when needed. Continue calling tools until you have all information to answer fully."),
		openai.UserMessage(userMessage),
	}

	trace = append(trace, TraceItem{"llm", "User Query", userMessage})

	for iter := 0; iter < a.maxIter; iter++ {
		trace = append(trace, TraceItem{"result", fmt.Sprintf("--- Iteration %d ---", iter+1), ""})

		// Call LLM
		params := openai.ChatCompletionNewParams{
			Model:    openai.ChatModel("deepseek-chat"),
			Messages: messages,
		}
		toolsJSON, _ := json.Marshal(a.tools)
		params.SetExtraFields(map[string]interface{}{"tools": json.RawMessage(toolsJSON)})

		resp, err := a.client.Chat.Completions.New(ctx, params)
		if err != nil {
			return "", trace, iter, totalTokens, err
		}

		if len(resp.Choices) == 0 {
			return "", trace, iter, totalTokens, fmt.Errorf("no response")
		}

		choice := resp.Choices[0]
		totalTokens += resp.Usage.TotalTokens

		// Check for tool calls
		var toolCalls []struct {
			ID       string `json:"id"`
			Function struct {
				Name      string          `json:"name"`
				Arguments json.RawMessage `json:"arguments"`
			} `json:"function"`
		}

		if tcRaw, ok := choice.Message.JSON.ExtraFields["tool_calls"]; ok {
			json.Unmarshal([]byte(tcRaw.Raw()), &toolCalls)
		}

		if len(toolCalls) == 0 {
			// No more tool calls - we have final answer
			trace = append(trace, TraceItem{"result", "Final Answer", choice.Message.Content})
			return choice.Message.Content, trace, iter + 1, totalTokens, nil
		}

		// Process tool calls
		for _, tc := range toolCalls {
			toolName := tc.Function.Name
			var args map[string]interface{}
			json.Unmarshal(tc.Function.Arguments, &args)

			trace = append(trace, TraceItem{"tool", fmt.Sprintf("Tool Call: %s", toolName), string(tc.Function.Arguments)})

			// Execute tool
			var result string
			if executor, ok := a.executors[toolName]; ok {
				result = executor(args)
			} else {
				result = fmt.Sprintf(`{"error": "Unknown tool: %s"}`, toolName)
			}

			trace = append(trace, TraceItem{"result", "Tool Result", result})
			toolsCalled++

			// Add tool result to messages
			messages = append(messages, openai.UserMessage(fmt.Sprintf("Tool %s result: %s", toolName, result)))
		}
	}

	return "", trace, a.maxIter, totalTokens, fmt.Errorf("max iterations reached")
}

// Tool implementations
func execWeather(args map[string]interface{}) string {
	location, _ := args["location"].(string)
	weatherData := map[string]string{
		"tokyo": `{"temperature": "24°C", "condition": "Sunny"}`,
		"paris": `{"temperature": "18°C", "condition": "Cloudy"}`,
		"london": `{"temperature": "12°C", "condition": "Rainy"}`,
		"new york": `{"temperature": "15°C", "condition": "Clear"}`,
	}
	locLower := strings.ToLower(location)
	for loc, weather := range weatherData {
		if strings.Contains(locLower, loc) {
			return fmt.Sprintf(`%s - %s`, location, weather)
		}
	}
	return fmt.Sprintf(`%s - {"temperature": "22°C", "condition": "Clear"}`, location)
}

func execCalculator(args map[string]interface{}) string {
	expr, _ := args["expression"].(string)
	expr = strings.ReplaceAll(expr, " ", "")
	result := evalExpr(expr)
	return fmt.Sprintf(`{"expression": "%s", "result": %v}`, args["expression"], result)
}

func evalExpr(expr string) float64 {
	for i := len(expr) - 1; i >= 0; i-- {
		c := expr[i]
		if c == '+' || c == '-' {
			left := evalExpr(expr[:i])
			right := evalExpr(expr[i+1:])
			if c == '+' { return left + right }
			return left - right
		}
	}
	for i := len(expr) - 1; i >= 0; i-- {
		c := expr[i]
		if c == '*' || c == '/' {
			left := evalExpr(expr[:i])
			right := evalExpr(expr[i+1:])
			if c == '*' { return left * right }
			if right != 0 { return left / right }
			return 0
		}
	}
	val, _ := strconv.ParseFloat(expr, 64)
	return val
}

func execContact(args map[string]interface{}) string {
	name, _ := args["name"].(string)
	contacts := map[string]string{
		"alice": `{"name": "Alice", "email": "alice@example.com"}`,
		"bob": `{"name": "Bob", "email": "bob@example.com"}`,
		"charlie": `{"name": "Charlie", "email": "charlie@example.com"}`,
	}
	nameLower := strings.ToLower(name)
	for n, contact := range contacts {
		if strings.Contains(nameLower, n) {
			return contact
		}
	}
	return fmt.Sprintf(`{"error": "Contact '%s' not found"}`, name)
}

func main() {
	apiKey := os.Getenv("DEEPSEEK_API_KEY")
	if apiKey == "" {
		fmt.Println("❌ Error: DEEPSEEK_API_KEY required")
		os.Exit(1)
	}

	client := openai.NewClient(
		option.WithAPIKey(apiKey),
		option.WithBaseURL("https://api.deepseek.com"),
	)

	agent := NewAgent(client)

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
		response, trace, iterations, tokens, err := agent.Run(ctx, req.Message)

		if err != nil && response == "" {
			response = fmt.Sprintf("Error: %v", err)
		}

		c.JSON(http.StatusOK, ChatResponse{
			Response:    response,
			Iterations:  iterations,
			ToolsCalled: len(trace) / 3,
			TokensUsed:  tokens,
			Trace:       trace,
		})
	})

	port := 7860
	fmt.Println("🔄 Step 9: Agentic Loop")
	fmt.Printf("📡 Server running at http://localhost:%d\n", port)
	fmt.Println()
	fmt.Println("The Agentic Loop Pattern:")
	fmt.Println("  1. Call LLM with tools")
	fmt.Println("  2. Check for tool calls")
	fmt.Println("  3. Execute tools")
	fmt.Println("  4. Send results back to LLM")
	fmt.Println("  5. Repeat until no tool calls")
	fmt.Println()
	fmt.Println("Safeguards:")
	fmt.Printf("  - Max iterations: %d\n", agent.maxIter)
	fmt.Println("  - Tool failure handling")
	fmt.Println()

	if err := r.Run(fmt.Sprintf(":%d", port)); err != nil {
		panic(err)
	}
}

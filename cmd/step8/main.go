// Step 8: Multi-Tool Agent
// 
// This step demonstrates:
// - Multiple tools (weather, calculator, contacts)
// - LLM as intelligent router - picks the right tool
// - Direct response when no tool is needed
// - Tool registry pattern
//
// Setup:
//   export DEEPSEEK_API_KEY=your_key_here
//
// Run: go run ./cmd/step8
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

type ChatResponse struct {
	Response    string `json:"response"`
	ToolUsed    string `json:"tool_used,omitempty"`
	ToolArgs    string `json:"tool_args,omitempty"`
	ToolResult  string `json:"tool_result,omitempty"`
	NoTool      bool   `json:"no_tool,omitempty"`
}

// Tool definitions
var tools = []map[string]interface{}{
	{
		"type": "function",
		"function": map[string]interface{}{
			"name":        "get_weather",
			"description": "Get the current weather for a location. Use this for weather-related questions.",
			"parameters": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"location": map[string]string{
						"type":        "string",
						"description": "The city name, e.g., 'Tokyo', 'Paris', 'London'",
					},
				},
				"required": []string{"location"},
			},
		},
	},
	{
		"type": "function",
		"function": map[string]interface{}{
			"name":        "calculate",
			"description": "Perform mathematical calculations. Use this for arithmetic operations.",
			"parameters": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"expression": map[string]string{
						"type":        "string",
						"description": "The mathematical expression to evaluate, e.g., '25 * 4 + 10'",
					},
				},
				"required": []string{"expression"},
			},
		},
	},
	{
		"type": "function",
		"function": map[string]interface{}{
			"name":        "get_contact",
			"description": "Look up contact information for a person by name. Use this for contact lookups.",
			"parameters": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"name": map[string]string{
						"type":        "string",
						"description": "The name of the person to look up",
					},
				},
				"required": []string{"name"},
			},
		},
	},
}

// Tool implementations
func executeWeather(args map[string]interface{}) string {
	location, _ := args["location"].(string)
	
	weatherData := map[string]string{
		"tokyo":    `{"temperature": "24°C", "condition": "Sunny", "humidity": "55%"}`,
		"paris":    `{"temperature": "18°C", "condition": "Partly Cloudy", "humidity": "65%"}`,
		"new york": `{"temperature": "15°C", "condition": "Rainy", "humidity": "80%"}`,
		"london":   `{"temperature": "12°C", "condition": "Overcast", "humidity": "75%"}`,
		"sydney":   `{"temperature": "28°C", "condition": "Sunny", "humidity": "45%"}`,
		"beijing":  `{"temperature": "20°C", "condition": "Clear", "humidity": "50%"}`,
	}
	
	locLower := strings.ToLower(location)
	for loc, weather := range weatherData {
		if strings.Contains(locLower, loc) {
			return weather
		}
	}
	
	return fmt.Sprintf(`{"temperature": "22°C", "condition": "Clear", "humidity": "60%%"}`)
}

func executeCalculator(args map[string]interface{}) string {
	expr, _ := args["expression"].(string)
	
	// Simple calculator - evaluate basic expressions
	// Remove spaces
	expr = strings.ReplaceAll(expr, " ", "")
	
	// Handle basic operations
	result := evaluateExpr(expr)
	return fmt.Sprintf(`{"expression": "%s", "result": %v}`, args["expression"], result)
}

func evaluateExpr(expr string) float64 {
	// Simple expression evaluator for +, -, *, /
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
	
	// Must be a number
	val, _ := strconv.ParseFloat(expr, 64)
	return val
}

func executeContact(args map[string]interface{}) string {
	name, _ := args["name"].(string)
	
	contacts := map[string]string{
		"alice":   `{"name": "Alice Johnson", "email": "alice@example.com", "phone": "+1-555-0101", "role": "Engineering Manager"}`,
		"bob":     `{"name": "Bob Smith", "email": "bob@example.com", "phone": "+1-555-0102", "role": "Senior Developer"}`,
		"charlie": `{"name": "Charlie Brown", "email": "charlie@example.com", "phone": "+1-555-0103", "role": "Product Manager"}`,
		"diana":   `{"name": "Diana Prince", "email": "diana@example.com", "phone": "+1-555-0104", "role": "UX Designer"}`,
		"eve":     `{"name": "Eve Wilson", "email": "eve@example.com", "phone": "+1-555-0105", "role": "Data Scientist"}`,
	}
	
	nameLower := strings.ToLower(name)
	for n, contact := range contacts {
		if strings.Contains(nameLower, n) {
			return contact
		}
	}
	
	return fmt.Sprintf(`{"error": "Contact not found", "name": "%s"}`, name)
}

func main() {
	apiKey := os.Getenv("DEEPSEEK_API_KEY")
	if apiKey == "" {
		fmt.Println("❌ Error: DEEPSEEK_API_KEY environment variable is required")
		os.Exit(1)
	}

	client := openai.NewClient(
		option.WithAPIKey(apiKey),
		option.WithBaseURL("https://api.deepseek.com"),
	)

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

		// Build request with tools
		params := openai.ChatCompletionNewParams{
			Model: openai.ChatModel("deepseek-chat"),
			Messages: []openai.ChatCompletionMessageParamUnion{
				openai.SystemMessage("You are a helpful assistant with access to tools. Use tools when appropriate. If no tool is needed, answer directly."),
				openai.UserMessage(req.Message),
			},
		}
		
		toolsJSON, _ := json.Marshal(tools)
		params.SetExtraFields(map[string]interface{}{
			"tools": json.RawMessage(toolsJSON),
		})

		resp, err := client.Chat.Completions.New(ctx, params)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		if len(resp.Choices) == 0 {
			c.JSON(http.StatusOK, ChatResponse{Response: "No response"})
			return
		}

		choice := resp.Choices[0]
		response := ChatResponse{}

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

		if len(toolCalls) > 0 {
			toolCall := toolCalls[0]
			toolName := toolCall.Function.Name
			
			// Parse arguments
			var args map[string]interface{}
			json.Unmarshal(toolCall.Function.Arguments, &args)
			
			argsJSON, _ := json.Marshal(args)
			
			// Execute tool
			var result string
			switch toolName {
			case "get_weather":
				result = executeWeather(args)
			case "calculate":
				result = executeCalculator(args)
			case "get_contact":
				result = executeContact(args)
			default:
				result = fmt.Sprintf(`{"error": "Unknown tool: %s"}`, toolName)
			}
			
			response.ToolUsed = toolName
			response.ToolArgs = string(argsJSON)
			response.ToolResult = result
			
			// Get final response with tool result
			finalResp, err := client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
				Model: openai.ChatModel("deepseek-chat"),
				Messages: []openai.ChatCompletionMessageParamUnion{
					openai.SystemMessage("You are a helpful assistant. Use the tool results to answer naturally."),
					openai.UserMessage(req.Message),
					openai.AssistantMessage(fmt.Sprintf("I used the %s tool.", toolName)),
					openai.UserMessage(fmt.Sprintf("Tool result: %s", result)),
				},
			})
			
			if err == nil && len(finalResp.Choices) > 0 {
				response.Response = finalResp.Choices[0].Message.Content
			} else {
				response.Response = fmt.Sprintf("Result: %s", result)
			}
		} else {
			// No tool call - direct response
			response.Response = choice.Message.Content
			response.NoTool = true
		}

		c.JSON(http.StatusOK, response)
	})

	port := 7860
	fmt.Println("🤖 Step 8: Multi-Tool Agent")
	fmt.Printf("📡 Server running at http://localhost:%d\n", port)
	fmt.Println()
	fmt.Println("Available Tools:")
	fmt.Println("  1. get_weather(location) - Weather lookup")
	fmt.Println("  2. calculate(expression) - Math calculator")
	fmt.Println("  3. get_contact(name) - Contact lookup")
	fmt.Println()
	fmt.Println("The LLM acts as an intelligent router:")
	fmt.Println("  - Picks the right tool based on question")
	fmt.Println("  - Answers directly if no tool needed")
	fmt.Println()

	if err := r.Run(fmt.Sprintf(":%d", port)); err != nil {
		panic(err)
	}
}

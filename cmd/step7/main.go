// Step 7: API Tool Calling
// 
// This step demonstrates:
// - Defining tools using JSON Schema
// - Using DeepSeek/OpenAI native tool calling
// - Handling tool_call responses
// - The reliable, production-ready approach
//
// Setup:
//   export DEEPSEEK_API_KEY=your_key_here
//
// Run: go run ./cmd/step7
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

	"github.com/gin-gonic/gin"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

//go:embed templates/*.html
var templatesFS embed.FS

type ChatRequest struct {
	Message string `json:"message"`
}

type ToolCallInfo struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type ChatResponse struct {
	Response   string        `json:"response"`
	ToolCall   *ToolCallInfo `json:"tool_call,omitempty"`
	ToolSchema interface{}   `json:"tool_schema,omitempty"`
	ToolResult string        `json:"tool_result,omitempty"`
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

	// Tool schema for display
	toolSchema := map[string]interface{}{
		"type": "function",
		"function": map[string]interface{}{
			"name":        "get_weather",
			"description": "Get the current weather for a location",
			"parameters": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"location": map[string]string{
						"type":        "string",
						"description": "The city and country",
					},
				},
				"required": []string{"location"},
			},
		},
	}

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

		// Call LLM with tools defined using SetExtraFields
		// The OpenAI SDK v3 uses different pattern for tools
		params := openai.ChatCompletionNewParams{
			Model: openai.ChatModel("deepseek-chat"),
			Messages: []openai.ChatCompletionMessageParamUnion{
				openai.SystemMessage("You are a helpful assistant. Use the get_weather tool when asked about weather."),
				openai.UserMessage(req.Message),
			},
		}
		
		// Add tools via extra fields (SDK v3 pattern)
		toolsJSON, _ := json.Marshal([]map[string]interface{}{toolSchema})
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
		response := ChatResponse{ToolSchema: toolSchema}

		// Check for tool calls in extra fields
		var toolCalls []struct {
			ID       string `json:"id"`
			Type     string `json:"type"`
			Function struct {
				Name      string `json:"name"`
				Arguments string `json:"arguments"`
			} `json:"function"`
		}

		if tcRaw, ok := choice.Message.JSON.ExtraFields["tool_calls"]; ok {
			json.Unmarshal([]byte(tcRaw.Raw()), &toolCalls)
		}

		if len(toolCalls) > 0 {
			toolCall := toolCalls[0]
			
			response.ToolCall = &ToolCallInfo{
				Name:      toolCall.Function.Name,
				Arguments: toolCall.Function.Arguments,
			}

			// Parse arguments
			var args struct {
				Location string `json:"location"`
			}
			json.Unmarshal([]byte(toolCall.Function.Arguments), &args)

			// Execute tool
			result := executeWeatherTool(args.Location)
			response.ToolResult = result

			// Build messages with tool result
			// Use SetExtraFields for tool role message
			toolMsg := openai.UserMessage(fmt.Sprintf("Tool result for %s: %s", args.Location, result))
			
			finalResp, err := client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
				Model: openai.ChatModel("deepseek-chat"),
				Messages: []openai.ChatCompletionMessageParamUnion{
					openai.SystemMessage("You are a helpful assistant. Use the provided weather data to answer naturally."),
					openai.UserMessage(req.Message),
					openai.AssistantMessage(fmt.Sprintf("I'll check the weather for %s.", args.Location)),
					toolMsg,
				},
			})

			if err == nil && len(finalResp.Choices) > 0 {
				response.Response = finalResp.Choices[0].Message.Content
			} else {
				response.Response = fmt.Sprintf("The weather in %s: %s", args.Location, result)
			}
		} else {
			// No tool call - direct response
			response.Response = choice.Message.Content
		}

		c.JSON(http.StatusOK, response)
	})

	port := 7860
	fmt.Println("✅ Step 7: API Tool Calling")
	fmt.Printf("📡 Server running at http://localhost:%d\n", port)
	fmt.Println()
	fmt.Println("Native API Tool Calling (Reliable):")
	fmt.Println("  1. Define tools as JSON Schema")
	fmt.Println("  2. API returns structured tool_call")
	fmt.Println("  3. Execute function locally")
	fmt.Println("  4. Return result to LLM")
	fmt.Println("  5. Get grounded natural response")
	fmt.Println()

	if err := r.Run(fmt.Sprintf(":%d", port)); err != nil {
		panic(err)
	}
}

func executeWeatherTool(location string) string {
	weatherData := map[string]string{
		"tokyo":    `{"temperature": "24°C", "condition": "Sunny", "humidity": "55%"}`,
		"paris":    `{"temperature": "18°C", "condition": "Partly Cloudy", "humidity": "65%"}`,
		"new york": `{"temperature": "15°C", "condition": "Rainy", "humidity": "80%"}`,
		"london":   `{"temperature": "12°C", "condition": "Overcast", "humidity": "75%"}`,
		"sydney":   `{"temperature": "28°C", "condition": "Sunny", "humidity": "45%"}`,
		"beijing":  `{"temperature": "20°C", "condition": "Clear", "humidity": "50%"}`,
	}
	
	for loc, weather := range weatherData {
		if containsIgnoreCase(location, loc) {
			return weather
		}
	}
	
	return fmt.Sprintf(`{"temperature": "22°C", "condition": "Clear", "humidity": "60%%", "note": "mock data for %s"}`, location)
}

func containsIgnoreCase(s, substr string) bool {
	sLower := make([]byte, len(s))
	for i, c := range []byte(s) {
		if c >= 'A' && c <= 'Z' {
			sLower[i] = c + 32
		} else {
			sLower[i] = c
		}
	}
	subLower := make([]byte, len(substr))
	for i, c := range []byte(substr) {
		if c >= 'A' && c <= 'Z' {
			subLower[i] = c + 32
		} else {
			subLower[i] = c
		}
	}
	return containsString(string(sLower), string(subLower))
}

func containsString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// Step 6: Manual Tool Calling
// 
// This step demonstrates:
// - Forcing JSON output via system prompt
// - Parsing JSON to extract function calls
// - Executing tools locally
// - Returning grounded response
// 
// THE FRAGILE APPROACH: 
// - LLM might output invalid JSON
// - No schema validation
// - Manual parsing is error-prone
//
// Setup:
//   export DEEPSEEK_API_KEY=your_key_here
//
// Run: go run ./cmd/step6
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
	Response   string `json:"response"`
	ToolCalled bool   `json:"tool_called"`
	ToolName   string `json:"tool_name,omitempty"`
	ToolArgs   string `json:"tool_args,omitempty"`
	ToolResult string `json:"tool_result,omitempty"`
}

// ToolCallRequest represents parsed tool call from LLM JSON
type ToolCallRequest struct {
	Function string                 `json:"function"`
	Args     map[string]interface{} `json:"args"`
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

		// Step 1: Force JSON output via system prompt
		// This is the MANUAL approach - fragile!
		systemPrompt := `You are a helpful assistant. When asked about weather, respond with JSON only.

If the user asks about weather, respond with this EXACT JSON format:
{"function": "get_weather", "args": {"location": "<the location mentioned>"}}

If the question is NOT about weather, respond normally in plain text.

IMPORTANT: 
- For weather questions, output ONLY the JSON object, nothing else
- Extract the location from the user's question
- Be precise with the location name`

		// First LLM call - try to get tool call
		resp, err := client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
			Model: openai.ChatModel("deepseek-chat"),
			Messages: []openai.ChatCompletionMessageParamUnion{
				openai.SystemMessage(systemPrompt),
				openai.UserMessage(req.Message),
			},
		})

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		if len(resp.Choices) == 0 {
			c.JSON(http.StatusOK, ChatResponse{Response: "No response"})
			return
		}

		content := resp.Choices[0].Message.Content

		// Step 2: Try to parse as JSON (manual tool call detection)
		var toolCall ToolCallRequest
		response := ChatResponse{}

		// Try to parse as JSON - this is the fragile part!
		if err := json.Unmarshal([]byte(content), &toolCall); err == nil {
			// Successfully parsed - it's a tool call
			if toolCall.Function == "get_weather" {
				response.ToolCalled = true
				response.ToolName = "get_weather"
				
				// Get location from args
				location, _ := toolCall.Args["location"].(string)
				if location == "" {
					location = "unknown"
				}
				
				argsJSON, _ := json.Marshal(toolCall.Args)
				response.ToolArgs = string(argsJSON)
				
				// Step 3: Execute function locally
				result := executeWeatherTool(location)
				response.ToolResult = result
				
				// Step 4: Send result back to LLM for natural language response
				groundedResp, err := client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
					Model: openai.ChatModel("deepseek-chat"),
					Messages: []openai.ChatCompletionMessageParamUnion{
						openai.SystemMessage("You are a helpful assistant. Use the provided weather data to answer naturally."),
						openai.UserMessage(fmt.Sprintf("The weather data for %s is: %s. Please tell me about the weather in a friendly way.", location, result)),
					},
				})
				
				if err == nil && len(groundedResp.Choices) > 0 {
					// Step 5: Get grounded response
					response.Response = groundedResp.Choices[0].Message.Content
				} else {
					response.Response = fmt.Sprintf("The weather in %s: %s", location, result)
				}
			} else {
				// Unknown function
				response.Response = fmt.Sprintf("Unknown function: %s", toolCall.Function)
			}
		} else {
			// Not JSON - direct response
			response.Response = content
			response.ToolCalled = false
		}

		c.JSON(http.StatusOK, response)
	})

	port := 7860
	fmt.Println("🔧 Step 6: Manual Tool Calling")
	fmt.Printf("📡 Server running at http://localhost:%d\n", port)
	fmt.Println()
	fmt.Println("The Manual Approach (Fragile):")
	fmt.Println("  1. Force JSON via system prompt")
	fmt.Println("  2. Parse JSON from LLM response")
	fmt.Println("  3. Execute function locally")
	fmt.Println("  4. Send result back to LLM")
	fmt.Println("  5. Get grounded response")
	fmt.Println()
	fmt.Println("⚠️ Problems with this approach:")
	fmt.Println("  - JSON might be invalid")
	fmt.Println("  - No schema validation")
	fmt.Println("  - Parsing errors are common")
	fmt.Println("  - See Step 7 for the proper API approach")
	fmt.Println()

	if err := r.Run(fmt.Sprintf(":%d", port)); err != nil {
		panic(err)
	}
}

// executeWeatherTool is a mock weather function
func executeWeatherTool(location string) string {
	// Mock weather data
	weatherData := map[string]string{
		"tokyo":    `{"temperature": "24°C", "condition": "Sunny", "humidity": "55%"}`,
		"paris":    `{"temperature": "18°C", "condition": "Partly Cloudy", "humidity": "65%"}`,
		"new york": `{"temperature": "15°C", "condition": "Rainy", "humidity": "80%"}`,
		"london":   `{"temperature": "12°C", "condition": "Overcast", "humidity": "75%"}`,
		"sydney":   `{"temperature": "28°C", "condition": "Sunny", "humidity": "45%"}`,
		"beijing":  `{"temperature": "20°C", "condition": "Clear", "humidity": "50%"}`,
	}
	
	loc := strings.ToLower(location)
	if weather, ok := weatherData[loc]; ok {
		return weather
	}
	
	// Default weather
	return fmt.Sprintf(`{"temperature": "22°C", "condition": "Clear", "humidity": "60%", "note": "mock data for %s"}`, location)
}

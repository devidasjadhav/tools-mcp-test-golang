// Step 7: API Tool Calling
// 
// This step demonstrates:
// - Defining tools using JSON Schema
// - Using DeepSeek/OpenAI native tool calling
// - Handling tool_call responses
// - Direct HTTP approach for full control
//
// Setup:
//   export DEEPSEEK_API_KEY=your_key_here
//
// Run: go run ./cmd/step7
// Open: http://localhost:7860

package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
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

// API request/response types
type APIMessage struct {
	Role       string     `json:"role"`
	Content    string     `json:"content,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
}

type ToolCall struct {
	ID       string `json:"id,omitempty"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

type Tool struct {
	Type     string   `json:"type"`
	Function Function `json:"function"`
}

type Function struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  map[string]interface{} `json:"parameters"`
}

type APIRequest struct {
	Model    string       `json:"model"`
	Messages []APIMessage `json:"messages"`
	Tools    []Tool       `json:"tools,omitempty"`
}

type APIResponse struct {
	ID      string `json:"id"`
	Choices []struct {
		Index        int        `json:"index"`
		Message      APIMessage `json:"message"`
		FinishReason string     `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		TotalTokens int `json:"total_tokens"`
	} `json:"usage"`
}

var apiKey string

func main() {
	apiKey = os.Getenv("DEEPSEEK_API_KEY")
	if apiKey == "" {
		fmt.Println("❌ Error: DEEPSEEK_API_KEY environment variable is required")
		os.Exit(1)
	}

	r := gin.Default()

	tmpl := template.Must(template.ParseFS(templatesFS, "templates/*.html"))
	r.SetHTMLTemplate(tmpl)

	// Tool schema for display and API
	toolSchema := Tool{
		Type: "function",
		Function: Function{
			Name:        "get_weather",
			Description: "Get the current weather for a location",
			Parameters: map[string]interface{}{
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

		response := ChatResponse{ToolSchema: toolSchema}

		// Build API request with tools
		apiReq := APIRequest{
			Model: "deepseek-chat",
			Messages: []APIMessage{
				{Role: "system", Content: "You are a helpful assistant. Use the get_weather tool when asked about weather."},
				{Role: "user", Content: req.Message},
			},
			Tools: []Tool{toolSchema},
		}

		// Call DeepSeek API
		resp, err := callDeepSeekAPI(apiReq)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		if len(resp.Choices) == 0 {
			c.JSON(http.StatusOK, ChatResponse{Response: "No response"})
			return
		}

		choice := resp.Choices[0]

		// Check for tool calls
		if len(choice.Message.ToolCalls) > 0 {
			tc := choice.Message.ToolCalls[0]
			
			response.ToolCall = &ToolCallInfo{
				Name:      tc.Function.Name,
				Arguments: tc.Function.Arguments,
			}

			// Parse arguments
			var args struct {
				Location string `json:"location"`
			}
			json.Unmarshal([]byte(tc.Function.Arguments), &args)

			// Execute tool
			result := executeWeatherTool(args.Location)
			response.ToolResult = result

			// Send tool result back to LLM
			apiReq2 := APIRequest{
				Model: "deepseek-chat",
				Messages: []APIMessage{
					{Role: "system", Content: "You are a helpful assistant. Use the provided weather data to answer naturally."},
					{Role: "user", Content: req.Message},
					{Role: "assistant", Content: "", ToolCalls: choice.Message.ToolCalls},
					{Role: "tool", Content: result, ToolCallID: tc.ID},
				},
			}

			finalResp, err := callDeepSeekAPI(apiReq2)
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
	fmt.Println("Native API Tool Calling (Direct HTTP):")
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

// callDeepSeekAPI makes a direct HTTP call to DeepSeek API
func callDeepSeekAPI(req APIRequest) (*APIResponse, error) {
	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Debug: print request
	fmt.Printf("🔍 Request: %s\n", string(reqBody))

	httpReq, err := http.NewRequestWithContext(context.Background(), "POST", 
		"https://api.deepseek.com/chat/completions",
		bytes.NewReader(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)

	client := &http.Client{}
	httpResp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer httpResp.Body.Close()

	body, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Debug: print response
	fmt.Printf("📤 Response: %s\n", string(body))

	if httpResp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error (status %d): %s", httpResp.StatusCode, string(body))
	}

	var apiResp APIResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &apiResp, nil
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

	locLower := strings.ToLower(location)
	for loc, weather := range weatherData {
		if strings.Contains(locLower, loc) {
			return weather
		}
	}

	return fmt.Sprintf(`{"temperature": "22°C", "condition": "Clear", "humidity": "60%%", "note": "mock data for %s"}`, location)
}

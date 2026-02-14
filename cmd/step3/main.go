// Step 3: REST API Backend
// 
// This step demonstrates:
// - Building RESTful APIs with Gin
// - POST /chat endpoint for AI completions
// - GET /models endpoint for listing available models
// - JSON request/response handling
// - CORS configuration for frontend access
//
// Setup:
//   export DEEPSEEK_API_KEY=your_key_here
//
// Run: go run ./cmd/step3
// API Docs: http://localhost:8000/docs

package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

// ChatRequest represents a chat request
type ChatRequest struct {
	Message   string    `json:"message" binding:"required"`
	History   []Message `json:"history,omitempty"`
	MaxTokens int       `json:"max_tokens,omitempty"`
}

// Message represents a chat message
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatResponse represents a chat response
type ChatResponse struct {
	Response  string `json:"response"`
	Model     string `json:"model"`
	Tokens    Tokens `json:"tokens"`
	Timestamp string `json:"timestamp"`
}

// Tokens represents token usage
type Tokens struct {
	Prompt     int64 `json:"prompt"`
	Completion int64 `json:"completion"`
	Total      int64 `json:"total"`
}

// ModelsResponse represents the models list response
type ModelsResponse struct {
	Models []ModelInfo `json:"models"`
}

// ModelInfo represents model information
type ModelInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    int    `json:"code"`
	Details string `json:"details,omitempty"`
}

func main() {
	// Get API key from environment
	apiKey := os.Getenv("DEEPSEEK_API_KEY")
	if apiKey == "" {
		fmt.Println("❌ Error: DEEPSEEK_API_KEY environment variable is required")
		fmt.Println("   Set it with: export DEEPSEEK_API_KEY=your_key_here")
		os.Exit(1)
	}

	// Create OpenAI client configured for DeepSeek
	client := openai.NewClient(
		option.WithAPIKey(apiKey),
		option.WithBaseURL("https://api.deepseek.com"),
	)

	// Create Gin router
	r := gin.Default()

	// Configure CORS
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// API routes group
	api := r.Group("/api/v1")
	{
		// POST /api/v1/chat - Chat completion endpoint
		api.POST("/chat", func(c *gin.Context) {
			var req ChatRequest
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(http.StatusBadRequest, ErrorResponse{
					Error:   "Invalid request",
					Code:    http.StatusBadRequest,
					Details: err.Error(),
				})
				return
			}

			// Build messages
			messages := []openai.ChatCompletionMessageParamUnion{
				openai.SystemMessage("You are a helpful AI assistant."),
			}

			// Add history
			for _, msg := range req.History {
				switch msg.Role {
				case "user":
					messages = append(messages, openai.UserMessage(msg.Content))
				case "assistant":
					messages = append(messages, openai.AssistantMessage(msg.Content))
				}
			}

			// Add current message
			messages = append(messages, openai.UserMessage(req.Message))

			// Set max tokens
			maxTokens := int64(1024)
			if req.MaxTokens > 0 {
				maxTokens = int64(req.MaxTokens)
			}

			// Call DeepSeek API
			ctx := context.Background()
			resp, err := client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
				Model:     openai.ChatModel("deepseek-chat"),
				Messages:  messages,
				MaxTokens: openai.Int(maxTokens),
			})

			if err != nil {
				c.JSON(http.StatusInternalServerError, ErrorResponse{
					Error:   "AI request failed",
					Code:    http.StatusInternalServerError,
					Details: err.Error(),
				})
				return
			}

			if len(resp.Choices) == 0 {
				c.JSON(http.StatusInternalServerError, ErrorResponse{
					Error: "No response from AI",
					Code:  http.StatusInternalServerError,
				})
				return
			}

			// Return response
			c.JSON(http.StatusOK, ChatResponse{
				Response: resp.Choices[0].Message.Content,
				Model:    "deepseek-chat",
				Tokens: Tokens{
					Prompt:     resp.Usage.PromptTokens,
					Completion: resp.Usage.CompletionTokens,
					Total:      resp.Usage.TotalTokens,
				},
				Timestamp: time.Now().Format(time.RFC3339),
			})
		})

		// GET /api/v1/models - List available models
		api.GET("/models", func(c *gin.Context) {
			c.JSON(http.StatusOK, ModelsResponse{
				Models: []ModelInfo{
					{
						ID:          "deepseek-chat",
						Name:        "DeepSeek Chat",
						Description: "General-purpose chat model with strong reasoning capabilities",
					},
					{
						ID:          "deepseek-reasoner",
						Name:        "DeepSeek Reasoner",
						Description: "Advanced reasoning model for complex tasks",
					},
				},
			})
		})

		// GET /api/v1/health - Health check
		api.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"status":  "ok",
				"version": "1.0.0",
				"time":    time.Now().Format(time.RFC3339),
			})
		})
	}

	// API documentation page
	r.GET("/docs", func(c *gin.Context) {
		c.Header("Content-Type", "text/html")
		c.String(http.StatusOK, `<!DOCTYPE html>
<html>
<head>
    <title>Step 3: REST API Documentation</title>
    <style>
        body { font-family: system-ui, sans-serif; max-width: 800px; margin: 50px auto; padding: 20px; background: #1a1a2e; color: #e0e0e0; }
        h1 { color: #667eea; }
        h2 { color: #764ba2; margin-top: 30px; }
        code { background: #2a2a4a; padding: 2px 8px; border-radius: 4px; }
        pre { background: #2a2a4a; padding: 15px; border-radius: 8px; overflow-x: auto; }
        .endpoint { border-left: 3px solid #667eea; padding-left: 15px; margin: 20px 0; }
        .method { color: #4ade80; font-weight: bold; }
        .url { color: #fbbf24; }
    </style>
</head>
<body>
    <h1>🚀 Step 3: REST API Documentation</h1>
    <p>A RESTful API for AI chat completions using DeepSeek.</p>
    
    <h2>Endpoints</h2>
    
    <div class="endpoint">
        <h3><span class="method">POST</span> <span class="url">/api/v1/chat</span></h3>
        <p>Send a chat message and receive an AI response.</p>
        <h4>Request Body:</h4>
        <pre><code>{
    "message": "Hello, how are you?",
    "history": [
        {"role": "user", "content": "Hi"},
        {"role": "assistant", "content": "Hello!"}
    ],
    "max_tokens": 1024
}</code></pre>
        <h4>Response:</h4>
        <pre><code>{
    "response": "I'm doing well, thank you for asking!",
    "model": "deepseek-chat",
    "tokens": {
        "prompt": 15,
        "completion": 10,
        "total": 25
    },
    "timestamp": "2026-02-14T19:00:00Z"
}</code></pre>
    </div>
    
    <div class="endpoint">
        <h3><span class="method">GET</span> <span class="url">/api/v1/models</span></h3>
        <p>List available AI models.</p>
    </div>
    
    <div class="endpoint">
        <h3><span class="method">GET</span> <span class="url">/api/v1/health</span></h3>
        <p>Check API health status.</p>
    </div>
    
    <h2>Testing with curl</h2>
    <pre><code># Chat endpoint
curl -X POST http://localhost:8000/api/v1/chat \
  -H "Content-Type: application/json" \
  -d '{"message": "Hello!"}'

# Models endpoint
curl http://localhost:8000/api/v1/models

# Health check
curl http://localhost:8000/api/v1/health</code></pre>
</body>
</html>`)
	})

	// Redirect root to docs
	r.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/docs")
	})

	// Start server
	port := 8000
	fmt.Println("🚀 Step 3: REST API Backend")
	fmt.Printf("📡 Server running at http://localhost:%d\n", port)
	fmt.Println("📚 API Documentation: http://localhost:8000/docs")
	fmt.Println("🔑 Using DeepSeek API (deepseek-chat model)")
	fmt.Println("Press Ctrl+C to stop")
	fmt.Println()

	if err := r.Run(fmt.Sprintf(":%d", port)); err != nil {
		panic(fmt.Sprintf("Failed to start server: %v", err))
	}
}

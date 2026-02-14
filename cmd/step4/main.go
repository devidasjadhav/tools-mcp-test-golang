// Step 4: Frontend + Backend Architecture
// 
// This step demonstrates:
// - Single binary with multiple modes (--mode flag)
// - Frontend mode: Serves web UI that calls backend API
// - Backend mode: REST API server
// - Both mode: Runs both concurrently
//
// Setup:
//   export DEEPSEEK_API_KEY=your_key_here
//
// Run modes:
//   go run ./cmd/step4 --mode=backend   # API on :8000
//   go run ./cmd/step4 --mode=frontend  # UI on :7860
//   go run ./cmd/step4 --mode=both      # Both servers

package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

//go:embed templates/*.html
var templatesFS embed.FS

// Configuration
type Config struct {
	Mode           string
	BackendPort    int
	FrontendPort   int
	DeepSeekAPIKey string
}

// Request/Response types
type ChatRequest struct {
	Message   string    `json:"message" binding:"required"`
	History   []Message `json:"history,omitempty"`
	MaxTokens int       `json:"max_tokens,omitempty"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatResponse struct {
	Response  string `json:"response"`
	Model     string `json:"model"`
	Tokens    Tokens `json:"tokens"`
	Timestamp string `json:"timestamp"`
}

type Tokens struct {
	Prompt     int64 `json:"prompt"`
	Completion int64 `json:"completion"`
	Total      int64 `json:"total"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Code    int    `json:"code"`
	Details string `json:"details,omitempty"`
}

func main() {
	// Parse flags
	mode := flag.String("mode", "both", "Run mode: backend, frontend, or both")
	backendPort := flag.Int("backend-port", 8000, "Backend API port")
	frontendPort := flag.Int("frontend-port", 7860, "Frontend UI port")
	flag.Parse()

	// Get API key
	apiKey := os.Getenv("DEEPSEEK_API_KEY")
	if apiKey == "" && (*mode == "backend" || *mode == "both") {
		fmt.Println("❌ Error: DEEPSEEK_API_KEY environment variable is required for backend mode")
		fmt.Println("   Set it with: export DEEPSEEK_API_KEY=your_key_here")
		os.Exit(1)
	}

	cfg := Config{
		Mode:           *mode,
		BackendPort:    *backendPort,
		FrontendPort:   *frontendPort,
		DeepSeekAPIKey: apiKey,
	}

	fmt.Println("🚀 Step 4: Frontend + Backend Architecture")
	fmt.Printf("📋 Mode: %s\n", cfg.Mode)
	fmt.Println()

	var wg sync.WaitGroup

	switch cfg.Mode {
	case "backend":
		wg.Add(1)
		go func() {
			defer wg.Done()
			runBackend(cfg)
		}()

	case "frontend":
		wg.Add(1)
		go func() {
			defer wg.Done()
			runFrontend(cfg)
		}()

	case "both":
		wg.Add(2)
		go func() {
			defer wg.Done()
			runBackend(cfg)
		}()
		go func() {
			defer wg.Done()
			runFrontend(cfg)
		}()

	default:
		fmt.Printf("❌ Invalid mode: %s. Use: backend, frontend, or both\n", cfg.Mode)
		os.Exit(1)
	}

	wg.Wait()
}

// runBackend starts the REST API server
func runBackend(cfg Config) {
	client := openai.NewClient(
		option.WithAPIKey(cfg.DeepSeekAPIKey),
		option.WithBaseURL("https://api.deepseek.com"),
	)

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	// CORS for frontend access
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	api := r.Group("/api/v1")
	{
		api.POST("/chat", func(c *gin.Context) {
			var req ChatRequest
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(http.StatusBadRequest, ErrorResponse{
					Error: "Invalid request", Code: http.StatusBadRequest, Details: err.Error(),
				})
				return
			}

			messages := []openai.ChatCompletionMessageParamUnion{
				openai.SystemMessage("You are a helpful AI assistant."),
			}
			for _, msg := range req.History {
				switch msg.Role {
				case "user":
					messages = append(messages, openai.UserMessage(msg.Content))
				case "assistant":
					messages = append(messages, openai.AssistantMessage(msg.Content))
				}
			}
			messages = append(messages, openai.UserMessage(req.Message))

			maxTokens := int64(1024)
			if req.MaxTokens > 0 {
				maxTokens = int64(req.MaxTokens)
			}

			ctx := context.Background()
			resp, err := client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
				Model:     openai.ChatModel("deepseek-chat"),
				Messages:  messages,
				MaxTokens: openai.Int(maxTokens),
			})

			if err != nil {
				c.JSON(http.StatusInternalServerError, ErrorResponse{
					Error: "AI request failed", Code: http.StatusInternalServerError, Details: err.Error(),
				})
				return
			}

			if len(resp.Choices) == 0 {
				c.JSON(http.StatusInternalServerError, ErrorResponse{
					Error: "No response from AI", Code: http.StatusInternalServerError,
				})
				return
			}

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

		api.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "ok", "time": time.Now().Format(time.RFC3339)})
		})
	}

	fmt.Printf("📡 Backend API running at http://localhost:%d\n", cfg.BackendPort)
	if err := r.Run(fmt.Sprintf(":%d", cfg.BackendPort)); err != nil {
		fmt.Printf("❌ Backend error: %v\n", err)
	}
}

// runFrontend starts the web UI server
func runFrontend(cfg Config) {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	// Load templates
	tmpl := template.Must(template.ParseFS(templatesFS, "templates/*.html"))
	r.SetHTMLTemplate(tmpl)

	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "chat.html", nil)
	})

	fmt.Printf("🌐 Frontend UI running at http://localhost:%d\n", cfg.FrontendPort)
	fmt.Println("   Open this URL in your browser")
	if err := r.Run(fmt.Sprintf(":%d", cfg.FrontendPort)); err != nil {
		fmt.Printf("❌ Frontend error: %v\n", err)
	}
}

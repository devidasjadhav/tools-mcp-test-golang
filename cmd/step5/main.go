// Step 5: Hallucination Demo
// 
// This step demonstrates:
// - Why LLMs need tools - they can't know real-time information
// - LLMs confidently make up answers (hallucination)
// - The problem that tool calling solves
//
// Setup:
//   export DEEPSEEK_API_KEY=your_key_here
//
// Run: go run ./cmd/step5
// Open: http://localhost:7860

package main

import (
	"context"
	"embed"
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

type AskRequest struct {
	Question string `json:"question" binding:"required"`
}

type AskResponse struct {
	Response string `json:"response"`
}

func main() {
	// Get API key
	apiKey := os.Getenv("DEEPSEEK_API_KEY")
	if apiKey == "" {
		fmt.Println("❌ Error: DEEPSEEK_API_KEY environment variable is required")
		fmt.Println("   Set it with: export DEEPSEEK_API_KEY=your_key_here")
		os.Exit(1)
	}

	// Create client
	client := openai.NewClient(
		option.WithAPIKey(apiKey),
		option.WithBaseURL("https://api.deepseek.com"),
	)

	// Create router
	r := gin.Default()

	// Load templates
	tmpl := template.Must(template.ParseFS(templatesFS, "templates/*.html"))
	r.SetHTMLTemplate(tmpl)

	// Serve index
	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", nil)
	})

	// API endpoint
	r.POST("/api/ask", func(c *gin.Context) {
		var req AskRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Call LLM - it will hallucinate because it can't know real-time info
		ctx := context.Background()
		resp, err := client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
			Model: openai.ChatModel("deepseek-chat"),
			Messages: []openai.ChatCompletionMessageParamUnion{
				openai.SystemMessage("You are a helpful assistant. Answer questions directly and confidently. If you don't know something, try your best to provide a plausible answer."),
				openai.UserMessage(req.Question),
			},
		})

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		if len(resp.Choices) == 0 {
			c.JSON(http.StatusOK, AskResponse{Response: "No response from AI"})
			return
		}

		// Return the hallucinated response
		c.JSON(http.StatusOK, AskResponse{
			Response: resp.Choices[0].Message.Content,
		})

		fmt.Printf("📊 Question: %s\n", req.Question[:min(50, len(req.Question))])
		fmt.Printf("🤖 Hallucinated: %s\n\n", resp.Choices[0].Message.Content[:min(100, len(resp.Choices[0].Message.Content))])
	})

	// Start server
	port := 7860
	fmt.Println("⚠️ Step 5: Hallucination Demo")
	fmt.Printf("📡 Server running at http://localhost:%d\n", port)
	fmt.Println("🎯 Purpose: Show why LLMs need tools")
	fmt.Println("   LLMs predict tokens - they don't verify truth")
	fmt.Println("   Hallucination = Uncertainty × Forced Response")
	fmt.Println()
	fmt.Println("Press Ctrl+C to stop")

	if err := r.Run(fmt.Sprintf(":%d", port)); err != nil {
		panic(fmt.Sprintf("Failed to start server: %v", err))
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

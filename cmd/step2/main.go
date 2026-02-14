// Step 2: DeepSeek Integration - AI Chat
// 
// This step demonstrates:
// - Using OpenAI Go SDK with DeepSeek API
// - Making chat completions with LLM
// - Building a real AI chatbot
//
// Setup:
//   export DEEPSEEK_API_KEY=your_key_here
//
// Run: go run ./cmd/step2
// Open: http://localhost:7860

package main

import (
	"context"
	"embed"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

//go:embed templates/*.html
var templatesFS embed.FS

// Conversation stores chat history
type Conversation struct {
	mu       sync.Mutex
	messages []openai.ChatCompletionMessageParamUnion
}

func NewConversation() *Conversation {
	return &Conversation{
		messages: []openai.ChatCompletionMessageParamUnion{
			openai.SystemMessage("You are a helpful, friendly AI assistant. Be concise but thorough in your responses."),
		},
	}
}

func (c *Conversation) AddUserMessage(content string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.messages = append(c.messages, openai.UserMessage(content))
}

func (c *Conversation) AddAssistantMessage(content string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.messages = append(c.messages, openai.AssistantMessage(content))
}

func (c *Conversation) GetMessages() []openai.ChatCompletionMessageParamUnion {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.messages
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

	// Create conversation state
	conversation := NewConversation()

	// Create Gin router
	r := gin.Default()

	// Load templates
	tmpl := template.Must(template.ParseFS(templatesFS, "templates/*.html"))
	r.SetHTMLTemplate(tmpl)

	// Serve index page
	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "chat.html", nil)
	})

	// Chat endpoint - calls DeepSeek API
	r.POST("/chat", func(c *gin.Context) {
		message := c.PostForm("message")
		if message == "" {
			c.String(http.StatusBadRequest, "Message is required")
			return
		}

		// Add user message to conversation
		conversation.AddUserMessage(message)

		// Call DeepSeek API
		ctx := context.Background()
		resp, err := client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
			Model:    openai.ChatModel("deepseek-chat"),
			Messages: conversation.GetMessages(),
		})

		if err != nil {
			// Return error message
			c.Header("Content-Type", "text/html")
			c.String(http.StatusInternalServerError, `
				<div class="message assistant">
					<div class="message-content error">Error: %s</div>
				</div>
			`, template.HTMLEscapeString(err.Error()))
			return
		}

		if len(resp.Choices) == 0 {
			c.Header("Content-Type", "text/html")
			c.String(http.StatusInternalServerError, `
				<div class="message assistant">
					<div class="message-content error">No response from AI</div>
				</div>
			`)
			return
		}

		// Get assistant response
		assistantMessage := resp.Choices[0].Message.Content

		// Add to conversation history
		conversation.AddAssistantMessage(assistantMessage)

		// Return both messages as HTMX fragments
		c.Header("Content-Type", "text/html")
		c.String(http.StatusOK, `
			<div class="message user">
				<div class="message-content">%s</div>
			</div>
			<div class="message assistant">
				<div class="message-content">%s</div>
			</div>
		`, template.HTMLEscapeString(message), template.HTMLEscapeString(assistantMessage))

		// Print usage stats
		fmt.Printf("📊 Tokens used: prompt=%d, completion=%d, total=%d\n",
			resp.Usage.PromptTokens,
			resp.Usage.CompletionTokens,
			resp.Usage.TotalTokens,
		)
	})

	// Clear conversation endpoint
	r.POST("/clear", func(c *gin.Context) {
		conversation = NewConversation()
		c.Redirect(http.StatusSeeOther, "/")
	})

	// Start server
	port := 7860
	fmt.Println("🚀 Step 2: AI Chat with DeepSeek")
	fmt.Printf("📡 Server running at http://localhost:%d\n", port)
	fmt.Println("🔑 Using DeepSeek API (deepseek-chat model)")
	fmt.Println("Press Ctrl+C to stop")
	fmt.Println()

	if err := r.Run(fmt.Sprintf(":%d", port)); err != nil {
		panic(fmt.Sprintf("Failed to start server: %v", err))
	}
}

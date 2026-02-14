// Step 1: Hello Chat - Simple Echo Server
// 
// This step demonstrates:
// - Creating a web server with Gin
// - Serving HTML templates
// - Using HTMX for dynamic updates
// - Echo back user messages
//
// Run: go run ./cmd/step1
// Open: http://localhost:7860

package main

import (
	"embed"
	"fmt"
	"html/template"
	"net/http"

	"github.com/gin-gonic/gin"
)

//go:embed templates/*.html
var templatesFS embed.FS

func main() {
	// Create Gin router
	r := gin.Default()
	
	// Load templates from embedded FS
	tmpl := template.Must(template.ParseFS(templatesFS, "templates/*.html"))
	r.SetHTMLTemplate(tmpl)
	
	// Serve index page
	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "chat.html", nil)
	})
	
	// Echo endpoint - returns user message
	r.POST("/chat", func(c *gin.Context) {
		message := c.PostForm("message")
		
		// Return both user message and echo response as HTMX fragments
		c.Header("Content-Type", "text/html")
		c.String(http.StatusOK, `
			<div class="message user">
				<div class="message-content">%s</div>
			</div>
			<div class="message assistant">
				<div class="message-content">Echo: %s</div>
			</div>
		`, template.HTMLEscapeString(message), template.HTMLEscapeString(message))
	})
	
	// Start server
	port := 7860
	fmt.Printf("🚀 Server running at http://localhost:%d\n", port)
	fmt.Println("📝 This is Step 1: Hello Chat - Simple Echo Server")
	fmt.Println("Press Ctrl+C to stop")
	
	if err := r.Run(fmt.Sprintf(":%d", port)); err != nil {
		panic(fmt.Sprintf("Failed to start server: %v", err))
	}
}

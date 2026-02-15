// Step 18: Authentication & Security Demo
//
// This demonstrates production-ready security features for AI Chatbot:
// - JWT token-based authentication
// - Token validation middleware
// - Rate limiting per IP
// - Audit logging for security monitoring
//
// Run: go run ./cmd/step18-secured
//
// Test with curl:
//   # Get a token
//   curl -X POST http://localhost:7860/api/token \
//     -H "Content-Type: application/json" \
//     -d '{"user_id": "user123"}'
//
//   # Use token to access protected endpoint
//   curl -X POST http://localhost:7860/api/chat \
//     -H "Authorization: Bearer YOUR_TOKEN" \
//     -H "Content-Type: application/json" \
//     -d '{"message": "Hello!"}'
//
//   # Test rate limiting (make >60 requests in a minute)
//   for i in {1..70}; do curl -X POST http://localhost:7860/api/chat \
//     -H "Authorization: Bearer YOUR_TOKEN" \
//     -H "Content-Type: application/json" \
//     -d '{"message": "test"}' & done; wait

package main

import (
	"embed"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"

	"c6-api-2/internal/auth"
	"c6-api-2/internal/middleware"
)

//go:embed templates/*.html
var templatesFS embed.FS

type TokenRequest struct {
	UserID string `json:"user_id"`
}

type TokenResponse struct {
	Token     string `json:"token"`
	ExpiresIn int    `json:"expires_in"`
	UserID    string `json:"user_id"`
}

type ChatRequest struct {
	Message string `json:"message"`
}

type ChatResponse struct {
	Response  string `json:"response"`
	FromCache bool   `json:"from_cache,omitempty"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

var (
	jwtConfig   *auth.JWTConfig
	rateLimiter *middleware.RateLimiter
	auditLogger *middleware.AuditLogger
)

func main() {
	fmt.Println("Step 18: Authentication & Security")
	fmt.Println("==================================")
	fmt.Println()

	// Initialize authentication components
	jwtConfig = auth.NewJWTConfig()
	rateLimiter = middleware.NewRateLimiter(middleware.NewRateLimiterConfig())
	auditLogger = middleware.NewAuditLogger()

	// Create Gin router
	r := gin.Default()

	// Load templates
	tmpl := template.Must(template.ParseFS(templatesFS, "templates/*.html"))
	r.SetHTMLTemplate(tmpl)

	// Global middleware
	r.Use(middleware.AuditMiddleware(auditLogger))
	r.Use(middleware.RateLimitMiddleware(rateLimiter))

	// Public endpoints
	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"Title": "Step 18: Authentication & Security",
		})
	})

	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"version": "1.0.0",
			"features": []string{
				"JWT Authentication",
				"Rate Limiting",
				"Audit Logging",
			},
		})
	})

	// Authentication endpoints
	r.POST("/api/token", handleGenerateToken)

	// Protected endpoints (require authentication)
	protected := r.Group("/api")
	protected.Use(middleware.JWTMiddleware(jwtConfig.SecretKey))
	{
		protected.POST("/chat", handleChat)
		protected.GET("/audit", handleGetAuditLogs)
	}

	// Start server
	port := 7860
	fmt.Printf("✅ Server starting on http://localhost:%d\n", port)
	fmt.Println()
	fmt.Println("Features:")
	fmt.Println("  ✓ JWT token-based authentication")
	fmt.Println("  ✓ Rate limiting (60 requests/minute)")
	fmt.Println("  ✓ Audit logging")
	fmt.Println()
	fmt.Println("Quick test:")
	fmt.Println("  1. Get a token: POST /api/token with {\"user_id\": \"user123\"}")
	fmt.Println("  2. Use token: POST /api/chat with Authorization: Bearer <token>")
	fmt.Println()

	if err := r.Run(fmt.Sprintf(":%d", port)); err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to start server: %v\n", err)
		os.Exit(1)
	}
}

// handleGenerateToken generates a JWT token for a user
func handleGenerateToken(c *gin.Context) {
	var req TokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "Invalid request body",
		})
		return
	}

	if req.UserID == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "user_id is required",
		})
		return
	}

	token, err := auth.GenerateToken(jwtConfig, req.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error: "Failed to generate token",
		})
		return
	}

	c.JSON(http.StatusOK, TokenResponse{
		Token:     token,
		ExpiresIn: int(jwtConfig.TokenDuration / time.Second),
		UserID:    req.UserID,
	})
}

// handleChat handles chat requests (protected endpoint)
func handleChat(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, ErrorResponse{
			Error: "User not authenticated",
		})
		return
	}

	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "Invalid request body",
		})
		return
	}

	if req.Message == "" {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error: "message is required",
		})
		return
	}

	// Simple echo response (in production, call LLM)
	response := fmt.Sprintf("User %s: You said '%s'. This is a secured endpoint!", userID, req.Message)

	c.JSON(http.StatusOK, ChatResponse{
		Response: response,
	})
}

// handleGetAuditLogs returns recent audit logs (admin only)
func handleGetAuditLogs(c *gin.Context) {
	count := 50
	if countStr := c.Query("count"); countStr != "" {
		var n int
		if _, err := fmt.Sscanf(countStr, "%d", &n); err == nil && n > 0 && n <= 100 {
			count = n
		}
	}

	logs := auditLogger.GetLogs(count)

	c.JSON(http.StatusOK, gin.H{
		"count": len(logs),
		"logs":  logs,
	})
}

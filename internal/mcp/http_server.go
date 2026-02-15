// Package mcp provides HTTP server wrapper for MCP servers
//
// DEPRECATED: This file contains legacy code for Step 15 (SSE transport).
// It was never fully implemented and is kept for reference only.
// Use streamable_http.go (Step 16) for modern MCP over HTTP.
//
// Legacy SSE approach (deprecated March 2025):
//   - Required two endpoints: /sse and /messages
//   - Used long-lived connections
//
// Modern approach (Step 16):
//   - Single /mcp endpoint
//   - Standard HTTP POST requests
//   - See cmd/step16-mcp-http/ for working implementation
package mcp

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// MCPServerWrapper wraps an MCP server executable with HTTP endpoints
type MCPServerWrapper struct {
	command string
	args    []string
	port    string
	router  *gin.Engine
}

// NewMCPServerWrapper creates a wrapper for an MCP server executable
func NewMCPServerWrapper(command string, args []string, port string) *MCPServerWrapper {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())

	return &MCPServerWrapper{
		command: command,
		args:    args,
		port:    port,
		router:  router,
	}
}

// Run starts the HTTP server wrapper
func (w *MCPServerWrapper) Run(ctx context.Context) error {
	w.setupRoutes()

	srv := &http.Server{
		Addr:    ":" + w.port,
		Handler: w.router,
	}

	// Shutdown gracefully when context is cancelled
	go func() {
		<-ctx.Done()
		srv.Shutdown(context.Background())
	}()

	return srv.ListenAndServe()
}

// setupRoutes configures the HTTP endpoints
func (w *MCPServerWrapper) setupRoutes() {
	// Health check
	w.router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"command": w.command,
			"port":    w.port,
		})
	})

	// TODO: Implement SSE and message endpoints
	// For now, this is a placeholder showing the structure
	w.router.GET("/sse", func(c *gin.Context) {
		c.String(http.StatusNotImplemented, "SSE transport not yet implemented")
	})

	w.router.POST("/messages", func(c *gin.Context) {
		c.String(http.StatusNotImplemented, "Message endpoint not yet implemented")
	})
}

// generateSessionID creates a unique session identifier
func generateSessionID() string {
	return fmt.Sprintf("session-%d", time.Now().UnixNano())
}

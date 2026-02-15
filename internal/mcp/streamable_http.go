// Package mcp provides streamable HTTP transport for MCP (Model Context Protocol)
// following the 2025-11-05 specification.
//
// This is the modern replacement for legacy SSE transport, offering:
// - Single endpoint (/mcp) instead of two (/sse + /messages)
// - Standard HTTP request/response with optional streaming
// - Easier authentication (Auth headers on every request)
// - Better compatibility with CDNs and proxies
package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

// StreamableHTTPTransport implements MCP transport over streamable HTTP
// This follows the MCP 2025-11-05 specification
type StreamableHTTPTransport struct {
	endpoint  string
	client    *http.Client
	sessionID string
	mu        sync.RWMutex
}

// NewStreamableHTTPTransport creates a new streamable HTTP transport
// endpoint should be the base URL (e.g., "http://localhost:8080/mcp")
func NewStreamableHTTPTransport(endpoint string) *StreamableHTTPTransport {
	return &StreamableHTTPTransport{
		endpoint: endpoint,
		client:   &http.Client{Timeout: 60 * time.Second},
	}
}

// NewStreamableHTTPTransportWithClient creates a transport with custom HTTP client
func NewStreamableHTTPTransportWithClient(endpoint string, client *http.Client) *StreamableHTTPTransport {
	return &StreamableHTTPTransport{
		endpoint: endpoint,
		client:   client,
	}
}

// SetSessionID sets the session ID for the transport
func (t *StreamableHTTPTransport) SetSessionID(sessionID string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.sessionID = sessionID
}

// Send sends a JSON-RPC message to the server and returns the response
// This is the primary method for streamable HTTP transport
func (t *StreamableHTTPTransport) Send(ctx context.Context, msg json.RawMessage) (json.RawMessage, error) {
	t.mu.RLock()
	sessionID := t.sessionID
	t.mu.RUnlock()

	// Create request
	req, err := http.NewRequestWithContext(ctx, "POST", t.endpoint, bytes.NewReader(msg))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")

	// Add session ID if available
	if sessionID != "" {
		req.Header.Set("Mcp-Session-Id", sessionID)
	}

	// Send request
	resp, err := t.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// Handle response based on content type
	contentType := resp.Header.Get("Content-Type")

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("server returned status %d: %s", resp.StatusCode, string(body))
	}

	// Check for session ID in response (for initialization)
	if newSessionID := resp.Header.Get("Mcp-Session-Id"); newSessionID != "" {
		t.SetSessionID(newSessionID)
	}

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// If it's an SSE stream, we need to handle it differently
	if isStreamableContent(contentType) && bytes.Contains(body, []byte("data:")) {
		return t.parseStreamResponse(body)
	}

	return body, nil
}

// SendStream sends a message and returns a channel for streaming responses
func (t *StreamableHTTPTransport) SendStream(ctx context.Context, msg json.RawMessage) (<-chan json.RawMessage, error) {
	t.mu.RLock()
	sessionID := t.sessionID
	t.mu.RUnlock()

	// Create request with streaming accept header
	req, err := http.NewRequestWithContext(ctx, "POST", t.endpoint, bytes.NewReader(msg))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")

	if sessionID != "" {
		req.Header.Set("Mcp-Session-Id", sessionID)
	}

	resp, err := t.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("server returned status %d", resp.StatusCode)
	}

	// Update session ID if provided
	if newSessionID := resp.Header.Get("Mcp-Session-Id"); newSessionID != "" {
		t.SetSessionID(newSessionID)
	}

	// Create channel for streaming responses
	responseChan := make(chan json.RawMessage)

	// Start goroutine to read stream
	go func() {
		defer close(responseChan)
		defer resp.Body.Close()

		decoder := json.NewDecoder(resp.Body)
		for {
			select {
			case <-ctx.Done():
				return
			default:
			}

			var msg json.RawMessage
			if err := decoder.Decode(&msg); err != nil {
				if err != io.EOF {
					// Log error or handle it
				}
				return
			}

			select {
			case responseChan <- msg:
			case <-ctx.Done():
				return
			}
		}
	}()

	return responseChan, nil
}

// parseStreamResponse parses an SSE-style stream response
func (t *StreamableHTTPTransport) parseStreamResponse(body []byte) (json.RawMessage, error) {
	// Simple parsing: look for data: lines
	lines := bytes.Split(body, []byte("\n"))
	for _, line := range lines {
		if bytes.HasPrefix(line, []byte("data: ")) {
			data := bytes.TrimPrefix(line, []byte("data: "))
			return data, nil
		}
	}
	return body, nil
}

// isStreamableContent checks if content type indicates streaming
func isStreamableContent(contentType string) bool {
	return contentType == "text/event-stream" ||
		contentType == "application/x-ndjson" ||
		contentType == "application/stream+json"
}

// Close implements io.Closer
func (t *StreamableHTTPTransport) Close() error {
	return nil
}

// StreamableHTTPServer provides an HTTP server for MCP with streamable HTTP transport
type StreamableHTTPServer struct {
	handler    func(ctx context.Context, msg json.RawMessage) (json.RawMessage, error)
	sessions   map[string]*Session
	sessionMux sync.RWMutex
}

// Session represents an MCP session
type Session struct {
	ID        string
	CreatedAt time.Time
	LastUsed  time.Time
}

// NewStreamableHTTPServer creates a new streamable HTTP server
func NewStreamableHTTPServer(handler func(ctx context.Context, msg json.RawMessage) (json.RawMessage, error)) *StreamableHTTPServer {
	return &StreamableHTTPServer{
		handler:  handler,
		sessions: make(map[string]*Session),
	}
}

// ServeHTTP implements http.Handler
func (s *StreamableHTTPServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Read request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Get or create session ID
	sessionID := r.Header.Get("Mcp-Session-Id")
	if sessionID == "" {
		sessionID = generateSessionID()
		s.sessions[sessionID] = &Session{
			ID:        sessionID,
			CreatedAt: time.Now(),
			LastUsed:  time.Now(),
		}
	}

	// Process the message
	ctx := r.Context()
	response, err := s.handler(ctx, body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Set response headers
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Mcp-Session-Id", sessionID)

	w.WriteHeader(http.StatusOK)
	w.Write(response)
}

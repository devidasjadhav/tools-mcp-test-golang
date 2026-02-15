// Package mcp provides MCP (Model Context Protocol) utilities
// including SSE transport for remote server connections
package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// SSETransport implements MCP transport over Server-Sent Events
// This allows MCP servers to run as HTTP services rather than stdio subprocesses
type SSETransport struct {
	endpoint string
	client   *http.Client
}

// NewSSETransport creates a new SSE transport connecting to the given endpoint
// The endpoint should be the base URL (e.g., "http://localhost:8081")
func NewSSETransport(endpoint string) *SSETransport {
	return &SSETransport{
		endpoint: strings.TrimRight(endpoint, "/"),
		client:   &http.Client{Timeout: 30 * time.Second},
	}
}

// Connect establishes a connection to the MCP server via SSE
// Implements mcp.Transport interface
func (t *SSETransport) Connect(ctx context.Context) (mcp.Connection, error) {
	// Connect to SSE endpoint
	sseURL := t.endpoint + "/sse"
	req, err := http.NewRequestWithContext(ctx, "GET", sseURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create SSE request: %w", err)
	}

	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("Cache-Control", "no-cache")

	resp, err := t.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to SSE endpoint: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("SSE endpoint returned status %d", resp.StatusCode)
	}

	conn := &SSEConnection{
		transport: t,
		reader:    resp.Body,
		eventChan: make(chan []byte, 100),
		closeChan: make(chan struct{}),
	}

	// Start goroutine to read SSE events
	go conn.readEvents()

	return conn, nil
}

// SSEConnection represents an active SSE connection
type SSEConnection struct {
	transport *SSETransport
	reader    io.ReadCloser
	eventChan chan []byte
	closeChan chan struct{}
	mu        sync.Mutex
	closed    bool
}

// readEvents continuously reads the SSE stream and forwards events to eventChan
func (c *SSEConnection) readEvents() {
	defer c.reader.Close()
	defer close(c.eventChan)

	scanner := bufio.NewScanner(c.reader)
	var currentData []byte

	for scanner.Scan() {
		select {
		case <-c.closeChan:
			return
		default:
		}

		line := scanner.Text()

		// Empty line marks end of event
		if line == "" {
			if len(currentData) > 0 {
				select {
				case c.eventChan <- currentData:
				case <-c.closeChan:
					return
				}
				currentData = nil
			}
			continue
		}

		// Parse SSE field
		if strings.HasPrefix(line, "data: ") {
			data := strings.TrimPrefix(line, "data: ")
			currentData = append(currentData, []byte(data)...)
		}
	}
}

// Read returns the next message from the server
// Implements mcp.Connection interface
func (c *SSEConnection) Read(ctx context.Context) (jsonrpc.Message, error) {
	select {
	case msg, ok := <-c.eventChan:
		if !ok {
			return nil, fmt.Errorf("event channel closed")
		}

		// Parse as JSON-RPC message
		message, err := jsonrpc.DecodeMessage(msg)
		if err != nil {
			return nil, fmt.Errorf("failed to decode message: %w", err)
		}
		return message, nil

	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// Write sends a message to the server
// Implements mcp.Connection interface
func (c *SSEConnection) Write(ctx context.Context, msg jsonrpc.Message) error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return fmt.Errorf("connection closed")
	}
	c.mu.Unlock()

	// Marshal message
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	// POST to /messages endpoint
	url := c.transport.endpoint + "/messages"

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.transport.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("server returned status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}

// Close terminates the connection
// Implements mcp.Connection interface
func (c *SSEConnection) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return nil
	}

	c.closed = true
	close(c.closeChan)
	return c.reader.Close()
}

// SessionID returns the session identifier
// Implements mcp.Connection interface
func (c *SSEConnection) SessionID() string {
	// Generate a simple session ID based on the transport endpoint
	// In production, this should be a unique UUID
	return fmt.Sprintf("sse-%p", c)
}

// Ensure interfaces are implemented
var _ mcp.Transport = (*SSETransport)(nil)
var _ mcp.Connection = (*SSEConnection)(nil)

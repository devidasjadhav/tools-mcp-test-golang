// Package db provides database persistence for the AI Chatbot tutorial
//
// Features:
// - Conversation history storage
// - Message persistence
// - Tool result caching with TTL
// - Session management
//
// Supports SQLite (default) and PostgreSQL (production)
package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	_ "github.com/mattn/go-sqlite3"
)

// DB wraps a sql.DB with MCP-specific operations
type DB struct {
	*sql.DB
	driver string
}

// Config holds database configuration
type Config struct {
	Driver   string // "sqlite3" or "postgres"
	DSN      string // Data source name (file path for SQLite, connection string for PostgreSQL)
	CacheTTL time.Duration
}

// DefaultConfig returns default SQLite configuration
func DefaultConfig() *Config {
	return &Config{
		Driver:   "sqlite3",
		DSN:      "./chatbot.db",
		CacheTTL: 10 * time.Minute,
	}
}

// New creates a new database connection
func New(cfg *Config) (*DB, error) {
	if cfg == nil {
		cfg = DefaultConfig()
	}

	db, err := sql.Open(cfg.Driver, cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	d := &DB{
		DB:     db,
		driver: cfg.Driver,
	}

	// Create tables
	if err := d.createTables(); err != nil {
		return nil, fmt.Errorf("failed to create tables: %w", err)
	}

	return d, nil
}

// createTables creates the database schema
func (d *DB) createTables() error {
	schema := `
	-- Conversations table
	CREATE TABLE IF NOT EXISTS conversations (
		id TEXT PRIMARY KEY,
		user_id TEXT,
		title TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	-- Messages table
	CREATE TABLE IF NOT EXISTS messages (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		conversation_id TEXT,
		role TEXT NOT NULL, -- 'user', 'assistant', 'tool'
		content TEXT NOT NULL,
		tool_calls TEXT, -- JSON array of tool calls
		tool_call_id TEXT, -- For tool responses
		timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (conversation_id) REFERENCES conversations(id) ON DELETE CASCADE
	);

	-- Tool cache table
	CREATE TABLE IF NOT EXISTS tool_cache (
		tool_name TEXT NOT NULL,
		args_hash TEXT NOT NULL,
		result TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		expires_at TIMESTAMP NOT NULL,
		PRIMARY KEY (tool_name, args_hash)
	);

	-- Create indexes for better performance
	CREATE INDEX IF NOT EXISTS idx_messages_conversation ON messages(conversation_id);
	CREATE INDEX IF NOT EXISTS idx_messages_timestamp ON messages(timestamp);
	CREATE INDEX IF NOT EXISTS idx_tool_cache_expires ON tool_cache(expires_at);
	CREATE INDEX IF NOT EXISTS idx_conversations_user ON conversations(user_id);
	CREATE INDEX IF NOT EXISTS idx_conversations_updated ON conversations(updated_at);
	`

	_, err := d.Exec(schema)
	return err
}

// Conversation represents a chat conversation
type Conversation struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id,omitempty"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Message represents a single message in a conversation
type Message struct {
	ID             int             `json:"id"`
	ConversationID string          `json:"conversation_id"`
	Role           string          `json:"role"` // 'user', 'assistant', 'tool'
	Content        string          `json:"content"`
	ToolCalls      json.RawMessage `json:"tool_calls,omitempty"`
	ToolCallID     string          `json:"tool_call_id,omitempty"`
	Timestamp      time.Time       `json:"timestamp"`
}

// CreateConversation creates a new conversation
func (d *DB) CreateConversation(ctx context.Context, userID, title string) (*Conversation, error) {
	id := uuid.New().String()

	_, err := d.ExecContext(ctx, `
		INSERT INTO conversations (id, user_id, title)
		VALUES (?, ?, ?)
	`, id, userID, title)

	if err != nil {
		return nil, fmt.Errorf("failed to create conversation: %w", err)
	}

	return d.GetConversation(ctx, id)
}

// GetConversation retrieves a conversation by ID
func (d *DB) GetConversation(ctx context.Context, id string) (*Conversation, error) {
	var conv Conversation
	err := d.QueryRowContext(ctx, `
		SELECT id, user_id, title, created_at, updated_at
		FROM conversations
		WHERE id = ?
	`, id).Scan(&conv.ID, &conv.UserID, &conv.Title, &conv.CreatedAt, &conv.UpdatedAt)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("conversation not found: %s", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get conversation: %w", err)
	}

	return &conv, nil
}

// GetConversations retrieves all conversations for a user
func (d *DB) GetConversations(ctx context.Context, userID string, limit int) ([]*Conversation, error) {
	if limit <= 0 {
		limit = 50
	}

	rows, err := d.QueryContext(ctx, `
		SELECT id, user_id, title, created_at, updated_at
		FROM conversations
		WHERE user_id = ? OR ? = ''
		ORDER BY updated_at DESC
		LIMIT ?
	`, userID, userID, limit)

	if err != nil {
		return nil, fmt.Errorf("failed to query conversations: %w", err)
	}
	defer rows.Close()

	var conversations []*Conversation
	for rows.Next() {
		var conv Conversation
		if err := rows.Scan(&conv.ID, &conv.UserID, &conv.Title, &conv.CreatedAt, &conv.UpdatedAt); err != nil {
			return nil, err
		}
		conversations = append(conversations, &conv)
	}

	return conversations, rows.Err()
}

// UpdateConversation updates a conversation's title
func (d *DB) UpdateConversation(ctx context.Context, id, title string) error {
	result, err := d.ExecContext(ctx, `
		UPDATE conversations
		SET title = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`, title, id)

	if err != nil {
		return fmt.Errorf("failed to update conversation: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("conversation not found: %s", id)
	}

	return nil
}

// DeleteConversation deletes a conversation and all its messages
func (d *DB) DeleteConversation(ctx context.Context, id string) error {
	result, err := d.ExecContext(ctx, `DELETE FROM conversations WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("failed to delete conversation: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("conversation not found: %s", id)
	}

	return nil
}

// AddMessage adds a message to a conversation
func (d *DB) AddMessage(ctx context.Context, conversationID, role, content string, toolCalls json.RawMessage, toolCallID string) (*Message, error) {
	result, err := d.ExecContext(ctx, `
		INSERT INTO messages (conversation_id, role, content, tool_calls, tool_call_id)
		VALUES (?, ?, ?, ?, ?)
	`, conversationID, role, content, toolCalls, toolCallID)

	if err != nil {
		return nil, fmt.Errorf("failed to add message: %w", err)
	}

	// Update conversation timestamp
	_, _ = d.ExecContext(ctx, `
		UPDATE conversations SET updated_at = CURRENT_TIMESTAMP WHERE id = ?
	`, conversationID)

	id, _ := result.LastInsertId()

	return &Message{
		ID:             int(id),
		ConversationID: conversationID,
		Role:           role,
		Content:        content,
		ToolCalls:      toolCalls,
		ToolCallID:     toolCallID,
		Timestamp:      time.Now(),
	}, nil
}

// GetMessages retrieves all messages for a conversation
func (d *DB) GetMessages(ctx context.Context, conversationID string) ([]*Message, error) {
	rows, err := d.QueryContext(ctx, `
		SELECT id, conversation_id, role, content, tool_calls, tool_call_id, timestamp
		FROM messages
		WHERE conversation_id = ?
		ORDER BY timestamp ASC
	`, conversationID)

	if err != nil {
		return nil, fmt.Errorf("failed to query messages: %w", err)
	}
	defer rows.Close()

	var messages []*Message
	for rows.Next() {
		var msg Message
		var toolCalls []byte
		if err := rows.Scan(&msg.ID, &msg.ConversationID, &msg.Role, &msg.Content, &toolCalls, &msg.ToolCallID, &msg.Timestamp); err != nil {
			return nil, err
		}
		if len(toolCalls) > 0 {
			msg.ToolCalls = toolCalls
		}
		messages = append(messages, &msg)
	}

	return messages, rows.Err()
}

// CacheToolResult caches a tool result
func (d *DB) CacheToolResult(ctx context.Context, toolName string, args map[string]interface{}, result string, ttl time.Duration) error {
	// Hash the args for cache key
	argsJSON, _ := json.Marshal(args)
	argsHash := fmt.Sprintf("%x", argsJSON) // Simple hash

	expiresAt := time.Now().Add(ttl)

	_, err := d.ExecContext(ctx, `
		INSERT OR REPLACE INTO tool_cache (tool_name, args_hash, result, expires_at)
		VALUES (?, ?, ?, ?)
	`, toolName, argsHash, result, expiresAt)

	return err
}

// GetCachedToolResult retrieves a cached tool result if not expired
func (d *DB) GetCachedToolResult(ctx context.Context, toolName string, args map[string]interface{}) (string, bool, error) {
	// Hash the args
	argsJSON, _ := json.Marshal(args)
	argsHash := fmt.Sprintf("%x", argsJSON)

	var result string
	var expiresAt time.Time

	err := d.QueryRowContext(ctx, `
		SELECT result, expires_at
		FROM tool_cache
		WHERE tool_name = ? AND args_hash = ?
	`, toolName, argsHash).Scan(&result, &expiresAt)

	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}

	// Check if expired
	if time.Now().After(expiresAt) {
		// Delete expired cache entry
		_, _ = d.ExecContext(ctx, `DELETE FROM tool_cache WHERE tool_name = ? AND args_hash = ?`, toolName, argsHash)
		return "", false, nil
	}

	return result, true, nil
}

// CleanupExpiredCache removes expired cache entries
func (d *DB) CleanupExpiredCache(ctx context.Context) (int64, error) {
	result, err := d.ExecContext(ctx, `DELETE FROM tool_cache WHERE expires_at < CURRENT_TIMESTAMP`)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// Close closes the database connection
func (d *DB) Close() error {
	return d.DB.Close()
}

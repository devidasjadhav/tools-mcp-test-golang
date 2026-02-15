// Step 17: Database Persistence Example
//
// This demonstrates the database layer for the AI Chatbot tutorial.
// It shows how to:
// - Create and manage conversations
// - Persist messages
// - Cache tool results
// - Query conversation history
//
// Run: go run ./cmd/step17-db-example

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"c6-api-2/internal/db"
)

func main() {
	fmt.Println("Step 17: Database Persistence Example")
	fmt.Println("======================================")
	fmt.Println()

	// Initialize database
	fmt.Println("📦 Initializing SQLite database...")
	cfg := &db.Config{
		Driver:   "sqlite3",
		DSN:      "./step17-example.db",
		CacheTTL: 10 * time.Minute,
	}

	database, err := db.New(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to initialize database: %v\n", err)
		os.Exit(1)
	}
	defer database.Close()
	fmt.Println("✅ Database initialized")
	fmt.Println()

	ctx := context.Background()

	// Example 1: Create a conversation
	fmt.Println("📝 Example 1: Creating a conversation")
	conv, err := database.CreateConversation(ctx, "user-123", "Weather Chat")
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to create conversation: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✅ Created conversation: %s\n", conv.ID)
	fmt.Printf("   Title: %s\n", conv.Title)
	fmt.Printf("   Created: %s\n", conv.CreatedAt.Format("2006-01-02 15:04:05"))
	fmt.Println()

	// Example 2: Add messages
	fmt.Println("💬 Example 2: Adding messages")

	// User message
	msg1, err := database.AddMessage(ctx, conv.ID, "user", "What's the weather in Tokyo?", nil, "")
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to add message: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✅ Added user message (ID: %d)\n", msg1.ID)

	// Assistant message
	msg2, err := database.AddMessage(ctx, conv.ID, "assistant", "I'll check the weather in Tokyo for you.", nil, "")
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to add message: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✅ Added assistant message (ID: %d)\n", msg2.ID)

	// Tool call message
	toolCalls, _ := json.Marshal([]map[string]interface{}{
		{
			"id":       "call-123",
			"type":     "function",
			"function": map[string]string{"name": "get_weather", "arguments": `{"city": "Tokyo"}`},
		},
	})
	msg3, err := database.AddMessage(ctx, conv.ID, "assistant", "", toolCalls, "")
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to add tool call message: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✅ Added tool call message (ID: %d)\n", msg3.ID)

	// Tool result message
	msg4, err := database.AddMessage(ctx, conv.ID, "tool", "Weather in Tokyo, Japan: 15°C, Clear sky, 60% humidity, 5.2 km/h wind", nil, "call-123")
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to add tool result: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✅ Added tool result message (ID: %d)\n", msg4.ID)
	fmt.Println()

	// Example 3: Retrieve conversation
	fmt.Println("📚 Example 3: Retrieving conversation history")
	messages, err := database.GetMessages(ctx, conv.ID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to get messages: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✅ Retrieved %d messages:\n", len(messages))
	for i, msg := range messages {
		fmt.Printf("   %d. [%s] %s\n", i+1, msg.Role, truncate(msg.Content, 50))
	}
	fmt.Println()

	// Example 4: Tool result caching
	fmt.Println("💾 Example 4: Tool result caching")

	// Cache a tool result
	toolArgs := map[string]interface{}{"city": "London"}
	toolResult := "Weather in London, United Kingdom: 12°C, Rainy, 80% humidity, 10.3 km/h wind"

	err = database.CacheToolResult(ctx, "get_weather", toolArgs, toolResult, 10*time.Minute)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to cache result: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("✅ Cached weather result for London")

	// Retrieve cached result
	cached, found, err := database.GetCachedToolResult(ctx, "get_weather", toolArgs)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to get cached result: %v\n", err)
		os.Exit(1)
	}

	if found {
		fmt.Printf("✅ Found cached result: %s\n", truncate(cached, 60))
	} else {
		fmt.Println("⚠️  Cached result not found (may have expired)")
	}
	fmt.Println()

	// Example 5: List all conversations
	fmt.Println("📋 Example 5: Listing conversations")
	conversations, err := database.GetConversations(ctx, "user-123", 10)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to list conversations: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✅ Found %d conversation(s):\n", len(conversations))
	for _, c := range conversations {
		fmt.Printf("   - %s: %s (updated: %s)\n", c.ID[:8], c.Title, c.UpdatedAt.Format("15:04:05"))
	}
	fmt.Println()

	// Example 6: Update conversation
	fmt.Println("✏️  Example 6: Updating conversation title")
	err = database.UpdateConversation(ctx, conv.ID, "Weather Chat - Tokyo")
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to update conversation: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("✅ Updated conversation title")
	fmt.Println()

	// Example 7: Cleanup expired cache
	fmt.Println("🧹 Example 7: Cleaning up expired cache")
	deleted, err := database.CleanupExpiredCache(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Failed to cleanup cache: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✅ Cleaned up %d expired cache entries\n", deleted)
	fmt.Println()

	// Summary
	fmt.Println("======================================")
	fmt.Println("✅ All examples completed successfully!")
	fmt.Println()
	fmt.Println("Database file created: ./step17-example.db")
	fmt.Println()
	fmt.Println("Features demonstrated:")
	fmt.Println("  ✓ Conversation creation and management")
	fmt.Println("  ✓ Message persistence (user, assistant, tool)")
	fmt.Println("  ✓ Tool result caching with TTL")
	fmt.Println("  ✓ Conversation history retrieval")
	fmt.Println("  ✓ SQLite database with proper schema")
	fmt.Println()
	fmt.Println("Next: Use this database layer in your MCP client!")
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

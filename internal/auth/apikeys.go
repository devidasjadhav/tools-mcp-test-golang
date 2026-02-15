// Package auth provides API key-based authentication for the AI Chatbot tutorial
//
// This is a simplified approach suitable for the tutorial:
// - API key management
// - Request validation middleware
// - Rate limiting per key
// - Audit logging
//
// Note: For production use, consider:
// - OAuth2 / OpenID Connect
// - JWT with proper key management
// - Refresh token rotation
// - Key revocation support
package auth

import (
	"fmt"
	"sync"
	"time"
)

// APIKey represents an API key with permissions
type APIKey struct {
	Key         string
	UserID      string
	RateLimit   int      // requests per minute
	Permissions []string // allowed tools/methods
	IsActive    bool
	CreatedAt   string
	ExpiresAt   string
}

// APIKeyStore manages API keys
type APIKeyStore struct {
	mu   sync.RWMutex
	keys map[string]*APIKey // key -> APIKey
}

// NewAPIKeyStore creates a new API key store
func NewAPIKeyStore() *APIKeyStore {
	return &APIKeyStore{
		keys: make(map[string]*APIKey),
	}
}

// AddKey adds a new API key to the store
func (s *APIKeyStore) AddKey(key, userID string, rateLimit int, permissions []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	apiKey := &APIKey{
		Key:         key,
		UserID:      userID,
		RateLimit:   rateLimit,
		Permissions: permissions,
		IsActive:    true,
		CreatedAt:   fmt.Sprintf("%d", time.Now().Unix()),
	}

	s.keys[key] = apiKey
	return nil
}

// Validate checks if an API key is valid and returns the API key details
func (s *APIKeyStore) Validate(key string) (*APIKey, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	apiKey, exists := s.keys[key]
	if !exists || !apiKey.IsActive {
		return nil, fmt.Errorf("invalid API key")
	}

	return apiKey, nil
}

// CheckRateLimit checks if a request should be allowed based on rate limit
func (s *APIKeyStore) CheckRateLimit(key string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	apiKey, exists := s.keys[key]
	if !exists {
		return false
	}

	// In a full implementation, you'd check if this key has exceeded its rate limit
	// For simplicity, we'll return true here
	return apiKey.IsActive
}

// GetKeys returns all active API keys
func (s *APIKeyStore) GetKeys() []*APIKey {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var keys []*APIKey
	for _, apiKey := range s.keys {
		if apiKey.IsActive {
			keys = append(keys, apiKey)
		}
	}

	return keys
}

// RevokeKey deactivates an API key
func (s *APIKeyStore) RevokeKey(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	apiKey, exists := s.keys[key]
	if !exists {
		return fmt.Errorf("API key not found: %s", key)
	}

	apiKey.IsActive = false
	return nil
}

// GetUserKeys returns all keys for a specific user
func (s *APIKeyStore) GetUserKeys(userID string) []*APIKey {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var userKeys []*APIKey
	for _, apiKey := range s.keys {
		if apiKey.IsActive && apiKey.UserID == userID {
			userKeys = append(userKeys, apiKey)
		}
	}

	return userKeys
}

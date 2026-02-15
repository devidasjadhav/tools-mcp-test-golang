// Package middleware provides authentication middleware for Gin
//
// Includes:
// - JWT token validation
// - API key authentication
// - Rate limiting
// - Audit logging
package middleware

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"c6-api-2/internal/auth"
	"github.com/gin-gonic/gin"
)

// RateLimiterConfig holds rate limiting configuration
type RateLimiterConfig struct {
	RequestsPerMinute int
	WindowDuration    time.Duration
}

// NewRateLimiterConfig creates default rate limiter
func NewRateLimiterConfig() *RateLimiterConfig {
	return &RateLimiterConfig{
		RequestsPerMinute: 60,
		WindowDuration:    time.Minute,
	}
}

// rateLimiter holds rate limiter state
type rateLimiter struct {
	mu              sync.Mutex
	requests        map[string]*requestInfo
	cleanupInterval time.Ticker
}

type requestInfo struct {
	count   int
	resetAt time.Time
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(cfg *RateLimiterConfig) *rateLimiter {
	limiter := &rateLimiter{
		requests: make(map[string]*requestInfo),
	}

	limiter.cleanupInterval = time.NewTicker(cfg.WindowDuration)

	go limiter.cleanup()

	return limiter
}

// Allow checks if request is allowed
func (l *rateLimiter) Allow(ip, identifier string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	info, exists := l.requests[ip]

	if !exists {
		l.requests[ip] = &requestInfo{
			count:   1,
			resetAt: now,
		}
		return true
	}

	// Check if window has expired
	if now.Sub(info.resetAt) > l.cleanupInterval.C {
		l.requests[ip] = &requestInfo{
			count:   1,
			resetAt: now,
		}
		return true
	}

	// Check if under limit
	if info.count >= limiter.requestsPerMinute {
		return false
	}

	// Increment counter
	info.count++
	return true
}

// cleanup periodically resets old entries
func (l *rateLimiter) cleanup() {
	for range l.cleanupInterval.C {
		l.mu.Lock()
		now := time.Now()

		for ip, info := range l.requests {
			if now.Sub(info.resetAt) > l.cleanupInterval.C {
				delete(l.requests, ip)
			}
		}

		l.mu.Unlock()
	}
}

// AuditLogger logs requests for security monitoring
type AuditLogger struct {
	mu   sync.Mutex
	logs []AuditLog
}

type AuditLog struct {
	Timestamp  time.Time
	Method     string
	Path       string
	IP         string
	UserID     string
	StatusCode int
	Duration   time.Duration
}

// NewAuditLogger creates a new audit logger
func NewAuditLogger() *AuditLogger {
	return &AuditLogger{
		logs: make([]AuditLog, 0, 1000),
	}
}

// LogRequest logs a request for audit purposes
func (a *AuditLogger) LogRequest(c *gin.Context, userID string, duration time.Duration) {
	a.mu.Lock()
	defer a.mu.Unlock()

	log := AuditLog{
		Timestamp:  time.Now(),
		Method:     c.Request.Method,
		Path:       c.Request.URL.Path,
		IP:         c.ClientIP(),
		UserID:     userID,
		StatusCode: c.Writer.Status(),
		Duration:   duration,
	}

	a.logs = append(a.logs, log)

	// Keep only last 1000 logs
	if len(a.logs) > 1000 {
		a.logs = a.logs[len(a.logs)-1000:]
	}
}

// GetLogs returns recent audit logs
func (a *AuditLogger) GetLogs(count int) []AuditLog {
	a.mu.Lock()
	defer a.mu.Unlock()

	if count <= 0 || count > len(a.logs) {
		return a.logs
	}

	return a.logs[:count]
}

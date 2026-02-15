// Package middleware provides authentication and rate limiting for the AI Chatbot tutorial
//
// Simplified approach suitable for the tutorial:
// - API key validation middleware
// - Rate limiting per IP
// - Audit logging
//
// Note: This is a simplified implementation. For production use, consider:
// - Distributed rate limiting (Redis)
// - More sophisticated rate limiting algorithms
// - IP whitelisting/blacklisting
// - API key management with revocation
package middleware

import (
	"context"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// RateLimiterConfig holds rate limiting configuration
type RateLimiterConfig struct {
	RequestsPerMinute int
}

// NewRateLimiterConfig creates default rate limiter
func NewRateLimiterConfig() *RateLimiterConfig {
	return &RateLimiterConfig{
		RequestsPerMinute: 60, // 60 requests per minute
	}
}

// rateLimiter holds rate limiter state
type rateLimiter struct {
	mu              sync.Mutex
	requests        map[string]*ipRequests
	cleanupInterval time.Ticker
}

type ipRequests struct {
	count   int
	resetAt time.Time
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(cfg *RateLimiterConfig) *rateLimiter {
	limiter := &rateLimiter{
		requests: make(map[string]*ipRequests),
	}

	// Start cleanup goroutine
	go limiter.cleanup()

	return limiter
}

// Allow checks if request is allowed
func (l *rateLimiter) Allow(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	info, exists := l.requests[ip]

	if !exists {
		l.requests[ip] = &ipRequests{
			count:   1,
			resetAt: now,
		}
		return true
	}

	// Check if minute has expired
	if now.Sub(info.resetAt) > time.Minute {
		l.requests[ip] = &ipRequests{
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
			if now.Sub(info.resetAt) > time.Minute {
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
func (a *AuditLogger) LogRequest(c *gin.Context, duration time.Duration) {
	a.mu.Lock()
	defer a.mu.Unlock()

	log := AuditLog{
		Timestamp:  time.Now(),
		Method:     c.Request.Method,
		Path:       c.Request.URL.Path,
		IP:         c.ClientIP(),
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

// APIKeyMiddleware validates API keys from Authorization header
func APIKeyMiddleware(validKeys map[string]bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("Authorization")

		if apiKey == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Missing API key",
			})
			return
		}

		// Simple key validation - in production, use proper API key store
		if !validKeys[apiKey] {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid API key",
			})
			return
		}

		c.Next()
	}
}

// RateLimitMiddleware adds rate limiting
func RateLimitMiddleware(limiter *rateLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()

		if !limiter.Allow(ip) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "Rate limit exceeded",
			})
			return
		}

		c.Next()
	}
}

// AuditMiddleware logs all requests
func AuditMiddleware(logger *AuditLogger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		duration := time.Since(start)
		logger.LogRequest(c, duration)
	}
}

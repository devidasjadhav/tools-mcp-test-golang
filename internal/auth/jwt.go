// Package auth provides JWT (JSON Web Token) authentication
//
// JWT tokens are used for:
// - API key-based authentication
// - User session management
// - Stateless authentication between requests
package auth

import (
	"encoding/base64"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

// Claims represents JWT payload claims
type Claims struct {
	UserID    string `json:"user_id"`
	IssuedAt  int64  `json:"iat"`
	ExpiresAt int64  `json:"exp"`
	jwt.StandardClaims
}

// JWTConfig holds JWT configuration
type JWTConfig struct {
	SecretKey     string
	TokenDuration time.Duration
	Issuer        string
}

// NewJWTConfig creates default JWT configuration
func NewJWTConfig() *JWTConfig {
	return &JWTConfig{
		SecretKey:     generateSecretKey(),
		TokenDuration: 24 * time.Hour, // 24 hour token lifetime
		Issuer:        "c6-api-2",     // Application identifier
	}
}

// generateSecretKey generates a random 32-byte secret key
func generateSecretKey() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.StdEncoding.EncodeToString(b)
}

// GenerateToken creates a new JWT token for a user
func GenerateToken(config *JWTConfig, userID string) (string, error) {
	claims := Claims{
		UserID: userID,
		StandardClaims: jwt.StandardClaims{
			IssuedAt:  time.Now(),
			ExpiresAt: time.Now().Add(config.TokenDuration),
		},
	}

	token := jwt.NewWithClaims(claims)
	return token.SignedString(config.SecretKey)
}

// ValidateToken validates a JWT token and returns claims if valid
func ValidateToken(tokenString, secretKey string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return token.Claims.(*Claims), nil
	})

	if err != nil {
		return nil, err
	}

	if token.Valid && token.Method.SigningAlg == jwt.SigningMethodHS256 {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}

// GetUserID extracts user ID from token
func GetUserID(tokenString, secretKey string) (string, error) {
	claims, err := ValidateToken(tokenString, secretKey)
	if err != nil {
		return "", err
	}
	return claims.UserID, nil
}

// JWTConfig holds JWT configuration
type JWTConfig struct {
	SecretKey     string
	TokenDuration time.Duration
	Issuer        string
}

// NewJWTConfig creates default JWT configuration
func NewJWTConfig() *JWTConfig {
	return &JWTConfig{
		SecretKey:     generateSecretKey(),
		TokenDuration: 24 * time.Hour, // 24 hour token lifetime
		Issuer:        "c6-api-2",     // Application identifier
	}
}

// generateSecretKey generates a random 32-byte secret key
func generateSecretKey() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.StdEncoding.EncodeToString(b)
}

// GenerateToken creates a new JWT token for a user
func GenerateToken(config *JWTConfig, userID string) (string, error) {
	claims := Claims{
		UserID:    userID,
		IssuedAt:  time.Now().Unix(),
		ExpiresAt: time.Now().Add(config.TokenDuration).Unix(),
	}

	token := jwt.NewWithClaims(claims)
	return token.SignedString(config.SecretKey)
}

// ValidateToken validates a JWT token and returns claims if valid
func ValidateToken(tokenString, secretKey string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return token.Claims.(*Claims), nil
	})

	if err != nil {
		return nil, err
	}

	if token.Valid && token.Method.SigningAlg == jwt.SigningMethodHS256 {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}

// GetUserID extracts user ID from token
func GetUserID(tokenString, secretKey string) (string, error) {
	claims, err := ValidateToken(tokenString, secretKey)
	if err != nil {
		return "", err
	}
	return claims.UserID, nil
}

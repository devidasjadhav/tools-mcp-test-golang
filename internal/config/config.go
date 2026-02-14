// Package config provides configuration management via environment variables
package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

// Config holds all application configuration
type Config struct {
	// DeepSeek API configuration
	DeepSeekAPIKey string  `env:"DEEPSEEK_API_KEY,required"`
	DeepSeekBaseURL string `env:"DEEPSEEK_BASE_URL" envDefault:"https://api.deepseek.com"`
	
	// Server configuration
	Port int `env:"PORT" envDefault:"7860"`
	
	// Model configuration
	Model string `env:"MODEL" envDefault:"deepseek-chat"`
	
	// Generation parameters
	MaxTokens     int     `env:"MAX_TOKENS" envDefault:"1024"`
	Temperature   float64 `env:"TEMPERATURE" envDefault:"0.7"`
	
	// Agent configuration
	MaxIterations int `env:"MAX_ITERATIONS" envDefault:"10"`
	
	// Development
	Debug bool `env:"DEBUG" envDefault:"false"`
}

// Load reads configuration from environment variables
func Load() (*Config, error) {
	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}
	return cfg, nil
}

// MustLoad reads configuration from environment variables, panics on error
func MustLoad() *Config {
	cfg, err := Load()
	if err != nil {
		panic(fmt.Sprintf("failed to load config: %v", err))
	}
	return cfg
}

// Validate checks if all required fields are set
func (c *Config) Validate() error {
	if c.DeepSeekAPIKey == "" {
		return fmt.Errorf("DEEPSEEK_API_KEY is required")
	}
	if c.Port <= 0 || c.Port > 65535 {
		return fmt.Errorf("PORT must be between 1 and 65535")
	}
	if c.MaxIterations <= 0 {
		return fmt.Errorf("MAX_ITERATIONS must be positive")
	}
	return nil
}

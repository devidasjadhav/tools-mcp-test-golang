// Step 15: MCP Weather Server with HTTP/SSE Transport
//
// This server demonstrates running an MCP server over HTTP instead of stdio.
// It provides the same weather functionality as step14-weather but accessible
// remotely via HTTP endpoints.
//
// Endpoints:
//   GET  /health     - Health check
//   GET  /sse        - SSE endpoint for MCP connection
//   POST /messages   - Receive JSON-RPC messages
//
// Run: go run ./cmd/step15-weather-http
//
// This is part of Phase 1: Enhanced MCP Transport (Step 15)

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// WeatherArgs defines the input for weather requests
type WeatherArgs struct {
	City string `json:"city"`
}

// Tool represents an MCP tool definition
type Tool struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	InputSchema map[string]interface{} `json:"inputSchema"`
}

var weatherTool = Tool{
	Name:        "get_weather",
	Description: "Get current weather for a city using real weather data from Open-Meteo",
	InputSchema: map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"city": map[string]interface{}{
				"type":        "string",
				"description": "The city name (e.g., 'Tokyo', 'Paris')",
			},
		},
		"required": []string{"city"},
	},
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	// Routes
	router.GET("/health", handleHealth)
	router.GET("/tools", handleListTools)
	router.POST("/tools/get_weather", handleGetWeather)

	fmt.Fprintf(os.Stderr, "Step 15: MCP Weather Server (HTTP Transport)\n")
	fmt.Fprintf(os.Stderr, "Listening on http://localhost:%s\n", port)
	fmt.Fprintf(os.Stderr, "\nEndpoints:\n")
	fmt.Fprintf(os.Stderr, "  GET  /health              - Health check\n")
	fmt.Fprintf(os.Stderr, "  GET  /tools               - List available tools\n")
	fmt.Fprintf(os.Stderr, "  POST /tools/get_weather   - Get weather for a city\n")
	fmt.Fprintf(os.Stderr, "\nExample:\n")
	fmt.Fprintf(os.Stderr, "  curl -X POST http://localhost:%s/tools/get_weather \\\n", port)
	fmt.Fprintf(os.Stderr, "    -H 'Content-Type: application/json' \\\n")
	fmt.Fprintf(os.Stderr, "    -d '{\"city\":\"London\"}'\n")
	fmt.Fprintf(os.Stderr, "\n")

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		fmt.Fprintf(os.Stderr, "Server failed: %v\n", err)
		os.Exit(1)
	}
}

func handleHealth(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "step15-weather-http",
		"version": "1.0.0",
	})
}

func handleListTools(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"tools": []Tool{weatherTool},
	})
}

func handleGetWeather(c *gin.Context) {
	var args WeatherArgs
	if err := c.ShouldBindJSON(&args); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("Invalid request: %v", err),
		})
		return
	}

	result, err := getWeather(args.City)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Failed to get weather: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"result": result,
	})
}

// GeocodingResponse from Open-Meteo
type GeocodingResponse struct {
	Results []struct {
		Name      string  `json:"name"`
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
		Country   string  `json:"country"`
	} `json:"results"`
}

// WeatherResponse from Open-Meteo
type WeatherResponse struct {
	Current struct {
		Temperature float64 `json:"temperature_2m"`
		Humidity    float64 `json:"relative_humidity_2m"`
		WeatherCode int     `json:"weather_code"`
		WindSpeed   float64 `json:"wind_speed_10m"`
	} `json:"current"`
}

var weatherCodes = map[int]string{
	0:  "Clear sky",
	1:  "Mainly clear",
	2:  "Partly cloudy",
	3:  "Overcast",
	45: "Fog",
	48: "Depositing rime fog",
	51: "Light drizzle",
	53: "Moderate drizzle",
	55: "Dense drizzle",
	61: "Slight rain",
	63: "Moderate rain",
	65: "Heavy rain",
	71: "Slight snow fall",
	73: "Moderate snow fall",
	75: "Heavy snow fall",
	95: "Thunderstorm",
}

func getWeather(city string) (string, error) {
	city = strings.TrimSpace(city)
	if city == "" {
		return "", fmt.Errorf("city name cannot be empty")
	}

	// Step 1: Geocode the city
	lat, lon, country, err := geocodeCity(city)
	if err != nil {
		return "", err
	}

	// Step 2: Get weather data
	weather, err := fetchWeather(lat, lon)
	if err != nil {
		return "", err
	}

	// Format response
	condition := weatherCodes[weather.Current.WeatherCode]
	if condition == "" {
		condition = "Unknown"
	}

	return fmt.Sprintf(
		"Weather in %s, %s: %.1f°C, %s, %.0f%% humidity, %.1f km/h wind",
		city, country,
		weather.Current.Temperature,
		condition,
		weather.Current.Humidity,
		weather.Current.WindSpeed,
	), nil
}

func geocodeCity(city string) (lat, lon float64, country string, err error) {
	url := fmt.Sprintf(
		"https://geocoding-api.open-meteo.com/v1/search?name=%s&count=1&language=en&format=json",
		strings.ReplaceAll(city, " ", "%20"),
	)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return 0, 0, "", fmt.Errorf("geocoding request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return 0, 0, "", fmt.Errorf("geocoding API returned status %d: %s", resp.StatusCode, string(body))
	}

	var geoResp GeocodingResponse
	if err := json.NewDecoder(resp.Body).Decode(&geoResp); err != nil {
		return 0, 0, "", fmt.Errorf("failed to decode geocoding response: %w", err)
	}

	if len(geoResp.Results) == 0 {
		return 0, 0, "", fmt.Errorf("city not found")
	}

	result := geoResp.Results[0]
	return result.Latitude, result.Longitude, result.Country, nil
}

func fetchWeather(lat, lon float64) (*WeatherResponse, error) {
	url := fmt.Sprintf(
		"https://api.open-meteo.com/v1/forecast?latitude=%.4f&longitude=%.4f&current=temperature_2m,relative_humidity_2m,weather_code,wind_speed_10m&timezone=auto",
		lat, lon,
	)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("weather request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("weather API returned status %d: %s", resp.StatusCode, string(body))
	}

	var weatherResp WeatherResponse
	if err := json.NewDecoder(resp.Body).Decode(&weatherResp); err != nil {
		return nil, fmt.Errorf("failed to decode weather response: %w", err)
	}

	return &weatherResp, nil
}

// Step 14: MCP Weather Server (Multi-Server Architecture)
//
// This is part of Step 14's multi-server architecture demonstration.
// It provides a dedicated weather service that can be composed with
// other MCP servers (calculator, contacts) in the main orchestration.
//
// This server exposes:
//   - get_weather(city): Get current weather for a city
//
// Run: go run ./cmd/step14-weather
//
// The server uses stdio transport - communicate via stdin/stdout
// using JSON-RPC 2.0 protocol (MCP standard).

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"c6-api-2/internal/tools"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// WeatherArgs defines the input schema for the weather tool
type WeatherArgs struct {
	City string `json:"city" description:"The city name"`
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
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timezone  string  `json:"timezone"`
	Current   struct {
		Time        string  `json:"time"`
		Temperature float64 `json:"temperature_2m"`
		Humidity    float64 `json:"relative_humidity_2m"`
		WeatherCode int     `json:"weather_code"`
		WindSpeed   float64 `json:"wind_speed_10m"`
	} `json:"current"`
	CurrentUnits struct {
		Temperature string `json:"temperature_2m"`
		Humidity    string `json:"relative_humidity_2m"`
		WindSpeed   string `json:"wind_speed_10m"`
	} `json:"current_units"`
}

// WMO Weather interpretation codes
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
	56: "Light freezing drizzle",
	57: "Dense freezing drizzle",
	61: "Slight rain",
	63: "Moderate rain",
	65: "Heavy rain",
	66: "Light freezing rain",
	67: "Heavy freezing rain",
	71: "Slight snow fall",
	73: "Moderate snow fall",
	75: "Heavy snow fall",
	77: "Snow grains",
	80: "Slight rain showers",
	81: "Moderate rain showers",
	82: "Violent rain showers",
	85: "Slight snow showers",
	86: "Heavy snow showers",
	95: "Thunderstorm",
	96: "Thunderstorm with slight hail",
	99: "Thunderstorm with heavy hail",
}

func main() {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "step14-weather",
		Version: "1.0.0",
	}, nil)

	// Register the weather tool using the decorator-like pattern
	tools.RegisterMCPTool(server, "get_weather",
		"Get current weather for a city using real weather data from Open-Meteo",
		func(ctx context.Context, args WeatherArgs) (string, error) {
			return getWeather(args.City)
		})

	// Output startup info to stderr (stdout is for MCP protocol)
	fmt.Fprintln(os.Stderr, "Step 14: MCP Weather Server")
	fmt.Fprintln(os.Stderr, "Part of multi-server architecture (weather service)")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "Tool available:")
	fmt.Fprintln(os.Stderr, "  get_weather(city) - Get real-time weather for any city worldwide")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "Data source: Open-Meteo (open-meteo.com)")
	fmt.Fprintln(os.Stderr, "")

	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Printf("Server failed: %v", err)
	}
}

// getWeather fetches real weather data from Open-Meteo API
func getWeather(city string) (string, error) {
	city = strings.TrimSpace(city)
	if city == "" {
		return "", fmt.Errorf("city name cannot be empty")
	}

	// Step 1: Geocode the city name to get coordinates
	lat, lon, country, err := geocodeCity(city)
	if err != nil {
		return "", fmt.Errorf("failed to find city '%s': %w", city, err)
	}

	// Step 2: Get weather data for the coordinates
	weather, err := fetchWeather(lat, lon)
	if err != nil {
		return "", fmt.Errorf("failed to fetch weather: %w", err)
	}

	// Step 3: Format the response
	condition := weatherCodes[weather.Current.WeatherCode]
	if condition == "" {
		condition = "Unknown"
	}

	result := fmt.Sprintf(
		"Weather in %s, %s: %.1f°C, %s, %.0f%% humidity, %.1f km/h wind",
		city,
		country,
		weather.Current.Temperature,
		condition,
		weather.Current.Humidity,
		weather.Current.WindSpeed,
	)

	return result, nil
}

// geocodeCity converts a city name to coordinates using Open-Meteo Geocoding API
func geocodeCity(city string) (lat, lon float64, country string, err error) {
	url := fmt.Sprintf("https://geocoding-api.open-meteo.com/v1/search?name=%s&count=1&language=en&format=json",
		strings.ReplaceAll(city, " ", "%20"))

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

// fetchWeather gets weather data from Open-Meteo Forecast API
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

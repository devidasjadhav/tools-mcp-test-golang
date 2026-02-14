package tools

import (
	"fmt"
	"time"
)

// WeatherArgs represents arguments for the weather tool
type WeatherArgs struct {
	Location string `json:"location"`
}

// NewWeatherTool creates a mock weather tool
func NewWeatherTool() Tool {
	return Tool{
		Name:        "get_weather",
		Description: "Get the current weather for a location. Use this when users ask about weather.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"location": map[string]any{
					"type":        "string",
					"description": "The city and country, e.g., 'Paris, France' or 'Tokyo, Japan'",
				},
			},
			"required": []string{"location"},
		},
		Execute: executeWeather,
	}
}

// executeWeather simulates getting weather data
func executeWeather(argsJSON string) (string, error) {
	args, err := ParseArgs[WeatherArgs](argsJSON)
	if err != nil {
		return "", err
	}
	
	// Mock weather data based on location
	// In a real implementation, this would call a weather API
	weather := getMockWeather(args.Location)
	
	result := fmt.Sprintf(
		`{"location": "%s", "temperature": "%s", "condition": "%s", "humidity": "%s", "timestamp": "%s"}`,
		args.Location,
		weather.Temperature,
		weather.Condition,
		weather.Humidity,
		time.Now().Format(time.RFC3339),
	)
	
	return result, nil
}

type mockWeatherData struct {
	Temperature string
	Condition   string
	Humidity    string
}

func getMockWeather(location string) mockWeatherData {
	// Simulated weather based on location name
	// This is mock data - in production, call a real weather API
	weatherMap := map[string]mockWeatherData{
		"paris":       {"18°C", "Partly Cloudy", "65%"},
		"tokyo":       {"24°C", "Sunny", "55%"},
		"new york":    {"15°C", "Rainy", "80%"},
		"london":      {"12°C", "Overcast", "75%"},
		"sydney":      {"28°C", "Sunny", "45%"},
		"beijing":     {"20°C", "Clear", "50%"},
		"dubai":       {"35°C", "Sunny", "30%"},
		"moscow":      {"5°C", "Snow", "85%"},
		"mumbai":      {"32°C", "Humid", "70%"},
		"singapore":   {"30°C", "Partly Cloudy", "80%"},
		"hangzhou":    {"22°C", "Clear", "60%"},
	}
	
	// Default weather for unknown locations
	defaultWeather := mockWeatherData{"20°C", "Clear", "50%"}
	
	// Simple lookup (case-insensitive would be better in production)
	if weather, ok := weatherMap[location]; ok {
		return weather
	}
	
	// Return weather for closest match (simplified)
	for loc, weather := range weatherMap {
		if len(location) > 0 && loc[0] == location[0] {
			return weather
		}
	}
	
	return defaultWeather
}

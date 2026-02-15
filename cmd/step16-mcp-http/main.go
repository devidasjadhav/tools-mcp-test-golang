// Step 16: Streamable HTTP MCP Server (Modern Transport)
//
// This implements the MCP 2025-11-05 specification for streamable HTTP transport.
// This is the RECOMMENDED approach for remote MCP servers as of March 2025.
//
// Comparison with Legacy SSE:
//
// Feature              | Legacy HTTP+SSE          | Modern Streamable HTTP
// ---------------------|--------------------------|------------------------
// Endpoints            | Two: /sse and /messages  | Single: /mcp
// Connection           | Permanent/long-lived     | Independent requests
// Security             | Harder (always-on)       | Easier (Auth per request)
// Status               | Deprecated (Mar 2025)    | Recommended
//
// API Endpoints:
//   POST /mcp          - Primary MCP endpoint (JSON-RPC)
//   GET  /health       - Health check
//   GET  /tools        - List available tools
//
// Run: go run ./cmd/step16-mcp-http
//
// This server provides the same weather functionality as step15-weather-http
// but uses the modern streamable HTTP transport.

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

// Tool represents an MCP tool definition
type Tool struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	InputSchema map[string]interface{} `json:"inputSchema"`
}

// WeatherArgs defines the input for weather requests
type WeatherArgs struct {
	City string `json:"city"`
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
		port = "8080"
	}

	// Routes
	router.GET("/health", handleHealth)
	router.GET("/tools", handleListTools)
	router.POST("/mcp", handleMCP) // Streamable HTTP endpoint

	fmt.Fprintf(os.Stderr, "Step 16: Streamable HTTP MCP Server\n")
	fmt.Fprintf(os.Stderr, "Modern MCP 2025-11-05 Transport\n")
	fmt.Fprintf(os.Stderr, "Listening on http://localhost:%s\n", port)
	fmt.Fprintf(os.Stderr, "\nEndpoints:\n")
	fmt.Fprintf(os.Stderr, "  GET  /health    - Health check\n")
	fmt.Fprintf(os.Stderr, "  GET  /tools     - List available tools\n")
	fmt.Fprintf(os.Stderr, "  POST /mcp       - MCP endpoint (JSON-RPC)\n")
	fmt.Fprintf(os.Stderr, "\nExample:\n")
	fmt.Fprintf(os.Stderr, "  curl -X POST http://localhost:%s/mcp \\\n", port)
	fmt.Fprintf(os.Stderr, "    -H 'Content-Type: application/json' \\\n")
	fmt.Fprintf(os.Stderr, "    -d '{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"tools/call\",\"params\":{\"name\":\"get_weather\",\"arguments\":{\"city\":\"London\"}}}'\n")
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
		"status":    "healthy",
		"service":   "step16-mcp-http",
		"version":   "1.0.0",
		"transport": "streamable-http",
		"spec":      "2025-11-05",
	})
}

func handleListTools(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"tools": []Tool{weatherTool},
	})
}

// MCPRequest represents a JSON-RPC request
type MCPRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      interface{}     `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

// MCPResponse represents a JSON-RPC response
type MCPResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id"`
	Result  interface{} `json:"result,omitempty"`
	Error   *MCPError   `json:"error,omitempty"`
}

// MCPError represents a JSON-RPC error
type MCPError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func handleMCP(c *gin.Context) {
	// Get or create session ID
	sessionID := c.GetHeader("Mcp-Session-Id")
	if sessionID == "" {
		sessionID = generateSessionID()
	}

	// Log the incoming request
	fmt.Fprintf(os.Stderr, "\n📥 MCP Request [%s]: %s %s\n", time.Now().Format("15:04:05"), c.Request.Method, c.Request.URL.Path)
	fmt.Fprintf(os.Stderr, "   Session: %s\n", sessionID)

	// Read request body
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, MCPResponse{
			JSONRPC: "2.0",
			ID:      nil,
			Error: &MCPError{
				Code:    -32700,
				Message: "Parse error: " + err.Error(),
			},
		})
		return
	}

	// Parse request
	var req MCPRequest
	if err := json.Unmarshal(body, &req); err != nil {
		c.JSON(http.StatusBadRequest, MCPResponse{
			JSONRPC: "2.0",
			ID:      nil,
			Error: &MCPError{
				Code:    -32700,
				Message: "Parse error: " + err.Error(),
			},
		})
		return
	}

	// Set response headers
	c.Header("Content-Type", "application/json")
	c.Header("Mcp-Session-Id", sessionID)

	// Log the method being called
	fmt.Fprintf(os.Stderr, "   Method: %s\n", req.Method)

	// Route to appropriate handler
	var resp MCPResponse
	resp.JSONRPC = "2.0"
	resp.ID = req.ID

	switch req.Method {
	case "initialize":
		fmt.Fprintf(os.Stderr, "   → Initializing MCP session\n")
		resp.Result = handleInitialize()
	case "tools/list":
		fmt.Fprintf(os.Stderr, "   → Listing available tools\n")
		resp.Result = handleToolsList()
	case "tools/call":
		fmt.Fprintf(os.Stderr, "   → Executing tool call\n")
		result, err := handleToolCall(req.Params)
		if err != nil {
			fmt.Fprintf(os.Stderr, "   ✗ Error: %v\n", err)
			resp.Error = &MCPError{
				Code:    -32603,
				Message: err.Error(),
			}
		} else {
			fmt.Fprintf(os.Stderr, "   ✓ Success\n")
			resp.Result = result
		}
	default:
		fmt.Fprintf(os.Stderr, "   ✗ Unknown method: %s\n", req.Method)
		resp.Error = &MCPError{
			Code:    -32601,
			Message: "Method not found: " + req.Method,
		}
	}

	c.JSON(http.StatusOK, resp)
}

func handleInitialize() interface{} {
	return map[string]interface{}{
		"protocolVersion": "2025-11-05",
		"capabilities": map[string]interface{}{
			"tools": map[string]interface{}{
				"listChanged": true,
			},
		},
		"serverInfo": map[string]interface{}{
			"name":    "step16-mcp-http",
			"version": "1.0.0",
		},
	}
}

func handleToolsList() interface{} {
	return map[string]interface{}{
		"tools": []Tool{weatherTool},
	}
}

func handleToolCall(params json.RawMessage) (interface{}, error) {
	var callParams struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}

	if err := json.Unmarshal(params, &callParams); err != nil {
		return nil, err
	}

	if callParams.Name != "get_weather" {
		return nil, fmt.Errorf("unknown tool: %s", callParams.Name)
	}

	var args WeatherArgs
	if err := json.Unmarshal(callParams.Arguments, &args); err != nil {
		return nil, err
	}

	result, err := getWeather(args.City)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"content": []map[string]interface{}{
			{
				"type": "text",
				"text": result,
			},
		},
	}, nil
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

	fmt.Fprintf(os.Stderr, "   🌍 Fetching weather for: %s\n", city)

	lat, lon, country, err := geocodeCity(city)
	if err != nil {
		return "", err
	}

	weather, err := fetchWeather(lat, lon)
	if err != nil {
		return "", err
	}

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

	fmt.Fprintf(os.Stderr, "   📡 Geocoding API: %s\n", url)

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

	fmt.Fprintf(os.Stderr, "   🌤️  Weather API: lat=%.4f, lon=%.4f\n", lat, lon)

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

func generateSessionID() string {
	return fmt.Sprintf("session-%d", time.Now().UnixNano())
}

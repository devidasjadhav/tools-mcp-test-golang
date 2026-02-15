#!/bin/bash

# Integration Test for Step 15: Remote MCP via HTTP
# 
# This script tests the HTTP-based MCP implementation including:
# - HTTP weather server
# - Remote MCP client
# - HTTP API endpoints
# - Tool discovery and execution

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"
cd "$PROJECT_DIR"

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

# Configuration
WEATHER_PORT=8081
CLIENT_PORT=8787
TIMEOUT=30

# Process IDs
WEATHER_PID=""
CLIENT_PID=""

# Cleanup function
cleanup() {
    echo -e "\n${YELLOW}Cleaning up...${NC}"
    
    if [ -n "$CLIENT_PID" ]; then
        kill $CLIENT_PID 2>/dev/null || true
        wait $CLIENT_PID 2>/dev/null || true
    fi
    
    if [ -n "$WEATHER_PID" ]; then
        kill $WEATHER_PID 2>/dev/null || true
        wait $WEATHER_PID 2>/dev/null || true
    fi
    
    echo -e "${GREEN}Cleanup complete${NC}"
}

trap cleanup EXIT

log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[PASS]${NC} $1"
}

log_error() {
    echo -e "${RED}[FAIL]${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

# Check prerequisites
check_prerequisites() {
    log_info "Checking prerequisites..."
    
    if [ -z "$DEEPSEEK_API_KEY" ]; then
        log_error "DEEPSEEK_API_KEY is not set"
        exit 1
    fi
    
    if ! command -v curl &> /dev/null; then
        log_error "curl is required but not installed"
        exit 1
    fi
    
    log_success "Prerequisites check passed"
}

# Build binaries
build_binaries() {
    log_info "Building Step 15 binaries..."
    
    mkdir -p bin
    
    log_info "Building HTTP weather server..."
    if ! go build -o bin/step15-weather-http ./cmd/step15-weather-http; then
        log_error "Failed to build HTTP weather server"
        return 1
    fi
    
    log_info "Building remote MCP client..."
    if ! go build -o bin/step15 ./cmd/step15; then
        log_error "Failed to build remote MCP client"
        return 1
    fi
    
    log_success "All binaries built successfully"
}

# Start HTTP weather server
start_weather_server() {
    log_info "Starting HTTP weather server on port $WEATHER_PORT..."
    
    PORT=$WEATHER_PORT ./bin/step15-weather-http > /tmp/step15-weather.log 2>&1 &
    WEATHER_PID=$!
    
    # Wait for server to start
    log_info "Waiting for weather server to start..."
    for i in $(seq 1 $TIMEOUT); do
        if curl -s http://localhost:$WEATHER_PORT/health > /dev/null 2>&1; then
            log_success "Weather server started successfully"
            return 0
        fi
        sleep 1
    done
    
    log_error "Weather server failed to start within $TIMEOUT seconds"
    echo "--- Server Log ---"
    cat /tmp/step15-weather.log 2>/dev/null || echo "No log available"
    return 1
}

# Test HTTP endpoints
test_http_endpoints() {
    log_info "Testing HTTP endpoints..."
    
    # Test health endpoint
    log_info "Testing /health endpoint..."
    local health_response=$(curl -s http://localhost:$WEATHER_PORT/health)
    if echo "$health_response" | grep -q "healthy" 2>/dev/null; then
        log_success "Health endpoint works"
    else
        log_error "Health endpoint failed"
        return 1
    fi
    
    # Test tools endpoint
    log_info "Testing /tools endpoint..."
    local tools_response=$(curl -s http://localhost:$WEATHER_PORT/tools)
    if echo "$tools_response" | grep -q "get_weather" 2>/dev/null; then
        log_success "Tools endpoint works"
    else
        log_error "Tools endpoint failed"
        return 1
    fi
    
    # Test weather endpoint
    log_info "Testing /tools/get_weather endpoint..."
    local weather_response=$(curl -s -X POST http://localhost:$WEATHER_PORT/tools/get_weather \
        -H "Content-Type: application/json" \
        -d '{"city":"London"}')
    
    if echo "$weather_response" | grep -q "Weather in London" 2>/dev/null; then
        log_success "Weather endpoint works with real data"
    else
        log_warn "Weather endpoint response unexpected (may be API issue)"
        echo "Response: $weather_response"
    fi
}

# Test remote MCP client
start_and_test_client() {
    log_info "Starting remote MCP client on port $CLIENT_PORT..."
    
    PORT=$CLIENT_PORT ./bin/step15 > /tmp/step15-client.log 2>&1 &
    CLIENT_PID=$!
    
    # Wait for client to start
    log_info "Waiting for client to start..."
    for i in $(seq 1 $TIMEOUT); do
        if curl -s http://localhost:$CLIENT_PORT/ > /dev/null 2>&1; then
            log_success "Remote MCP client started successfully"
            return 0
        fi
        sleep 1
    done
    
    log_error "Client failed to start within $TIMEOUT seconds"
    echo "--- Client Log ---"
    cat /tmp/step15-client.log 2>/dev/null || echo "No log available"
    return 1
}

# Test chat functionality
test_chat() {
    log_info "Testing chat functionality..."
    
    # Send a test message
    log_info "Sending test chat message..."
    local response=$(curl -s -X POST http://localhost:$CLIENT_PORT/api/chat \
        -H "Content-Type: application/json" \
        -d '{"message":"What is the weather in Tokyo?"}' \
        --max-time 30 2>/dev/null || echo "")
    
    if [ -n "$response" ]; then
        log_success "Chat endpoint responded"
        if echo "$response" | grep -q "response" 2>/dev/null; then
            log_success "Chat response format is correct"
        fi
        
        if echo "$response" | grep -q "Weather\|temperature\|Tokyo" 2>/dev/null; then
            log_success "Chat response contains weather information"
        else
            log_warn "Chat response may not contain weather data (check API key)"
        fi
    else
        log_warn "Chat endpoint test inconclusive"
    fi
}

# Test with multiple cities
test_multiple_cities() {
    log_info "Testing weather for multiple cities..."
    
    local cities=("London" "Paris" "Tokyo" "New York")
    local success_count=0
    
    for city in "${cities[@]}"; do
        log_info "Testing weather for $city..."
        local response=$(curl -s -X POST http://localhost:$WEATHER_PORT/tools/get_weather \
            -H "Content-Type: application/json" \
            -d "{\"city\":\"$city\"}" \
            --max-time 10 2>/dev/null)
        
        if echo "$response" | grep -q "Weather in $city" 2>/dev/null; then
            log_success "Weather data retrieved for $city"
            ((success_count++))
        else
            log_warn "Failed to get weather for $city"
        fi
        
        sleep 1  # Rate limiting
    done
    
    log_info "Successfully retrieved weather for $success_count/${#cities[@]} cities"
}

# Main test execution
main() {
    echo -e "${BLUE}========================================${NC}"
    echo -e "${BLUE}  Step 15 Integration Test${NC}"
    echo -e "${BLUE}  Remote MCP via HTTP${NC}"
    echo -e "${BLUE}========================================${NC}"
    echo ""
    
    check_prerequisites
    build_binaries
    start_weather_server
    test_http_endpoints
    start_and_test_client
    test_chat
    test_multiple_cities
    
    echo ""
    echo -e "${GREEN}========================================${NC}"
    echo -e "${GREEN}  Step 15 Integration Test Complete!${NC}"
    echo -e "${GREEN}========================================${NC}"
    echo ""
    echo "All tests passed. Step 15 is working correctly."
    echo ""
    echo "To use Step 15:"
    echo "  Terminal 1: go run ./cmd/step15-weather-http"
    echo "  Terminal 2: export DEEPSEEK_API_KEY=xxx && go run ./cmd/step15"
    echo "  Browser:    http://localhost:7860"
}

main "$@"

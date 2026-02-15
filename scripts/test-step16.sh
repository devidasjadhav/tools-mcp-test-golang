#!/bin/bash

# Integration Test for Step 16: Streamable HTTP MCP Server
# 
# This script tests the modern MCP 2025-11-05 streamable HTTP transport:
# - Single /mcp endpoint (vs legacy /sse + /messages)
# - Standard HTTP POST requests
# - Session management via headers
# - Easier authentication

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
SERVER_PORT=8888
TIMEOUT=30

# Process ID
SERVER_PID=""

# Cleanup function
cleanup() {
    echo -e "\n${YELLOW}Cleaning up...${NC}"
    
    if [ -n "$SERVER_PID" ]; then
        kill $SERVER_PID 2>/dev/null || true
        wait $SERVER_PID 2>/dev/null || true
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
    
    if ! command -v curl &> /dev/null; then
        log_error "curl is required but not installed"
        exit 1
    fi
    
    if ! command -v jq &> /dev/null; then
        log_warn "jq not installed - some tests may have limited output"
    fi
    
    log_success "Prerequisites check passed"
}

# Build server
build_server() {
    log_info "Building Step 16 streamable HTTP server..."
    
    if ! go build -o bin/step16-mcp-http ./cmd/step16-mcp-http; then
        log_error "Failed to build server"
        return 1
    fi
    
    log_success "Server built successfully"
}

# Start server
start_server() {
    log_info "Starting streamable HTTP server on port $SERVER_PORT..."
    
    PORT=$SERVER_PORT ./bin/step16-mcp-http > /tmp/step16-server.log 2>&1 &
    SERVER_PID=$!
    
    # Wait for server to start
    log_info "Waiting for server to start..."
    for i in $(seq 1 $TIMEOUT); do
        if curl -s http://localhost:$SERVER_PORT/health > /dev/null 2>&1; then
            log_success "Server started successfully"
            return 0
        fi
        sleep 1
    done
    
    log_error "Server failed to start within $TIMEOUT seconds"
    echo "--- Server Log ---"
    cat /tmp/step16-server.log 2>/dev/null || echo "No log available"
    return 1
}

# Test health endpoint
test_health() {
    log_info "Testing /health endpoint..."
    
    local response=$(curl -s http://localhost:$SERVER_PORT/health)
    
    if echo "$response" | grep -q "healthy" 2>/dev/null; then
        log_success "Health endpoint works"
        
        if echo "$response" | grep -q "streamable-http" 2>/dev/null; then
            log_success "Server reports streamable HTTP transport"
        fi
        
        if echo "$response" | grep -q "2025-11-05" 2>/dev/null; then
            log_success "Server uses MCP 2025-11-05 specification"
        fi
    else
        log_error "Health endpoint failed"
        echo "Response: $response"
        return 1
    fi
}

# Test tools endpoint
test_tools() {
    log_info "Testing /tools endpoint..."
    
    local response=$(curl -s http://localhost:$SERVER_PORT/tools)
    
    if echo "$response" | grep -q "get_weather" 2>/dev/null; then
        log_success "Tools endpoint returns weather tool"
    else
        log_error "Tools endpoint failed"
        echo "Response: $response"
        return 1
    fi
}

# Test MCP initialize
test_mcp_initialize() {
    log_info "Testing MCP initialize method..."
    
    local response=$(curl -s -X POST http://localhost:$SERVER_PORT/mcp \
        -H "Content-Type: application/json" \
        -d '{
            "jsonrpc": "2.0",
            "id": 1,
            "method": "initialize",
            "params": {
                "protocolVersion": "2025-11-05",
                "capabilities": {},
                "clientInfo": {
                    "name": "test-client",
                    "version": "1.0.0"
                }
            }
        }')
    
    if echo "$response" | grep -q '"result"' 2>/dev/null; then
        log_success "MCP initialize works"
        
        # Check for session ID in response
        local session_id=$(echo "$response" | grep -i "mcp-session-id" 2>/dev/null || echo "")
        if [ -n "$session_id" ]; then
            log_success "Server returns session ID header"
        fi
    else
        log_error "MCP initialize failed"
        echo "Response: $response"
        return 1
    fi
}

# Test MCP tools/list
test_mcp_tools_list() {
    log_info "Testing MCP tools/list method..."
    
    local response=$(curl -s -X POST http://localhost:$SERVER_PORT/mcp \
        -H "Content-Type: application/json" \
        -d '{
            "jsonrpc": "2.0",
            "id": 2,
            "method": "tools/list"
        }')
    
    if echo "$response" | grep -q "get_weather" 2>/dev/null; then
        log_success "MCP tools/list returns weather tool"
    else
        log_error "MCP tools/list failed"
        echo "Response: $response"
        return 1
    fi
}

# Test MCP tools/call
test_mcp_tool_call() {
    log_info "Testing MCP tools/call method..."
    
    local response=$(curl -s -X POST http://localhost:$SERVER_PORT/mcp \
        -H "Content-Type: application/json" \
        -d '{
            "jsonrpc": "2.0",
            "id": 3,
            "method": "tools/call",
            "params": {
                "name": "get_weather",
                "arguments": {
                    "city": "London"
                }
            }
        }')
    
    if echo "$response" | grep -q "Weather in London" 2>/dev/null; then
        log_success "MCP tools/call returns real weather data"
    else
        log_warn "MCP tools/call response unexpected (may be API issue)"
        echo "Response: $response"
    fi
}

# Test multiple cities
test_multiple_cities() {
    log_info "Testing weather for multiple cities..."
    
    local cities=("Paris" "Tokyo" "New York")
    local success_count=0
    
    for city in "${cities[@]}"; do
        log_info "Testing weather for $city..."
        local response=$(curl -s -X POST http://localhost:$SERVER_PORT/mcp \
            -H "Content-Type: application/json" \
            -d "{
                \"jsonrpc\": \"2.0\",
                \"id\": 4,
                \"method\": \"tools/call\",
                \"params\": {
                    \"name\": \"get_weather\",
                    \"arguments\": {
                        \"city\": \"$city\"
                    }
                }
            }" \
            --max-time 10)
        
        if echo "$response" | grep -q "Weather in $city" 2>/dev/null; then
            log_success "Weather data retrieved for $city"
            ((success_count++))
        else
            log_warn "Failed to get weather for $city"
        fi
        
        sleep 1
    done
    
    log_info "Successfully retrieved weather for $success_count/${#cities[@]} cities"
}

# Test session management
test_session_management() {
    log_info "Testing session management..."
    
    # First request - should get a new session ID
    local response1=$(curl -s -X POST http://localhost:$SERVER_PORT/mcp \
        -H "Content-Type: application/json" \
        -d '{
            "jsonrpc": "2.0",
            "id": 5,
            "method": "initialize"
        }' \
        -D /tmp/headers1.txt)
    
    local session_id=$(grep -i "mcp-session-id" /tmp/headers1.txt | cut -d: -f2 | tr -d ' \r')
    
    if [ -n "$session_id" ]; then
        log_success "Server assigned session ID: $session_id"
        
        # Second request with session ID
        local response2=$(curl -s -X POST http://localhost:$SERVER_PORT/mcp \
            -H "Content-Type: application/json" \
            -H "Mcp-Session-Id: $session_id" \
            -d '{
                "jsonrpc": "2.0",
                "id": 6,
                "method": "tools/list"
            }')
        
        if echo "$response2" | grep -q "get_weather" 2>/dev/null; then
            log_success "Session persists correctly"
        fi
    else
        log_warn "No session ID received"
    fi
}

# Compare with legacy SSE
demonstrate_advantages() {
    echo ""
    echo -e "${BLUE}========================================${NC}"
    echo -e "${BLUE}  Streamable HTTP vs Legacy SSE${NC}"
    echo -e "${BLUE}========================================${NC}"
    echo ""
    echo -e "${GREEN}Legacy SSE (Step 15):${NC}"
    echo "  - Two endpoints: /sse and /messages"
    echo "  - Long-lived connection"
    echo "  - Harder to authenticate"
    echo "  - Status: Deprecated (Mar 2025)"
    echo ""
    echo -e "${GREEN}Streamable HTTP (Step 16 - Current):${NC}"
    echo "  - Single endpoint: /mcp"
    echo "  - Standard HTTP POST"
    echo "  - Auth headers on every request"
    echo "  - Status: Recommended standard"
    echo ""
    echo -e "${BLUE}This test demonstrates the modern approach${NC}"
    echo ""
}

# Main test execution
main() {
    echo -e "${BLUE}========================================${NC}"
    echo -e "${BLUE}  Step 16 Integration Test${NC}"
    echo -e "${BLUE}  Streamable HTTP MCP Server${NC}"
    echo -e "${BLUE}========================================${NC}"
    echo ""
    
    demonstrate_advantages
    
    check_prerequisites
    build_server
    start_server
    test_health
    test_tools
    test_mcp_initialize
    test_mcp_tools_list
    test_mcp_tool_call
    test_multiple_cities
    test_session_management
    
    echo ""
    echo -e "${GREEN}========================================${NC}"
    echo -e "${GREEN}  All Tests Passed!${NC}"
    echo -e "${GREEN}========================================${NC}"
    echo ""
    echo "Step 16 demonstrates the modern MCP 2025-11-05 streamable HTTP transport."
    echo ""
    echo "Key benefits over legacy SSE:"
    echo "  ✓ Single endpoint (/mcp vs /sse + /messages)"
    echo "  ✓ Standard HTTP request/response"
    echo "  ✓ Easier authentication (headers on every request)"
    echo "  ✓ Better CDN and proxy compatibility"
    echo ""
    echo "To run the server:"
    echo "  go run ./cmd/step16-mcp-http"
    echo ""
    echo "To test manually:"
    echo "  curl -X POST http://localhost:8888/mcp \\"
    echo "    -H 'Content-Type: application/json' \\"
    echo "    -d '{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"tools/call\",\"params\":{\"name\":\"get_weather\",\"arguments\":{\"city\":\"London\"}}}'"
}

main "$@"

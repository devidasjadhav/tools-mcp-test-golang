#!/bin/bash

# Step 14: Multi-Server MCP Client Startup Script
# 
# This script builds all required binaries (if needed) and starts the
# multi-server MCP client with proper logging.
#
# Usage: ./start-step14.sh
#
# Requirements:
#   - DEEPSEEK_API_KEY environment variable must be set

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

LOG_DIR="$SCRIPT_DIR/logs"
BIN_DIR="$SCRIPT_DIR/bin"

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
PURPLE='\033[0;35m'
NC='\033[0m'

echo -e "${PURPLE}"
echo "========================================"
echo "  Step 14: Multi-Server MCP Client"
echo "========================================"
echo -e "${NC}"

check_api_key() {
    if [ -z "$DEEPSEEK_API_KEY" ]; then
        echo -e "${RED}❌ Error: DEEPSEEK_API_KEY environment variable is not set${NC}"
        echo ""
        echo "Set it with:"
        echo "  export DEEPSEEK_API_KEY=your_key_here"
        exit 1
    fi
    echo -e "${GREEN}✓ DEEPSEEK_API_KEY is set${NC}"
}

build_binaries() {
    echo ""
    echo -e "${BLUE}🔨 Building binaries...${NC}"
    
    mkdir -p "$BIN_DIR"
    
    local servers=("step14-weather" "step14-calc" "step14-contacts" "step14")
    local need_build=false
    
    for server in "${servers[@]}"; do
        if [ ! -f "$BIN_DIR/$server" ]; then
            need_build=true
            break
        fi
    done
    
    if [ "$need_build" = true ]; then
        echo "  Building MCP servers..."
        go build -o "$BIN_DIR/step14-weather" ./cmd/step14-weather
        go build -o "$BIN_DIR/step14-calc" ./cmd/step14-calc
        go build -o "$BIN_DIR/step14-contacts" ./cmd/step14-contacts
        
        echo "  Building main client..."
        go build -o "$BIN_DIR/step14" ./cmd/step14
        
        echo -e "${GREEN}✓ All binaries built${NC}"
    else
        echo -e "${GREEN}✓ Binaries already exist (use --rebuild to rebuild)${NC}"
    fi
}

show_usage() {
    echo "Usage: $0 [options]"
    echo ""
    echo "Options:"
    echo "  --help       Show this help message"
    echo "  --rebuild    Force rebuild all binaries"
    echo "  --dry-run    Check requirements without starting"
    echo ""
}

rebuild_binaries() {
    echo ""
    echo -e "${BLUE}🔨 Rebuilding all binaries...${NC}"
    
    rm -f "$BIN_DIR/step14-weather" "$BIN_DIR/step14-calc" "$BIN_DIR/step14-contacts" "$BIN_DIR/step14"
    
    mkdir -p "$BIN_DIR"
    
    go build -o "$BIN_DIR/step14-weather" ./cmd/step14-weather
    go build -o "$BIN_DIR/step14-calc" ./cmd/step14-calc
    go build -o "$BIN_DIR/step14-contacts" ./cmd/step14-contacts
    go build -o "$BIN_DIR/step14" ./cmd/step14
    
    echo -e "${GREEN}✓ All binaries rebuilt${NC}"
}

start_server() {
    local main_log="$1"
    
    echo ""
    echo -e "${BLUE}🚀 Starting MCP servers...${NC}"
    
    "$BIN_DIR/step14-weather" > "$LOG_DIR/weather_server.log" 2>&1 &
    WEATHER_PID=$!
    echo "  ✓ Weather server (PID: $WEATHER_PID)"
    
    "$BIN_DIR/step14-calc" > "$LOG_DIR/calc_server.log" 2>&1 &
    CALC_PID=$!
    echo "  ✓ Calculator server (PID: $CALC_PID)"
    
    "$BIN_DIR/step14-contacts" > "$LOG_DIR/contacts_server.log" 2>&1 &
    CONTACTS_PID=$!
    echo "  ✓ Contacts server (PID: $CONTACTS_PID)"
    
    sleep 2
    
    echo ""
    echo -e "${BLUE}🚀 Starting Step 14 client...${NC}"
    echo ""
    echo -e "${GREEN}========================================${NC}"
    echo -e "${GREEN}  Multi-Server MCP Client is running!${NC}"
    echo -e "${GREEN}========================================${NC}"
    echo ""
    echo "Press Ctrl+C to stop"
    echo ""
    
    "$BIN_DIR/step14" 2>&1 | tee -a "$main_log"
}

cleanup() {
    echo ""
    echo -e "${YELLOW}🛑 Shutting down...${NC}"

    pkill -f "step14-weather" 2>/dev/null || true
    pkill -f "step14-calc" 2>/dev/null || true
    pkill -f "step14-contacts" 2>/dev/null || true
    pkill -f "bin/step14" 2>/dev/null || true

    echo -e "${GREEN}✓ Cleanup complete${NC}"
    exit 0
}

main() {
    local rebuild=false
    local dry_run=false
    
    while [[ $# -gt 0 ]]; do
        case $1 in
            --help|-h)
                show_usage
                exit 0
                ;;
            --rebuild)
                rebuild=true
                shift
                ;;
            --dry-run)
                dry_run=true
                shift
                ;;
            *)
                echo -e "${RED}Unknown option: $1${NC}"
                show_usage
                exit 1
                ;;
        esac
    done
    
    trap cleanup SIGINT SIGTERM
    
    check_api_key
    
    if [ "$rebuild" = true ]; then
        rebuild_binaries
    else
        build_binaries
    fi
    
    if [ "$dry_run" = true ]; then
        echo ""
        echo -e "${GREEN}✓ Dry run complete - all checks passed${NC}"
        exit 0
    fi
    
    mkdir -p "$LOG_DIR"
    TIMESTAMP=$(date +"%Y%m%d_%H%M%S")
    MAIN_LOG="$LOG_DIR/step14_${TIMESTAMP}.log"
    
    echo ""
    echo -e "${BLUE}📁 Log file: $MAIN_LOG${NC}"
    
    start_server "$MAIN_LOG"
}

main "$@"
#!/bin/bash

# Quick Smoke Test - Fast verification that all steps compile
# 
# Usage: ./scripts/smoke-test.sh
# This is faster than test-all.sh as it only checks compilation

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"
cd "$PROJECT_DIR"

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

PASSED=0
FAILED=0

log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[✓]${NC} $1"
    ((PASSED++))
}

log_error() {
    echo -e "${RED}[✗]${NC} $1"
    ((FAILED++))
}

log_info "Running smoke tests (compilation only)..."
echo ""

# Test individual steps
for i in {1..13}; do
    if go build -o /dev/null ./cmd/step$i 2>/dev/null; then
        log_success "Step $i compiles"
    else
        log_error "Step $i compilation failed"
    fi
done

# Test step 14 components
log_info "Testing Step 14 components..."
if go build -o /dev/null ./cmd/step14-weather 2>/dev/null; then
    log_success "Step 14 weather server compiles"
else
    log_error "Step 14 weather server compilation failed"
fi

if go build -o /dev/null ./cmd/step14-calc 2>/dev/null; then
    log_success "Step 14 calc server compiles"
else
    log_error "Step 14 calc server compilation failed"
fi

if go build -o /dev/null ./cmd/step14-contacts 2>/dev/null; then
    log_success "Step 14 contacts server compiles"
else
    log_error "Step 14 contacts server compilation failed"
fi

if go build -o /dev/null ./cmd/step14 2>/dev/null; then
    log_success "Step 14 main client compiles"
else
    log_error "Step 14 main client compilation failed"
fi

# Test step 15 components
log_info "Testing Step 15 components..."
if go build -o /dev/null ./cmd/step15-weather-http 2>/dev/null; then
    log_success "Step 15 HTTP weather server compiles"
else
    log_error "Step 15 HTTP weather server compilation failed"
fi

if go build -o /dev/null ./cmd/step15 2>/dev/null; then
    log_success "Step 15 remote MCP client compiles"
else
    log_error "Step 15 remote MCP client compilation failed"
fi

# Test step 16 components
log_info "Testing Step 16 components..."
if go build -o /dev/null ./cmd/step16-mcp-http 2>/dev/null; then
    log_success "Step 16 streamable HTTP server compiles"
else
    log_error "Step 16 streamable HTTP server compilation failed"
fi

# Test step 17 components
log_info "Testing Step 17 components..."
if go build -o /dev/null ./cmd/step17-db-example 2>/dev/null; then
    log_success "Step 17 database example compiles"
else
    log_error "Step 17 database example compilation failed"
fi

# Test step 18 components
log_info "Testing Step 18 components..."
if go build -o /dev/null ./cmd/step18-secured 2>/dev/null; then
    log_success "Step 18 authentication server compiles"
else
    log_error "Step 18 authentication server compilation failed"
fi

# Test internal packages
log_info "Testing internal packages..."
if go build ./internal/... 2>/dev/null; then
    log_success "All internal packages compile"
else
    log_error "Some internal packages failed to compile"
fi

echo ""
echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}  Smoke Test Results${NC}"
echo -e "${BLUE}========================================${NC}"
echo -e "${GREEN}Passed:  $PASSED${NC}"
echo -e "${RED}Failed:  $FAILED${NC}"
echo ""

if [ $FAILED -eq 0 ]; then
    echo -e "${GREEN}All smoke tests passed!${NC}"
    exit 0
else
    echo -e "${RED}Some smoke tests failed!${NC}"
    exit 1
fi

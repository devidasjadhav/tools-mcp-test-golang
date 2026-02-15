#!/bin/bash

# Test Suite for AI Chatbot Tutorial Steps
# 
# Usage:
#   ./scripts/test-all.sh          # Run all tests
#   ./scripts/test-all.sh step7    # Test specific step
#   ./scripts/test-all.sh 14       # Test step 14 (multi-server)
#   ./scripts/test-all.sh 15       # Test step 15 (HTTP transport)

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

# Test counters
TESTS_PASSED=0
TESTS_FAILED=0
TESTS_SKIPPED=0

# Logging functions
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[PASS]${NC} $1"
    ((TESTS_PASSED++))
}

log_error() {
    echo -e "${RED}[FAIL]${NC} $1"
    ((TESTS_FAILED++))
}

log_skip() {
    echo -e "${YELLOW}[SKIP]${NC} $1"
    ((TESTS_SKIPPED++))
}

# Check if DeepSeek API key is set
check_api_key() {
    if [ -z "$DEEPSEEK_API_KEY" ]; then
        log_skip "DEEPSEEK_API_KEY not set - skipping AI-dependent tests"
        return 1
    fi
    return 0
}

# Test Step 1: Hello Chat
test_step1() {
    log_info "Testing Step 1: Hello Chat..."
    
    if go build -o /tmp/test-step1 ./cmd/step1 2>/dev/null; then
        log_success "Step 1 builds successfully"
        rm -f /tmp/test-step1
    else
        log_error "Step 1 build failed"
        return 1
    fi
}

# Test Step 2: DeepSeek Integration
test_step2() {
    log_info "Testing Step 2: DeepSeek Integration..."
    
    if ! check_api_key; then return 0; fi
    
    if go build -o /tmp/test-step2 ./cmd/step2 2>/dev/null; then
        log_success "Step 2 builds successfully"
        rm -f /tmp/test-step2
    else
        log_error "Step 2 build failed"
        return 1
    fi
}

# Test Step 3: REST API
test_step3() {
    log_info "Testing Step 3: REST API..."
    
    if go build -o /tmp/test-step3 ./cmd/step3 2>/dev/null; then
        log_success "Step 3 builds successfully"
        rm -f /tmp/test-step3
    else
        log_error "Step 3 build failed"
        return 1
    fi
}

# Test Step 4: Frontend + Backend
test_step4() {
    log_info "Testing Step 4: Frontend + Backend..."
    
    if go build -o /tmp/test-step4 ./cmd/step4 2>/dev/null; then
        log_success "Step 4 builds successfully"
        rm -f /tmp/test-step4
    else
        log_error "Step 4 build failed"
        return 1
    fi
}

# Test Step 5: Hallucination Demo
test_step5() {
    log_info "Testing Step 5: Hallucination Demo..."
    
    if ! check_api_key; then return 0; fi
    
    if go build -o /tmp/test-step5 ./cmd/step5 2>/dev/null; then
        log_success "Step 5 builds successfully"
        rm -f /tmp/test-step5
    else
        log_error "Step 5 build failed"
        return 1
    fi
}

# Test Step 6: Manual Tool Call
test_step6() {
    log_info "Testing Step 6: Manual Tool Call..."
    
    if ! check_api_key; then return 0; fi
    
    if go build -o /tmp/test-step6 ./cmd/step6 2>/dev/null; then
        log_success "Step 6 builds successfully"
        rm -f /tmp/test-step6
    else
        log_error "Step 6 build failed"
        return 1
    fi
}

# Test Step 7: API Tool Calling
test_step7() {
    log_info "Testing Step 7: API Tool Calling..."
    
    if ! check_api_key; then return 0; fi
    
    if go build -o /tmp/test-step7 ./cmd/step7 2>/dev/null; then
        log_success "Step 7 builds successfully"
        rm -f /tmp/test-step7
    else
        log_error "Step 7 build failed"
        return 1
    fi
}

# Test Step 8: Multi-Tool Agent
test_step8() {
    log_info "Testing Step 8: Multi-Tool Agent..."
    
    if ! check_api_key; then return 0; fi
    
    if go build -o /tmp/test-step8 ./cmd/step8 2>/dev/null; then
        log_success "Step 8 builds successfully"
        rm -f /tmp/test-step8
    else
        log_error "Step 8 build failed"
        return 1
    fi
}

# Test Step 9: Agentic Loop
test_step9() {
    log_info "Testing Step 9: Agentic Loop..."
    
    if ! check_api_key; then return 0; fi
    
    if go build -o /tmp/test-step9 ./cmd/step9 2>/dev/null; then
        log_success "Step 9 builds successfully"
        rm -f /tmp/test-step9
    else
        log_error "Step 9 build failed"
        return 1
    fi
}

# Test Step 10: MCP Server
test_step10() {
    log_info "Testing Step 10: MCP Server..."
    
    if go build -o /tmp/test-step10 ./cmd/step10 2>/dev/null; then
        log_success "Step 10 builds successfully"
        rm -f /tmp/test-step10
    else
        log_error "Step 10 build failed"
        return 1
    fi
}

# Test Step 11: MCP Client
test_step11() {
    log_info "Testing Step 11: MCP Client..."
    
    if go build -o /tmp/test-step11 ./cmd/step11 2>/dev/null; then
        log_success "Step 11 builds successfully"
        rm -f /tmp/test-step11
    else
        log_error "Step 11 build failed"
        return 1
    fi
}

# Test Step 12: Multi-Tool MCP
test_step12() {
    log_info "Testing Step 12: Multi-Tool MCP..."
    
    if go build -o /tmp/test-step12 ./cmd/step12 2>/dev/null; then
        log_success "Step 12 builds successfully"
        rm -f /tmp/test-step12
    else
        log_error "Step 12 build failed"
        return 1
    fi
}

# Test Step 13: MCP + LLM
test_step13() {
    log_info "Testing Step 13: MCP + LLM..."
    
    if ! check_api_key; then return 0; fi
    
    if go build -o /tmp/test-step13 ./cmd/step13 2>/dev/null; then
        log_success "Step 13 builds successfully"
        rm -f /tmp/test-step13
    else
        log_error "Step 13 build failed"
        return 1
    fi
}

# Test Step 14: Multi-Server MCP
test_step14() {
    log_info "Testing Step 14: Multi-Server MCP..."
    
    if ! check_api_key; then 
        log_skip "Step 14 requires DEEPSEEK_API_KEY"
        return 0
    fi
    
    local all_builds=true
    
    if ! go build -o /tmp/test-step14-weather ./cmd/step14-weather 2>/dev/null; then
        log_error "Step 14 weather server build failed"
        all_builds=false
    fi
    
    if ! go build -o /tmp/test-step14-calc ./cmd/step14-calc 2>/dev/null; then
        log_error "Step 14 calc server build failed"
        all_builds=false
    fi
    
    if ! go build -o /tmp/test-step14-contacts ./cmd/step14-contacts 2>/dev/null; then
        log_error "Step 14 contacts server build failed"
        all_builds=false
    fi
    
    if ! go build -o /tmp/test-step14 ./cmd/step14 2>/dev/null; then
        log_error "Step 14 main client build failed"
        all_builds=false
    fi
    
    if $all_builds; then
        log_success "Step 14 all components build successfully"
    fi
    
    rm -f /tmp/test-step14-*
}

# Test Step 15: Remote MCP via HTTP
test_step15() {
    log_info "Testing Step 15: Remote MCP via HTTP..."
    
    if ! check_api_key; then 
        log_skip "Step 15 requires DEEPSEEK_API_KEY"
        return 0
    fi
    
    local all_builds=true
    
    if ! go build -o /tmp/test-step15-weather-http ./cmd/step15-weather-http 2>/dev/null; then
        log_error "Step 15 HTTP weather server build failed"
        all_builds=false
    fi
    
    if ! go build -o /tmp/test-step15 ./cmd/step15 2>/dev/null; then
        log_error "Step 15 main client build failed"
        all_builds=false
    fi
    
    if $all_builds; then
        log_success "Step 15 all components build successfully"
    fi
    
    rm -f /tmp/test-step15*
}

# Run all tests
run_all_tests() {
    echo -e "${BLUE}========================================${NC}"
    echo -e "${BLUE}  AI Chatbot Tutorial Test Suite${NC}"
    echo -e "${BLUE}========================================${NC}"
    echo ""
    
    # Build tests
    log_info "Running build tests..."
    echo ""
    
    test_step1
    test_step2
    test_step3
    test_step4
    test_step5
    test_step6
    test_step7
    test_step8
    test_step9
    test_step10
    test_step11
    test_step12
    test_step13
    test_step14
    test_step15
    
    echo ""
    echo -e "${BLUE}========================================${NC}"
    echo -e "${BLUE}  Test Summary${NC}"
    echo -e "${BLUE}========================================${NC}"
    echo -e "${GREEN}Passed:  $TESTS_PASSED${NC}"
    echo -e "${RED}Failed:  $TESTS_FAILED${NC}"
    echo -e "${YELLOW}Skipped: $TESTS_SKIPPED${NC}"
    echo ""
    
    if [ $TESTS_FAILED -eq 0 ]; then
        echo -e "${GREEN}All tests completed successfully!${NC}"
        exit 0
    else
        echo -e "${RED}Some tests failed!${NC}"
        exit 1
    fi
}

# Run specific step test
run_single_test() {
    local step=$1
    
    echo -e "${BLUE}========================================${NC}"
    echo -e "${BLUE}  Testing Step $step${NC}"
    echo -e "${BLUE}========================================${NC}"
    echo ""
    
    case $step in
        1|step1) test_step1 ;;
        2|step2) test_step2 ;;
        3|step3) test_step3 ;;
        4|step4) test_step4 ;;
        5|step5) test_step5 ;;
        6|step6) test_step6 ;;
        7|step7) test_step7 ;;
        8|step8) test_step8 ;;
        9|step9) test_step9 ;;
        10|step10) test_step10 ;;
        11|step11) test_step11 ;;
        12|step12) test_step12 ;;
        13|step13) test_step13 ;;
        14|step14) test_step14 ;;
        15|step15) test_step15 ;;
        *)
            echo -e "${RED}Unknown step: $step${NC}"
            echo "Usage: $0 [step_number]"
            exit 1
            ;;
    esac
    
    echo ""
    
    if [ $TESTS_FAILED -eq 0 ]; then
        echo -e "${GREEN}Test passed!${NC}"
        exit 0
    else
        echo -e "${RED}Test failed!${NC}"
        exit 1
    fi
}

# Main
main() {
    if [ $# -eq 0 ]; then
        run_all_tests
    else
        run_single_test "$1"
    fi
}

main "$@"

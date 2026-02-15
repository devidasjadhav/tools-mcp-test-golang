# Test Scripts

This directory contains automated test scripts for the AI Chatbot Tutorial.

## Available Scripts

### 1. `smoke-test.sh` - Quick Compilation Check
Fastest test - only checks if all code compiles.

```bash
./scripts/smoke-test.sh
```

**What it does:**
- Compiles all 15 steps
- Compiles internal packages
- No runtime tests (no API calls)

**Time:** ~10-20 seconds  
**Use case:** CI/CD, pre-commit checks

---

### 2. `test-all.sh` - Comprehensive Build Tests
Tests compilation of all steps with detailed output.

```bash
# Test all steps
./scripts/test-all.sh

# Test specific step
./scripts/test-all.sh step7
./scripts/test-all.sh 14
```

**What it does:**
- Builds each step individually
- Reports success/failure for each
- Skips AI-dependent tests if no API key

**Time:** ~20-30 seconds  
**Use case:** Verifying all steps build correctly

---

### 3. `test-step14.sh` - Step 14 Integration Test
Full integration test for multi-server MCP setup.

```bash
export DEEPSEEK_API_KEY=your_key_here
./scripts/test-step14.sh
```

**What it does:**
- Builds all Step 14 binaries
- Starts weather, calc, and contacts servers
- Tests MCP protocol communication
- Starts main client
- Tests web interface
- Runs quick chat integration test

**Time:** ~30-60 seconds  
**Use case:** Verifying Step 14 works end-to-end

**Requirements:**
- DEEPSEEK_API_KEY must be set
- curl must be installed
- Ports 8081, 8082, 8083, 8786 must be free

---

### 4. `test-step15.sh` - Step 15 Integration Test
Full integration test for HTTP-based MCP.

```bash
export DEEPSEEK_API_KEY=your_key_here
./scripts/test-step15.sh
```

**What it does:**
- Builds Step 15 binaries
- Starts HTTP weather server
- Tests HTTP endpoints (/health, /tools, /tools/get_weather)
- Starts remote MCP client
- Tests chat functionality
- Tests multiple cities

**Time:** ~30-60 seconds  
**Use case:** Verifying Step 15 HTTP transport works

**Requirements:**
- DEEPSEEK_API_KEY must be set
- curl must be installed
- Ports 8081, 8787 must be free

---

### 5. `test-step16.sh` - Step 16 Integration Test
Full integration test for modern streamable HTTP MCP (MCP 2025-11-05).

```bash
./scripts/test-step16.sh
```

**What it does:**
- Builds Step 16 streamable HTTP server
- Tests health endpoint with spec version
- Tests /tools endpoint
- Tests MCP JSON-RPC methods:
  - `initialize` - Session initialization
  - `tools/list` - List available tools
  - `tools/call` - Execute tool calls
- Tests session management via headers
- Tests multiple cities
- Demonstrates advantages over legacy SSE

**Time:** ~30 seconds  
**Use case:** Verifying modern streamable HTTP transport

**Requirements:**
- curl must be installed
- Port 8888 must be free
- No API key needed (uses built-in weather tool)

**Key Differences from Step 15:**
- Single `/mcp` endpoint vs two endpoints (`/sse` + `/messages`)
- Standard HTTP POST vs persistent SSE connection
- Easier authentication (headers per request)
- Better CDN/proxy compatibility

---

## Test Matrix

| Script | Compilation | Runtime | API Calls | Time | Step |
|--------|------------|---------|-----------|------|------|
| smoke-test.sh | ✓ | ✗ | ✗ | ~15s | All |
| test-all.sh | ✓ | ✗ | ✗ | ~30s | All |
| test-step14.sh | ✓ | ✓ | ✓ | ~60s | 14 |
| test-step15.sh | ✓ | ✓ | ✓ | ~60s | 15 |
| test-step16.sh | ✓ | ✓ | ✗ | ~30s | 16 |
| test-step18.sh | ✓ | ✓ | ✓ | ~45s | 18 |

---

### 6. `test-step18.sh` - Step 18 Security Test
Full security testing for authentication and rate limiting.

```bash
./scripts/test-step18.sh
```

**What it does:**
- Builds Step 18 secured server
- Starts authentication server
- Tests JWT token generation
- Tests API key authentication
- Tests rate limiting (65 requests to trigger limit)
- Tests audit logging
- Validates protected endpoints
- Tests multiple user sessions

**Time:** ~45 seconds  
**Use case:** Verifying authentication, rate limiting, and audit logging

**Requirements:**
- curl must be installed
- Port 7860 must be free
- No API key needed (uses demo key)

**Security Tests:**
- Valid token generation
- Invalid user ID rejection
- Unauthorized request blocking (401)
- Invalid token rejection
- Rate limit enforcement (60 req/min)
- Audit log structure validation
- Multi-user token isolation

---

## Usage Examples

### Before Committing
```bash
# Quick check
./scripts/smoke-test.sh

# More thorough
./scripts/test-all.sh
```

### Testing Specific Steps
```bash
# Test only step 7
./scripts/test-all.sh step7

# Test step 14 with full integration
export DEEPSEEK_API_KEY=xxx
./scripts/test-step14.sh
```

### CI/CD Pipeline
```bash
#!/bin/bash
# Add to .github/workflows/test.yml or similar

# Step 1: Smoke test (fast fail)
./scripts/smoke-test.sh

# Step 2: Full build test
./scripts/test-all.sh

# Step 3: Integration tests (optional, requires API key)
if [ -n "$DEEPSEEK_API_KEY" ]; then
    ./scripts/test-step14.sh
    ./scripts/test-step15.sh
fi
```

---

## Troubleshooting

### "Port already in use"
Kill any running processes:
```bash
pkill -f step14
pkill -f step15
```

### "DEEPSEEK_API_KEY not set"
Set your API key:
```bash
export DEEPSEEK_API_KEY=your_key_here
```

Get one at: https://platform.deepseek.com

### Build failures
Make sure all dependencies are installed:
```bash
go mod download
go mod verify
```

### Test timeouts
Increase timeout in the test scripts by editing the `TIMEOUT` variable.

---

## Exit Codes

All scripts follow standard Unix exit codes:
- `0` - All tests passed
- `1` - One or more tests failed

This makes them suitable for use in CI/CD pipelines.

---

## Adding New Tests

To add tests for future steps (Step 16+):

1. Create `test-step16.sh` following the pattern of existing tests
2. Add test function to `test-all.sh`:
   ```bash
   test_step16() {
       log_info "Testing Step 16: Database..."
       if go build -o /tmp/test-step16 ./cmd/step16 2>/dev/null; then
           log_success "Step 16 builds successfully"
       else
           log_error "Step 16 build failed"
       fi
   }
   ```
3. Call it in `run_all_tests()`
4. Update this README

---

## Notes

- All scripts automatically clean up processes on exit (via trap)
- Temporary files are created in `/tmp/` and cleaned up
- Tests are designed to be non-destructive
- API-dependent tests are skipped if DEEPSEEK_API_KEY is not set

# Project Roadmap & Future Plans

**Current Status:** Steps 1-16 Complete (Modern Streamable HTTP)  
**Last Updated:** February 2026

---

## Overview

This roadmap extends the AI Chatbot tutorial with production-ready features and advanced agent capabilities. Each phase builds incrementally on previous work.

---

## Phase 1: Enhanced MCP Transport (Steps 15-16) ✅ COMPLETE

**Goal:** Enable remote MCP servers over HTTP

**Status:** ✅ COMPLETE - Both legacy and modern HTTP transports implemented

### Step 15: Legacy HTTP+SSE Transport ⚠️ DEPRECATED

**Status:** Deprecated as of March 2025 - Use Step 16 instead

**Implementation:**
- Two endpoints: `/sse` (listen) + `/messages` (send)
- Long-lived persistent connections
- More complex to secure and scale

**Files:**
- `cmd/step15-weather-http/` - HTTP weather server
- `cmd/step15/` - Remote MCP client
- `internal/mcp/sse_transport.go` - SSE transport

### Step 16: Modern Streamable HTTP Transport ✅ RECOMMENDED

**Status:** Current standard (MCP 2025-11-05)

**Implementation:**
- **Single endpoint:** `/mcp` (vs two in legacy)
- **Standard HTTP:** POST requests with JSON-RPC
- **Easier auth:** Headers on every request
- **Better scaling:** Stateless design works with CDNs

**Files:**
- `cmd/step16-mcp-http/` - Streamable HTTP server
- `internal/mcp/streamable_http.go` - Reusable transport

**Endpoints:**
- `POST /mcp` - MCP JSON-RPC endpoint
- `GET /health` - Health check
- `GET /tools` - List tools

### Comparison

| Feature | Legacy (Step 15) | Modern (Step 16) |
|---------|------------------|------------------|
| Endpoints | 2 (/sse, /messages) | 1 (/mcp) |
| Connection | Long-lived | Independent requests |
| Security | Harder (always-on) | Easier (per-request auth) |
| Status | Deprecated (Mar 2025) | ✅ Recommended |

### Usage (Step 16 - Modern)
```bash
# Start streamable HTTP server
go run ./cmd/step16-mcp-http

# Test with curl
curl -X POST http://localhost:8080/mcp \
  -H "Content-Type: application/json" \
  -d '{
    "jsonrpc": "2.0",
    "id": 1,
    "method": "tools/call",
    "params": {
      "name": "get_weather",
      "arguments": {"city": "London"}
    }
  }'
```

**Effort:** 2-3 days ✅  
**Completed:** February 2026

---

## Phase 2: Database Persistence (Step 17)

**Goal:** Persistent storage for conversations and caching

### Database Schema

```sql
-- internal/db/schema.sql
CREATE TABLE conversations (
    id TEXT PRIMARY KEY,
    user_id TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE messages (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    conversation_id TEXT,
    role TEXT, -- 'user', 'assistant', 'tool'
    content TEXT,
    tool_calls TEXT, -- JSON
    timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE tool_cache (
    tool_name TEXT,
    args_hash TEXT,
    result TEXT,
    expires_at TIMESTAMP,
    PRIMARY KEY (tool_name, args_hash)
);
```

**Key Components:**
- SQLite wrapper with conversation CRUD
- Tool result caching with TTL
- Message history persistence

**Files:**
- `internal/db/db.go`
- `internal/db/schema.sql`
- `cmd/step16/main.go` (with persistence)

**Success Criteria:**
- [ ] Conversations persist across restarts
- [ ] Weather results cached for 10 minutes
- [ ] Can resume previous chat sessions

**Effort:** 2-3 days  
**Dependencies:** None

---

## Phase 3: Authentication & Security (Step 17)

**Goal:** Production-ready security

### Implementation

```go
// internal/auth/middleware.go
func JWTMiddleware(secretKey string) gin.HandlerFunc

// internal/auth/apikeys.go
type APIKey struct {
    Key         string
    UserID      string
    RateLimit   int        // requests per minute
    Permissions []string   // allowed tools
}

// internal/middleware/ratelimit.go
func RateLimiter(requestsPerMinute int) gin.HandlerFunc
```

**Key Components:**
- JWT token validation middleware
- API key store with permissions
- Token bucket rate limiting
- Audit logging

**Files:**
- `internal/auth/middleware.go`
- `internal/auth/apikeys.go`
- `internal/middleware/ratelimit.go`
- `cmd/step17/main.go` (secured version)

**Success Criteria:**
- [ ] JWT required for all API access
- [ ] Rate limits enforced per key
- [ ] Unauthorized requests return 401/403
- [ ] All tool calls logged

**Effort:** 2-3 days  
**Dependencies:** Phase 2 (for user sessions)

---

## Phase 4: Streaming Responses (Step 18)

**Goal:** Real-time streaming UX

### Implementation

```go
// internal/ai/streaming.go
func (c *Client) ChatStreaming(
    ctx context.Context, 
    messages []Message, 
    callback func(chunk string)
) error

// internal/web/websocket.go
func HandleWebSocket(c *gin.Context)
```

**Key Components:**
- OpenAI streaming API integration
- WebSocket upgrader for bidirectional comms
- Frontend token-by-token display
- Tool execution progress indicators

**Files:**
- `internal/ai/streaming.go`
- `internal/web/websocket.go`
- `cmd/step18/static/chat.js` (WebSocket client)
- `cmd/step18/main.go`

**Success Criteria:**
- [ ] LLM responses stream token-by-token
- [ ] WebSocket connections stay alive
- [ ] Tool progress shown in real-time
- [ ] Graceful fallback to non-streaming

**Effort:** 3-4 days  
**Dependencies:** None

---

## Phase 5: Additional MCP Servers (Step 19)

**Goal:** Rich tool ecosystem with real-world APIs

### Planned Servers

**News Server** (`cmd/step19-news/`)
- Tools: `get_top_headlines()`, `search_news(query)`, `get_sources()`
- API: NewsAPI (newsapi.org) - free tier

**Stock Server** (`cmd/step19-stocks/`)
- Tools: `get_stock_price(symbol)`, `get_history(symbol, period)`
- API: Alpha Vantage (alphavantage.co) - free tier

**Translation Server** (`cmd/step19-translate/`)
- Tools: `translate_text(text, target_lang)`, `detect_language(text)`
- API: LibreTranslate (libretranslate.com) - self-hostable

**File System Server** (`cmd/step19-files/`)
- Tools: `read_file(path)`, `write_file(path, content)`, `list_directory(path)`
- Security: Restricted to specific directories only

**Success Criteria:**
- [ ] Each server implements MCP correctly
- [ ] Mix-and-match with Step 14 client
- [ ] Real data from external APIs
- [ ] Proper error handling

**Effort:** 4-5 days  
**Dependencies:** Phase 1 (optional, for remote deployment)

---

## Phase 6: Advanced Agent Patterns (Step 20)

**Goal:** Sophisticated autonomous behaviors

### Implementation

```go
// internal/agent/planner.go
type Plan struct {
    Goal      string
    Steps     []Step
    DependsOn map[int][]int // step dependencies
}
func (p *Planner) CreatePlan(query string) (*Plan, error)

// internal/agent/executor.go
func (e *Executor) ExecuteParallel(ctx context.Context, tools []ToolCall) ([]Result, error)

// internal/agent/recovery.go
type RecoveryStrategy interface {
    Recover(ctx context.Context, err Error) (Action, error)
}

// internal/agent/hitl.go
func (a *Agent) RequestConfirmation(ctx context.Context, action Action) (bool, error)
```

**Key Components:**
- Query → sub-goals decomposition
- Parallel execution of independent tools
- Automatic retry with exponential backoff
- Human confirmation for expensive/destructive ops

**Files:**
- `internal/agent/planner.go`
- `internal/agent/executor.go`
- `internal/agent/recovery.go`
- `internal/agent/hitl.go`
- `cmd/step20/main.go`

**Success Criteria:**
- [ ] Complex queries broken into sub-tasks
- [ ] Independent tools execute in parallel
- [ ] Failed operations retry automatically
- [ ] Expensive ops require confirmation

**Effort:** 5-7 days  
**Dependencies:** Phase 2, Phase 4

---

## Phase 7: Production Readiness

**Goal:** Deploy to production environments

### Implementation

**Docker Support**
- `Dockerfile` - Multi-stage build
- `docker-compose.yml` - Local orchestration
- `.dockerignore` - Optimize build context

**Kubernetes**
- `k8s/deployment.yaml` - App deployment
- `k8s/service.yaml` - Service exposure
- `k8s/secret.yaml` - API keys management

**Observability**
- `internal/health/health.go` - /health, /ready endpoints
- `internal/logger/logger.go` - Structured JSON logging
- `internal/metrics/metrics.go` - Prometheus metrics

**Configuration**
- Environment-based config
- Secret management
- Feature flags

**Success Criteria:**
- [ ] Docker image builds and runs
- [ ] docker-compose up starts all services
- [ ] Kubernetes deployment successful
- [ ] Health checks responding 200
- [ ] Metrics exposed on /metrics
- [ ] Logs structured and searchable

**Effort:** 3-4 days  
**Dependencies:** Phase 1 (SSE), Phase 2 (DB), Phase 3 (Auth)

---

## Implementation Timeline

| Phase | Description | Effort | Priority | Dependencies |
|-------|-------------|--------|----------|--------------|
| 15 | SSE Transport | 2-3 days | High | - |
| 16 | Database | 2-3 days | High | - |
| 17 | Authentication | 2-3 days | Medium | 16 |
| 18 | Streaming | 3-4 days | Medium | - |
| 19 | More Servers | 4-5 days | Medium | 15 (opt) |
| 20 | Advanced Agents | 5-7 days | Low | 16, 18 |
| 7 | Production | 3-4 days | Medium | 15, 16, 17 |

**Total:** 21-29 days (4-6 weeks with 1 developer)

---

## Code Reuse Strategy

When implementing future phases, prioritize:

| Component | Current Location | Reuse In |
|-----------|------------------|----------|
| Tool Registry | `internal/tools/registry.go` | All steps |
| MCP Client | `internal/mcp/client.go` | Steps 15-20 |
| AI Client | `internal/ai/client.go` | All steps |
| Config | `internal/config/config.go` | All steps |
| Weather Tool | `cmd/step14-weather/` | Step 19 (enhance) |
| Calculator | `cmd/step14-calc/` | Step 19 (reuse) |
| Startup Script | `start-step14.sh` | Steps 15-20 |

---

## Testing Strategy

### Per-Phase Testing

1. **Unit Tests**: `go test ./internal/...`
2. **Build Test**: `go build ./cmd/stepN`
3. **Integration**: Run and verify functionality
4. **Regression**: Previous steps still work

### Acceptance Criteria Template

```markdown
- [ ] Feature works as specified
- [ ] Unit tests pass (>80% coverage)
- [ ] Integration tests pass
- [ ] Documentation updated
- [ ] Previous steps not broken
```

---

## Current Assignments

| Phase | Assigned | Status | Start | Target |
|-------|----------|--------|-------|--------|
| 15 - SSE Transport | - | Not Started | - | - |
| 16 - Database | - | Not Started | - | - |
| 17 - Authentication | - | Not Started | - | - |
| 18 - Streaming | - | Not Started | - | - |
| 19 - More Servers | - | Not Started | - | - |
| 20 - Advanced Agents | - | Not Started | - | - |
| 7 - Production | - | Not Started | - | - |

---

## Open Questions

1. **Database**: SQLite (simplicity) or PostgreSQL (production)?
2. **Auth**: Self-implemented or Auth0/Clerk?
3. **Deployment**: Self-hosted or cloud-managed?
4. **Monitoring**: Prometheus/Grafana or cloud-native?
5. **Rate Limits**: Free/paid tier structure?

---

*This plan is a living document. Update as priorities shift and work progresses.*

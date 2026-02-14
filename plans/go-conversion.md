# Go Conversion Plan: AI Chatbot → AI Agent Tutorial

## Overview

Convert the Python-based tutorial (13 steps) to a Go implementation with:
- Single binary per stage (using Go's compile-to-binary capability)
- Each stage as a new git branch
- STATUS.md file tracking progress

---

## Technology Stack Decisions

### LLM API Client
**Choice:** Direct HTTP client with OpenAI-compatible API (Groq uses OpenAI format)
- Simpler, fewer dependencies
- Full control over request/response handling
- No external SDK dependency risk

### Web Framework (replacing FastAPI + Gradio)
**Choice:** Gin (`github.com/gin-gonic/gin`)
- Most popular, well-documented
- Built-in JSON validation, middleware support
- Large ecosystem for extensions

### Chat UI (replacing Gradio)
**Choice:** HTMX + Go Templates
- Modern, minimal JavaScript
- WebSocket support for real-time updates
- Fits Go's server-side rendering paradigm
- Single binary (templates embedded with `embed` package)

### MCP (Model Context Protocol)
**Choice:** Official Go SDK (`github.com/modelcontextprotocol/go-sdk`)
- Official SDK maintained by MCP team + Google
- Full spec compliance
- Active development (v1.2.0 released 2025-06-18)

---

## Project Structure

```
c6-api-2/
├── cmd/
│   ├── step1/           # Simple echo chat
│   ├── step2/           # Chat with Groq AI
│   ├── step3/           # REST API backend
│   ├── step4/           # Frontend + Backend
│   ├── step5/           # Hallucination demo
│   ├── step6/           # Manual tool calling
│   ├── step7/           # API tool calling
│   ├── step8/           # Multi-tool agent
│   ├── step9/           # Agentic loop
│   ├── step10/          # MCP server
│   ├── step11/          # MCP client
│   ├── step12/          # Multi-tool MCP server
│   └── step13/          # Full MCP + LLM integration
├── internal/
│   ├── ai/              # AI client abstraction
│   ├── tools/           # Tool implementations
│   ├── mcp/             # MCP utilities
│   └── web/             # Shared web components
├── web/
│   ├── templates/       # HTML templates
│   └── static/          # CSS, JS
├── docs/
│   ├── user-guide.md
│   ├── technical-docs.md
│   └── issues-solutions.md
├── STATUS.md
├── README.md (Go version)
├── go.mod
└── go.sum
```

---

## Implementation Tasks

### Phase 0: Project Initialization

**Task 0.1: Initialize Go module and git**
- Create `go.mod` with module name `c6-api-2`
- Initialize git repo with main branch
- Create initial STATUS.md

**Task 0.2: Create shared infrastructure**
- `internal/ai/client.go` - AI client interface and Groq implementation
- `internal/tools/weather.go` - Mock weather tool
- `internal/tools/calculator.go` - Calculator tool
- `internal/tools/contacts.go` - Mock contacts tool
- `internal/web/templates.go` - Template rendering utilities

---

### Phase 1: Chatbot Basics (Steps 1-4)

#### Step 1: Hello Chat (Simple Echo)
**Branch:** `step1-hello-chat`

**Files:**
- `cmd/step1/main.go` - Gin server with echo endpoint
- `web/templates/chat.html` - Simple chat UI

**Features:**
- HTTP server on :7860
- Echo back user messages
- Basic HTML form with HTMX for dynamic updates

**Learning Goal:** Go web server basics, template rendering

---

#### Step 2: Add AI (Groq Integration)
**Branch:** `step2-add-ai`

**Files:**
- `cmd/step2/main.go` - Server with Groq integration
- `internal/ai/groq.go` - Groq client implementation

**Features:**
- Connect to Groq API
- Chat endpoint that calls LLM
- Request/response (keep simple, no streaming for MVP)

**Learning Goal:** External API integration

---

#### Step 3: REST API Backend
**Branch:** `step3-rest-api`

**Files:**
- `cmd/step3/main.go` - REST API server

**Features:**
- POST /chat endpoint
- GET /models endpoint
- OpenAPI documentation at /docs

**Learning Goal:** RESTful API design, documentation

---

#### Step 4: Frontend + Backend
**Branch:** `step4-frontend-backend`

**Files:**
- `cmd/step4/backend/main.go` - API server
- `cmd/step4/frontend/main.go` - Frontend server

**Features:**
- Backend on :8000, Frontend on :7860
- Frontend calls backend API
- CORS configuration

**Learning Goal:** Microservices architecture, frontend-backend separation

---

### Phase 2: Tool Calling (Steps 5-9)

#### Step 5: See the Problem (Hallucination)
**Branch:** `step5-hallucination`

**Files:**
- `cmd/step5/main.go` - Demo server

**Features:**
- Ask real-time questions (current time, weather, etc.)
- Show LLM confidently hallucinating

**Learning Goal:** LLM limitations, why tools are needed

---

#### Step 6: Manual Tool Calling
**Branch:** `step6-manual-tool`

**Files:**
- `cmd/step6/main.go`
- `internal/tools/parser.go` - JSON parsing from LLM output

**Features:**
- Force JSON output via system prompt
- Parse JSON to extract function calls
- Execute weather function
- Return grounded response

**Learning Goal:** Structured output, manual parsing

---

#### Step 7: Proper Tool Calling API
**Branch:** `step7-tool-api`

**Files:**
- `cmd/step7/main.go`
- `internal/ai/tools.go` - Tool definition helpers

**Features:**
- Define tools using JSON Schema
- Use Groq's native tool calling
- Handle tool_call responses

**Learning Goal:** Native tool calling, JSON Schema definitions

---

#### Step 8: Multi-Tool Agent
**Branch:** `step8-multi-tool`

**Files:**
- `cmd/step8/main.go`
- `internal/tools/registry.go` - Tool registry

**Features:**
- Three tools: weather, calculator, contacts
- LLM picks appropriate tool
- Direct response when no tool needed

**Learning Goal:** Tool routing, LLM as decision maker

---

#### Step 9: Agentic Loop
**Branch:** `step9-agentic-loop`

**Files:**
- `cmd/step9/main.go`
- `internal/ai/agent.go` - Agent loop implementation

**Features:**
- Full agentic loop: call LLM → execute tools → repeat
- Continue until final answer
- Multi-step reasoning

**Learning Goal:** Core agent architecture

---

### Phase 3: MCP Implementation (Steps 10-13)

#### Step 10: MCP Server
**Branch:** `step10-mcp-server`

**Files:**
- `cmd/step10/main.go`
- `internal/mcp/server.go`

**Dependencies:**
- `github.com/modelcontextprotocol/go-sdk/mcp`

**Features:**
- FastMCP-style pattern
- Auto-generate schemas from Go structs
- Stdio transport

**Learning Goal:** MCP server basics

---

#### Step 11: MCP Client
**Branch:** `step11-mcp-client`

**Files:**
- `cmd/step11/main.go`
- `internal/mcp/client.go`

**Features:**
- Connect to MCP server
- Discover tools via list_tools
- Call tools via call_tool

**Learning Goal:** MCP client, tool discovery

---

#### Step 12: Multi-Tool MCP Server
**Branch:** `step12-mcp-multi`

**Files:**
- `cmd/step12/main.go`

**Features:**
- Three tools on one MCP server
- Compare with step 8 (same tools, less boilerplate)

**Learning Goal:** MCP scalability

---

#### Step 13: Full MCP + LLM Integration
**Branch:** `step13-mcp-llm`

**Files:**
- `cmd/step13/main.go`
- `internal/mcp/adapter.go` - MCP to Groq tool format conversion

**Features:**
- MCP server exposes tools
- MCP client discovers tools
- LLM uses tools in agentic loop
- Production-ready pattern

**Learning Goal:** Complete MCP integration

---

## Documentation Plan

### docs/user-guide.md
- Installation instructions
- Running each step
- Expected outputs
- Troubleshooting

### docs/technical-docs.md
- Architecture decisions
- Code structure
- API specifications
- MCP protocol details

### docs/issues-solutions.md
- Common issues and solutions
- Debugging tips
- Performance considerations

---

## STATUS.md Template

```markdown
# Project Status

## Current Stage
- Branch: [branch name]
- Step: [step number and name]

## Completed Stages
| Step | Branch | Description | Status |
|------|--------|-------------|--------|
| 1 | step1-hello-chat | Echo chat | Complete |

## In Progress
- [ ] Task description

## Next Steps
- Task list

## Notes
- Implementation notes
```

---

## Key Design Decisions

### 1. Single Binary per Stage
Each `cmd/stepX/` is a standalone main package that compiles to a single binary. This means:
- Easy distribution
- No runtime dependencies
- Clear separation between steps

### 2. Shared Internal Packages
Common code in `internal/` reduces duplication:
- DRY principle for AI client, tools, utilities
- Single source of truth for shared logic
- Easy to maintain and test

### 3. Embedded Templates
Use Go 1.16+ `embed` package to include templates in binary:
```go
//go:embed templates/*
var templates embed.FS
```

### 4. Graceful Degradation
- If Groq API unavailable, show informative error
- Environment variable validation on startup
- Clear error messages

---

## Dependencies Summary

```go
// go.mod
module c6-api-2

go 1.22

require (
    github.com/gin-gonic/gin v1.9+
    github.com/modelcontextprotocol/go-sdk latest
)
```

---

## Testing Strategy

MVP with manual testing guide in docs (no full test suite initially)

---

## Execution Order

1. **Initialize project** (Phase 0)
2. **Steps 1-4** (Chatbot basics) - sequential
3. **Steps 5-9** (Tool calling) - sequential, builds on Step 2
4. **Steps 10-13** (MCP) - sequential, builds on Step 9

---

## Estimated Effort

| Phase | Tasks | Est. Time |
|------|-------|-----------|
| 0 | Project setup | 30 min |
| 1 | Steps 1-4 | 2-3 hours |
| 2 | Steps 5-9 | 3-4 hours |
| 3 | Steps 10-13 | 3-4 hours |
| Docs | All documentation | 1 hour |

**Total:** ~10-13 hours
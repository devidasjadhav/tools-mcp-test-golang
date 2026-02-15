# Build Your First AI Chatbot → AI Agent (Go Port)

A step-by-step Go implementation progressing from "Hello World" chatbot to a tool-calling AI agent with MCP (Model Context Protocol). Originally a Python tutorial, this is a Go port following the same pedagogical progression.

**Current State**: Steps 1-14 implemented. MCP architecture complete with multi-server support and real-time weather data.

---

## Setup (Do This First!)

### 1. Install Go

Make sure you have Go 1.21+ installed:
```bash
go version
```

### 2. Get your DeepSeek API key

1. Go to https://platform.deepseek.com
2. Sign up (it's free)
3. Click "API Keys" → "Create API Key"
4. Copy your key

### 3. Set your API key

```bash
export DEEPSEEK_API_KEY=your_key_here
```

### 4. Install dependencies

```bash
go mod download
```

---

## Quick Start

Run any step directly:
```bash
go run ./cmd/step7
```

Or build first, then run:
```bash
go build -o bin/step7 ./cmd/step7
./bin/step7
```

---

## Part 1: Build a Chatbot (Steps 1-4)

### Step 1: Hello Gin

**File:** `cmd/step1/main.go`

This creates a simple chat interface that echoes your messages using Gin web framework.

```bash
go run ./cmd/step1
```

Open http://127.0.0.1:7860 and try typing something!

**What you learned:** Gin makes it easy to create web applications with HTML templates.

---

### Step 2: Add AI

**File:** `cmd/step2/main.go`

Now your chatbot actually thinks! It connects to DeepSeek's AI.

```bash
go run ./cmd/step2
```

Try asking it questions!

**What you learned:** You can connect to AI APIs using the OpenAI Go SDK (compatible with DeepSeek).

---

### Step 3: Create Your Own API

**File:** `cmd/step3/main.go`

Turn your chatbot into a REST API that other apps can use.

```bash
go run ./cmd/step3
```

The API is available at http://localhost:7860/api/chat

**What you learned:** Gin handles JSON APIs with built-in CORS support.

---

### Step 4: Connect Frontend to Backend

**Files:** `cmd/step4/main.go` (backend) + `cmd/step4/static/` (frontend)

Run to see how real apps work with separated frontend and backend.

```bash
go run ./cmd/step4
```

**What you learned:** Real apps have separate frontend and backend that communicate via HTTP.

---

## Part 2: Tool Calling — From Hallucination to Agents (Steps 5-9)

### Step 5: See the Problem — Hallucination

**File:** `cmd/step5/main.go`

Ask the LLM real-time questions it CANNOT know. Watch it confidently make things up.

```bash
go run ./cmd/step5
```

**What you learned:** LLMs predict tokens, they don't verify truth. Hallucination = Uncertainty x Forced Response.

---

### Step 6: Your First Tool Call (The Manual Way)

**File:** `cmd/step6/main.go`

Connect the LLM to a weather function by forcing JSON output through the system prompt.

```bash
go run ./cmd/step6
```

**The flow:**
```
User asks about weather
    → LLM outputs JSON (structured)
    → We parse JSON and call get_weather() (deterministic)
    → We send result back to LLM
    → LLM gives natural language answer (grounded in real data)
```

**What you learned:** You can bridge probabilistic LLMs and deterministic code using structured output. But the manual approach is fragile.

---

### Step 7: Proper Tool Calling with the API

**File:** `cmd/step7/main.go`

Use DeepSeek's built-in tool calling — no manual JSON hacks. Define tools as JSON Schema, let the API handle everything.

```bash
go run ./cmd/step7
```

**What you learned:** Modern APIs support structured tool calling with JSON Schema. This is reliable, standard, and what production systems use.

---

### Step 8: Multi-Tool Agent — The LLM as a Router

**File:** `cmd/step8/main.go`

Give the LLM THREE tools (weather, calculator, contacts). It decides which tool to call based on the question — or answers directly when no tool is needed.

```bash
go run ./cmd/step8
```

**What you learned:** The LLM acts as an intelligent router. It reads tool descriptions and picks the right one. This is the "routing decision" from the lecture.

---

### Step 9: The Agentic Loop — Foundation of AI Agents

**File:** `cmd/step9/main.go`

The core loop behind ALL AI agents: call LLM → execute tools → send results back → repeat until done.

```bash
go run ./cmd/step9
```

**What you learned:** The agentic loop is the foundation of AI Agents, RAG, and MCP. The LLM keeps calling tools until it has enough information to answer.

---

## Part 3: MCP — Model Context Protocol (Steps 10-14)

### Step 10: Your First MCP Server

**File:** `cmd/step10/main.go`

Build a tool server using the official MCP Go SDK. Exposes tools via stdio transport.

```bash
go run ./cmd/step10
```

**What you learned:** MCP is a standard protocol for exposing tools. The Go SDK provides structured communication over stdio.

---

### Step 11: Your First MCP Client

**File:** `cmd/step11/main.go`

Connect to the MCP server, discover available tools, and call them through the protocol.

```bash
go run ./cmd/step11
```

**What you learned:** MCP clients discover tools at runtime. The client never sees the server's code — it uses the protocol. Any client can talk to any server.

---

### Step 12: Multi-Tool MCP Server

**File:** `cmd/step12/main.go`

Three tools (weather, calculator, contacts) in one MCP server. Compare with step 8: same tools, cleaner architecture.

```bash
go run ./cmd/step12
```

**What you learned:** MCP scales effortlessly. Tool registration is clean and type-safe with Go structs.

---

### Step 13: MCP + LLM — The Complete Picture

**File:** `cmd/step13/main.go`

MCP server provides tools, MCP client discovers them, LLM uses them in an agentic loop. This is how Claude Desktop, Cursor, and production AI systems work.

```bash
go run ./cmd/step13
```

**The flow:**
```
MCP server exposes tools (auto-generated schemas)
    → MCP client discovers tools (list_tools)
    → Convert to OpenAI format (MCP schema → OpenAI tool format)
    → LLM decides which tool to call
    → Execute via MCP (call_tool)
    → Send result back to LLM
    → Repeat until final answer
```

**What you learned:** MCP decouples tools from the agent. The agentic loop is identical to step 9 — only the tool source changed. This is the production pattern.

---

### Step 14: Multi-Server MCP Client — Real Weather Data

**Files:** 
- `cmd/step14/main.go` (main client with LLM)
- `cmd/step14-weather/main.go` (weather MCP server - **real-time data**)
- `cmd/step14-calc/main.go` (calculator MCP server)
- `cmd/step14-contacts/main.go` (contacts MCP server)

The capstone: Connect to multiple MCP servers simultaneously, aggregate their tools, and use them through a single LLM-powered interface. Features **real weather data** from Open-Meteo API.

```bash
# Option 1: Use the startup script (starts all servers automatically)
./start-step14.sh

# Option 2: Manual startup (run each in separate terminals)
go run ./cmd/step14-weather  # Terminal 1
go run ./cmd/step14-calc     # Terminal 2
go run ./cmd/step14-contacts # Terminal 3
go run ./cmd/step14          # Terminal 4 (main client)
```

**What you learned:** 
- MCP enables composing multiple specialized servers into a unified tool ecosystem
- Tool namespacing prevents conflicts (`weather_get_weather`, `calc_calculate`, etc.)
- **Real-time weather data**: The weather server fetches actual weather from Open-Meteo (free, no API key required)
- Production systems use multiple specialized servers (one for weather, one for calculations, one for contacts, etc.)

**Weather Server Features:**
- Uses Open-Meteo API (https://open-meteo.com) - free, open-source weather API
- Two-step process: geocode city name → fetch weather by coordinates
- Returns: temperature (°C), conditions, humidity (%), wind speed (km/h)
- Works for any city worldwide
- Example response: "Weather in London, United Kingdom: 5.6°C, Overcast, 52% humidity, 3.9 km/h wind"

---

## Project Architecture

```
c6-api-2/
├── cmd/                    # Individual step programs
│   ├── step1/             # Hello Gin
│   ├── step2/             # AI integration
│   ├── step3/             # REST API
│   ├── step4/             # Frontend + Backend
│   ├── step5/             # Hallucination demo
│   ├── step6/             # Manual tool calling
│   ├── step7/             # API tool calling
│   ├── step8/             # Multi-tool routing
│   ├── step9/             # Agentic loop
│   ├── step10/            # MCP server
│   ├── step11/            # MCP client
│   ├── step12/            # Multi-tool MCP
│   ├── step13/            # MCP + LLM
│   ├── step14/            # Multi-server client
│   ├── step14-weather/    # MCP weather server (real API)
│   ├── step14-calc/       # MCP calculator server
│   └── step14-contacts/   # MCP contacts server
├── internal/              # Internal packages
│   ├── ai/               # AI client (OpenAI SDK wrapper)
│   ├── config/           # Configuration management
│   ├── mcp/              # MCP utilities
│   ├── tools/            # Tool definitions and registry
│   └── web/              # Web server utilities
├── bin/                  # Compiled binaries (created on build)
├── go.mod                # Go module definition
└── README.md             # This file
```

---

## What You Built

```
Part 1: Chatbot
  Step 1:  Gin (echo bot)
  Step 2:  Gin → DeepSeek AI
  Step 3:  REST API → DeepSeek AI
  Step 4:  Frontend → REST API → DeepSeek AI

Part 2: Tool Calling
  Step 5:  See hallucination (the problem)
  Step 6:  Manual tool call (JSON parsing — fragile)
  Step 7:  API tool calling (JSON Schema — reliable)
  Step 8:  Multi-tool routing (LLM picks the right tool)
  Step 9:  Agentic loop (autonomous multi-step reasoning)

Part 3: MCP (Model Context Protocol)
  Step 10: MCP server (standardized tool exposure via stdio)
  Step 11: MCP client (tool discovery + calling)
  Step 12: Multi-tool MCP server (scalable architecture)
  Step 13: MCP + LLM agentic loop (production-ready)
  Step 14: Multi-server MCP with real-time weather data
```

---

## Build Commands

```bash
# Build a specific step
go build -o bin/step1 ./cmd/step1

# Build all steps
for i in {1..9}; do go build -o bin/step$i ./cmd/step$i; done

# Build step 14 (requires building server binaries first)
go build -o bin/step14-weather ./cmd/step14-weather
go build -o bin/step14-calc ./cmd/step14-calc
go build -o bin/step14-contacts ./cmd/step14-contacts
go build -o bin/step14 ./cmd/step14

# Or use the rebuild flag
./start-step14.sh --rebuild
```

---

## Testing

```bash
# Run all tests
go test ./...

# Run tests for a specific package
go test ./internal/tools

# Run with verbose output
go test -v ./...

# Run with coverage
go test -cover ./...
```

---

## Quick Fixes

**"go: module not found"** → Run: `go mod download`

**"API key error"** → Run: `export DEEPSEEK_API_KEY=your_key_here`

**"Port already in use"** → Kill existing processes: `pkill -f step` or change PORT env var: `export PORT=8080`

**Step 14 startup issues** → Use the startup script: `./start-step14.sh --rebuild`

---

## Future Plans

Potential enhancements and next steps for this project:

### Step 15: Remote MCP Servers via SSE
- Add support for Server-Sent Events (SSE) transport
- Run MCP servers as independent HTTP services
- Enable remote tool servers (cloud-hosted, microservices)

### Step 16: Database Integration
- Add SQLite/PostgreSQL persistence layer
- Conversation history and user sessions
- Persistent tool state and caching

### Step 17: Authentication & Security
- JWT token-based authentication
- API key management
- Rate limiting and request throttling

### Step 18: Streaming Responses
- Real-time streaming from LLM
- Progressive tool execution updates
- Better UX for long-running operations

### Step 19: Additional MCP Servers
- **News Server**: Current news via NewsAPI
- **Stock Server**: Real-time stock prices
- **Translation Server**: Multi-language support
- **File System Server**: Read/write local files safely

### Step 20: Advanced Agent Patterns
- Multi-step planning with sub-goals
- Parallel tool execution
- Error recovery and retry logic
- Human-in-the-loop confirmation

### Production Readiness
- Docker containerization
- Kubernetes deployment manifests
- Health checks and monitoring
- Structured logging with slog

---

## Technology Stack

- **Language**: Go 1.21+
- **Web Framework**: Gin (github.com/gin-gonic/gin)
- **AI SDK**: OpenAI Go SDK v3 (github.com/openai/openai-go) - compatible with DeepSeek
- **Config**: Environment variables via caarlos0/env
- **Templates**: html/template with embed.FS
- **MCP**: github.com/modelcontextprotocol/go-sdk
- **Weather API**: Open-Meteo (https://open-meteo.com) - free, no API key required

---

## Differences from Python Original

The original tutorial uses Python with Gradio + FastAPI + Groq. This Go port:
- Uses Gin instead of Gradio + FastAPI
- Uses OpenAI Go SDK instead of Groq Python client
- Targets DeepSeek API instead of Groq
- Compiles to standalone binaries (no pip/venv)
- Uses environment variables exclusively (no .env files)
- Uses embedded templates for self-contained binaries
- Features real-time weather data in Step 14

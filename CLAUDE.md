# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

A step-by-step Go implementation of an AI chatbot tutorial that progresses from "Hello World" to tool-calling AI agents with MCP (Model Context Protocol). Each step is a self-contained program demonstrating a specific concept.

Originally a Python tutorial (see README.md), this is a Go port following the same pedagogical progression.

**Current State**: Steps 1-14 implemented. MCP architecture complete with multi-server support.

## Debugging Tips for Tool Calling

Critical aspects of the DeepSeek/OpenAI tool calling API:
1. **Message Flow**: System → User → Assistant (with tool_calls) → Tool (with tool result) → Assistant (final answer)
2. **Tool Call Structure**: Response contains `tool_calls` array with `id`, `type`, `function.name`, `function.arguments`
3. **Tool Response**: Must include tool call `id` in the tool role message
4. **Finish Reason**: Check `finish_reason`:
   - `"tool_calls"`: LLM wants to call a tool, continue loop
   - `"stop"`: LLM has final answer, break loop
   - `"length"`: Token limit reached
5. **Step 7 Pattern**: Single call-response (user → tool_call → tool_result → final_response)
6. **Step 9 Pattern**: Loop until `finish_reason != "tool_calls"` with max iteration safeguard

Enable debug logging to see full request/response payloads. Steps 7-9 include debug print statements.

## Build & Run Commands

### Building Steps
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

# Run a step directly (without building)
go run ./cmd/step7
```

### Environment Setup
```bash
# Required for all AI-powered steps (2+)
export DEEPSEEK_API_KEY=your_key_here

# Optional configuration
export PORT=7860                           # Server port (default: 7860)
export MODEL=deepseek-chat                 # Model name
export DEBUG=true                          # Enable debug mode
export MAX_ITERATIONS=10                   # Agent loop limit
```

### Running Tests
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

### Dependencies
```bash
# Install/update dependencies
go mod download

# Tidy up dependencies
go mod tidy

# Verify dependencies
go mod verify
```

## Architecture

### Step-by-Step Progression

Each `cmd/stepN/` is an independent program:

| Step | Branch | Concept | Key Learning |
|------|--------|---------|--------------|
| 1 | 01-hello-chat | Simple Chat UI | Gin + HTML templates |
| 2 | 02-deepseek-integration | AI Integration | OpenAI SDK → DeepSeek |
| 3 | 03-rest-api | REST API Backend | JSON API with CORS |
| 4 | 04-frontend-backend | Separated Architecture | Frontend ↔ Backend |
| 5 | 05-hallucination | LLM Limitations | Understanding hallucination |
| 6 | 06-manual-tool | Manual Tool Calling | JSON parsing (fragile) |
| 7 | 07-api-tool | Native Tool Calling | JSON Schema (production) |
| 8 | 08-multi-tool | Multi-Tool Agent | LLM as intelligent router |
| 9 | 09-agentic-loop | Agentic Loop | Call → Execute → Repeat pattern |
| 10 | 10-mcp-server | MCP Server | Tool exposure via stdio |
| 11 | 11-mcp-client | MCP Client | Tool discovery + calling |
| 12 | 12-mcp-multi-tool | Multi-Tool MCP | Scalable tool server |
| 13 | 13-mcp-with-llm | MCP + LLM | Complete production pattern |
| 14 | 14-multi-server | Multi-Server MCP | Multiple server aggregation |

**Current Status**: Steps 1-14 complete

### Internal Packages

**`internal/ai`** - AI client abstraction
- Wraps OpenAI Go SDK for DeepSeek compatibility
- Methods: `Chat()`, `ChatWithHistory()`, `ChatWithTools()`
- Handles tool calling responses and message conversion

**`internal/config`** - Configuration management
- Environment variable-based config using `caarlos0/env`
- `Config` struct with validation
- `Load()` and `MustLoad()` helpers

**`internal/tools`** - Tool definitions and registry
- `Tool` struct: name, description, JSON Schema parameters, execute function
- `Registry`: thread-safe tool management
- `ToOpenAITools()`: converts to OpenAI tool format
- Individual tools (used in steps 8-9):
  - **`weather.go`**: Mock weather API (`get_weather`)
    - Returns temperature, condition, humidity for ~11 cities
    - Uses hardcoded map for demo purposes
    - Returns JSON: `{"location": "...", "temperature": "...", "condition": "...", "humidity": "..."}`
  - **`calculator.go`**: Simple expression evaluator (`calculate`)
    - Supports +, -, *, / operations
    - Recursive descent parser (simplified)
    - Returns JSON: `{"expression": "...", "result": ...}`
  - **`contacts.go`**: Mock contact database (`get_contact`)
    - Lookup by name (8 mock contacts: alice, bob, charlie, etc.)
    - Returns name, email, phone, role
    - Returns error JSON if contact not found

**`internal/web`** - Web server utilities
- `Server` wrapper around Gin
- Template loading from embedded FS
- Static file serving

**`internal/mcp`** - MCP protocol implementation
- Model Context Protocol client for tool discovery and execution
- Stdio-based communication with MCP servers
- Tool namespacing for multi-server support

### Key Patterns

**Embedded Templates**: Each step uses `//go:embed templates/*.html` for self-contained binaries

**Tool Calling Flow** (Steps 7-9):

**Step 7 - Single Tool**:
1. Define tool with JSON Schema
2. LLM decides whether to call tool (based on description)
3. API returns `tool_calls` in response
4. Execute tool function locally
5. Send result back to LLM as `tool` role message
6. LLM generates grounded natural language response

**Step 8 - Multi-Tool Routing**:
- Registers 3 tools: `get_weather`, `calculate`, `get_contact`
- LLM acts as intelligent router - selects correct tool based on user question
- Can respond directly without tools when appropriate
- Single call → single tool execution → response

**Step 9 - Agentic Loop**:
- Same tools as Step 8 but with iterative execution
- Pattern: `while not done and iterations < max_iterations:`
  - Call LLM with conversation history
  - If tool_calls: execute tool(s), append results to history, continue loop
  - If no tool_calls (finish_reason != "tool_calls"): return final answer
- Includes trace logging for debugging (shows each iteration)
- Safeguards: max iterations limit, token usage tracking

**Step 14 - Multi-Server MCP Client**:
- Connects to multiple MCP servers simultaneously (weather, calc, contacts)
- Tool namespacing: `weather_get_weather`, `calc_calculate`, `contacts_get_contact`
- Routes tool calls to correct server based on prefix
- Production pattern: one host, many specialized servers

**Tool Registration**:
```go
registry := tools.NewRegistry()
registry.Register(tools.Tool{
    Name: "get_weather",
    Description: "Get current weather for a location",
    Parameters: /* JSON Schema */,
    Execute: func(args string) (string, error) {
        // Parse args, call function, return JSON result
    },
})
```

## Development Workflow

### Adding a New Step

1. Create `cmd/stepN/main.go` with embedded templates
2. Add entry point that loads config via `config.MustLoad()`
3. Initialize AI client: `ai.NewClient(cfg.DeepSeekAPIKey, cfg.DeepSeekBaseURL, cfg.Model)`
4. Set up Gin routes (typically `/` for UI, `/api/chat` for API)
5. Build to `bin/stepN`

### Adding a New Tool

1. Create `internal/tools/toolname.go`
2. Define JSON Schema parameters
3. Implement execute function with `ParseArgs[T](argsJSON)` for type-safe parsing
4. Register in tool registry
5. Tool automatically becomes available to LLM

### Branch Strategy

Each step has a dedicated branch (`01-hello-chat`, `02-deepseek-integration`, etc.). The `main` branch tracks the latest stable step.

**Current Branch**: `14-multi-server` - multi-server MCP client

**All Branches**:
- Steps 1-6: ✅ Complete and stable
- Steps 7-9: ✅ Complete
  - Step 7: Native tool calling with JSON Schema
  - Step 8: Multi-tool agent (weather, calculator, contacts) - LLM routes to correct tool
  - Step 9: Agentic loop - iterative call→execute→repeat with trace logging
- Steps 10-13: ✅ MCP implementation complete
- Step 14: ✅ Multi-server MCP client

## Technology Choices

- **Web Framework**: Gin (fast, idiomatic Go HTTP framework)
- **AI SDK**: OpenAI Go SDK v3 (compatible with DeepSeek API via base URL override)
- **Config**: Environment variables via `caarlos0/env` (12-factor app principle)
- **Templates**: `html/template` with `embed.FS` (no external dependencies)
- **Tool Calling**: Native API support (JSON Schema → structured response)

## Common Patterns

**AI Client Usage**:
```go
client := ai.NewClient(apiKey, baseURL, model)
response, err := client.Chat(ctx, systemPrompt, userMessage)
```

**Tool Execution**:
```go
tool, ok := registry.Get(toolName)
if !ok {
    return "", fmt.Errorf("tool not found")
}
result, err := tool.Execute(argsJSON)
```

**Server Setup**:
```go
r := gin.Default()
tmpl := template.Must(template.ParseFS(templatesFS, "templates/*.html"))
r.SetHTMLTemplate(tmpl)
r.GET("/", handleIndex)
r.POST("/api/chat", handleChat)
r.Run(fmt.Sprintf(":%d", port))
```

## Differences from Python Original

The README.md describes the Python tutorial. This Go port:
- Uses Gin instead of Gradio + FastAPI
- Uses OpenAI Go SDK instead of Groq Python client
- Targets DeepSeek API instead of Groq
- Compiles to standalone binaries (no pip/venv)
- Uses environment variables exclusively (no `.env` files)

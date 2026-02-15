# Project Status

## Current Stage
- Branch: `main`
- Step 18: Authentication & Security (API Keys) 🎉

## Completed Stages
| Step | Branch | Description | Status |
|------|--------|-------------|--------|
| 0 | main | Project initialization | ✅ Complete |
| 1 | 01-hello-chat | Hello Chat | ✅ Complete |
| 2 | 02-deepseek-integration | DeepSeek Integration | ✅ Complete |
| 3 | 03-rest-api | REST API Backend | ✅ Complete |
| 4 | 04-frontend-backend | Frontend + Backend | ✅ Complete |
| 5 | 05-hallucination | Hallucination Demo | ✅ Complete |
| 6 | 06-manual-tool | Manual Tool Calling | ✅ Complete |
| 7 | 07-api-tool | API Tool Calling | ✅ Complete |
| 8 | 08-multi-tool | Multi-Tool Agent | ✅ Complete |
| 9 | 09-agentic-loop | Agentic Loop | ✅ Complete |
| 10 | 10-mcp-server | MCP Server | ✅ Complete |
| 11 | 11-mcp-client | MCP Client | ✅ Complete |
| 12 | 12-mcp-multi-tool | Multi-Tool MCP Server | ✅ Complete |
| 13 | 13-mcp-with-llm | MCP + LLM Integration | ✅ Complete |
| 14 | 14-multi-server | Multi-Server MCP with Real-Time Weather | ✅ Complete |
| 15 | 15-sse-transport | Remote MCP Servers via HTTP | ✅ Complete |
| 16 | 16-sse-transport | Streamable HTTP MCP Server (Modern Transport) | ✅ Complete |
| 17 | main | Database Persistence (SQLite/PostgreSQL) | ✅ Complete |
| 18 | main | Authentication & Security (API Keys) | ✅ Complete |

## In Progress
- [ ] Step 19: Streaming Responses
- See PLAN.md for full roadmap

## Project Evolution

All 18 steps of the AI Chatbot → AI Agent tutorial implemented in Go!
- Steps 1-14: Complete tutorial with real-time weather
- Step 15: Legacy HTTP/SSE transport (deprecated)
- Step 16: Modern streamable HTTP transport (MCP 2025-11-05)
- Step 17: Database persistence with conversation history and tool caching
- Step 18: Authentication & Security (JWT, API keys, rate limiting, audit logging)

## The Complete Journey
```
Part 1: Chatbot (Steps 1-4)
  Step 1:  Hello Chat (Echo)
  Step 2:  AI Integration (DeepSeek)
  Step 3:  REST API Backend
  Step 4:  Frontend + Backend

Part 2: Tool Calling (Steps 5-9)
  Step 5:  Hallucination Demo
  Step 6:  Manual Tool Calling
  Step 7:  API Tool Calling
  Step 8:  Multi-Tool Agent
  Step 9:  Agentic Loop

Part 3: MCP (Steps 10-18)
  Step 10: MCP Server (stdio)
  Step 11: MCP Client
  Step 12: Multi-Tool MCP
  Step 13: MCP + LLM
  Step 14: Multi-Server MCP (Real-Time Weather)
  Step 15: Remote MCP via HTTP/SSE (Legacy)
  Step 16: Streamable HTTP (Modern - MCP 2025-11-05)
  Step 17: Database Persistence (SQLite)
  Step 18: Authentication & Security (JWT, Rate Limiting, Audit)
```

## Running Latest (Step 18 - Authentication & Security)
```bash
# Run authentication demo
go run ./cmd/step18-secured

# This demonstrates:
# - JWT token generation and validation
# - API key authentication
# - Rate limiting (60 requests/minute)
# - Audit logging

# Open http://localhost:7860 to see the UI
```

## Running Step 17 (Database Persistence)
```bash
# Run database example
go run ./cmd/step17-db-example

# This demonstrates:
# - Conversation creation and storage
# - Message persistence
# - Tool result caching with TTL
# - SQLite database with proper schema

# Database file will be created: ./step17-example.db
```

## Running Step 16 (Modern Streamable HTTP)
```bash
# Start the modern streamable HTTP server
go run ./cmd/step16-mcp-http
# Server runs on http://localhost:8080

# Test the server:
curl -X POST http://localhost:8080/mcp \
  -H 'Content-Type: application/json' \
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

## Running Step 15 (Legacy HTTP/SSE)
```bash
# Terminal 1: Start the HTTP weather server
go run ./cmd/step15-weather-http
# Server runs on http://localhost:8081

# Terminal 2: Run the remote MCP client
export DEEPSEEK_API_KEY=your_key_here
go run ./cmd/step15
# Open http://localhost:7860
```

## Running Step 14
```bash
# Quick start - builds and runs all servers
export DEEPSEEK_API_KEY=your_key_here
./start-step14.sh

# Or build manually
go build -o bin/step14-weather ./cmd/step14-weather
go build -o bin/step14-calc ./cmd/step14-calc
go build -o bin/step14-contacts ./cmd/step14-contacts
go build -o bin/step14 ./cmd/step14

./start-step14.sh
# Open http://localhost:7860
```

## Running Previous Steps (1-13)
```bash
# Build and run any step
export DEEPSEEK_API_KEY=your_key_here
go run ./cmd/stepN  # where N is 1-13
```

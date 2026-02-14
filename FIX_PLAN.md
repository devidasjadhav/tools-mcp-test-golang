# Go Implementation Fix Plan

## Current State Analysis

### Branch Status
| Step | Branch | On Main? | STATUS.md Correct? |
|------|--------|----------|-------------------|
| 1-9 | main | ✅ Yes | ✅ Yes |
| 10 | 10-mcp-server | ❌ No | ❌ Shows 07-api-tool |
| 11 | 11-mcp-client | ❌ No | ❌ Shows 07-api-tool |
| 12 | 12-mcp-multi-tool | ❌ No | ❌ Shows 07-api-tool |
| 13 | 13-mcp-with-llm | ❌ No | ❌ Shows 07-api-tool |

### Issues Found
1. **Steps 10-13 not merged to main** - Only exist on feature branches
2. **STATUS.md outdated on branches 10-13** - All show "07-api-tool" as current
3. **No tool decorator pattern** - Manual JSON Schema vs Python's `@mcp.tool` decorator
4. **Working directory on branch 13** - Not on main

---

## Phase 1: Fix STATUS.md on All Branches

### Task 1.1: Update STATUS.md for Branches 10-13

For each branch, update STATUS.md to show correct completed stages.

**Branch 10-mcp-server:**
```markdown
## Current Stage
- Branch: `10-mcp-server`
- Step: 10 - MCP Server

## Completed Stages
| Step | Branch | Description | Status |
|------|--------|-------------|--------|
| 0-9 | ... | (all previous) | ✅ Complete |
| 10 | 10-mcp-server | MCP Server | ✅ Complete |

## In Progress
- [ ] Step 11: MCP Client
```

**Branch 11-mcp-client:**
```markdown
## Completed Stages
| Step 0-10 | ✅ Complete |
| 11 | 11-mcp-client | MCP Client | ✅ Complete |

## In Progress
- [ ] Step 12: Multi-Tool MCP Server
```

**Branch 12-mcp-multi-tool:**
```markdown
## Completed Stages
| Step 0-11 | ✅ Complete |
| 12 | 12-mcp-multi-tool | Multi-Tool MCP Server | ✅ Complete |

## In Progress
- [ ] Step 13: MCP + LLM Integration
```

**Branch 13-mcp-with-llm:**
```markdown
## Completed Stages
| Step 0-12 | ✅ Complete |
| 13 | 13-mcp-with-llm | MCP + LLM Integration | ✅ Complete |

## In Progress
- [ ] All steps complete!
```

### Commands to Execute
```bash
# For each branch, checkout, update STATUS.md, commit
for branch in 10-mcp-server 11-mcp-client 12-mcp-multi-tool 13-mcp-with-llm; do
  git checkout $branch
  # Edit STATUS.md with correct content
  git add STATUS.md
  git commit -m "docs: update STATUS.md for $branch"
done
```

---

## Phase 2: Merge All Steps to Main

### Task 2.1: Merge Steps 10-13 to Main

```bash
# Start from main
git checkout main

# Ensure main is up to date with steps 1-9
# (already done based on analysis)

# Merge step 10
git checkout 10-mcp-server
git checkout main
git merge 10-mcp-server --no-edit
# Resolve any conflicts, keep cmd/step10/

# Merge step 11
git merge 11-mcp-client --no-edit

# Merge step 12
git merge 12-mcp-multi-tool --no-edit

# Merge step 13
git merge 13-mcp-with-llm --no-edit

# Verify all steps present
ls cmd/
# Should show: step1 step2 ... step13
```

### Task 2.2: Update Main Branch STATUS.md

```markdown
# Project Status

## Current Stage
- Branch: `main`
- All 13 Steps Complete

## Completed Stages
| Step | Branch | Description | Status |
|------|--------|-------------|--------|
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

## Project Complete
All tutorial steps implemented in Go.
```

---

## Phase 3: Add Tool Decorator Pattern for Go

### Problem
Python uses `@mcp.tool` decorator with auto-schema generation:
```python
@mcp.tool
def get_weather(city: str) -> dict:
    """Get weather..."""
    return data
```

Go currently requires manual struct tags:
```go
type WeatherArgs struct {
    Location string `json:"location" jsonschema:"The city name"`
}

mcp.AddTool(server, &mcp.Tool{...}, handler)
```

### Solution: Create Tool Builder Helper

Create `internal/tools/builder.go`:

```go
package tools

import (
    "context"
    "encoding/json"
    "reflect"
    "github.com/modelcontextprotocol/go-sdk/mcp"
)

// ToolFunc is a generic tool function signature
type ToolFunc[T any] func(ctx context.Context, args T) (string, error)

// RegisterTool provides a decorator-like pattern for MCP tools
// Usage: tools.RegisterTool(server, "get_weather", "Get weather", getWeather)
func RegisterTool[T any](server *mcp.Server, name, description string, fn ToolFunc[T]) {
    var zero T
    schema := generateSchema(zero)
    
    mcp.AddTool(server, &mcp.Tool{
        Name:        name,
        Description: description,
    }, func(ctx context.Context, req *mcp.CallToolRequest, args T) (*mcp.CallToolResult, any, error) {
        result, err := fn(ctx, args)
        if err != nil {
            return &mcp.CallToolResult{
                Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}},
            }, nil, err
        }
        return &mcp.CallToolResult{
            Content: []mcp.Content{&mcp.TextContent{Text: result}},
        }, nil, nil
    })
}

// generateSchema auto-generates JSON Schema from struct tags
func generateSchema[T any](v T) map[string]any {
    t := reflect.TypeOf(v)
    if t.Kind() == reflect.Ptr {
        t = t.Elem()
    }
    
    schema := map[string]any{
        "type":       "object",
        "properties": map[string]any{},
        "required":   []string{},
    }
    
    props := schema["properties"].(map[string]any)
    required := schema["required"].([]string)
    
    for i := 0; i < t.NumField(); i++ {
        field := t.Field(i)
        jsonTag := field.Tag.Get("json")
        descTag := field.Tag.Get("description")
        
        if jsonTag == "" {
            jsonTag = field.Name
        }
        
        propSchema := map[string]any{
            "type": getJSONType(field.Type.Kind()),
        }
        if descTag != "" {
            propSchema["description"] = descTag
        }
        
        props[jsonTag] = propSchema
        required = append(required, jsonTag)
    }
    
    schema["required"] = required
    return schema
}

func getJSONType(k reflect.Kind) string {
    switch k {
    case reflect.String:
        return "string"
    case reflect.Int, reflect.Int32, reflect.Int64:
        return "integer"
    case reflect.Float32, reflect.Float64:
        return "number"
    case reflect.Bool:
        return "boolean"
    default:
        return "string"
    }
}
```

### New Tool Definition Pattern

**Before (current):**
```go
type WeatherArgs struct {
    Location string `json:"location" jsonschema:"The city name"`
}

mcp.AddTool(server, &mcp.Tool{
    Name:        "get_weather",
    Description: "Get weather",
}, func(ctx context.Context, req *mcp.CallToolRequest, args WeatherArgs) (*mcp.CallToolResult, any, error) {
    // handler logic
})
```

**After (with builder):**
```go
type WeatherArgs struct {
    City string `json:"city" description:"The city name"`
}

tools.RegisterTool(server, "get_weather", "Get weather for a city", 
    func(ctx context.Context, args WeatherArgs) (string, error) {
        return getWeather(args.City), nil
    })
```

---

## Phase 4: Update Steps 10-13 with New Pattern

### Files to Update

1. **cmd/step10/main.go** - Use `tools.RegisterTool` pattern
2. **cmd/step12/main.go** - Use pattern for multiple tools
3. **internal/tools/builder.go** - Add the new helper (if not exists)

### Example: Updated step10/main.go

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"
    
    "c6-api-2/internal/tools"
    "github.com/modelcontextprotocol/go-sdk/mcp"
)

type WeatherArgs struct {
    City string `json:"city" description:"The city name (e.g. 'Tokyo', 'Paris')"`
}

func main() {
    server := mcp.NewServer(&mcp.Implementation{
        Name:    "weather-server",
        Version: "1.0.0",
    }, nil)
    
    // Decorator-like pattern!
    tools.RegisterTool(server, "get_weather", 
        "Get current weather for a city",
        func(ctx context.Context, args WeatherArgs) (string, error) {
            return getWeather(args.City), nil
        })
    
    fmt.Fprintln(os.Stderr, "Step 10: MCP Server")
    if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
        log.Fatal(err)
    }
}

func getWeather(city string) string {
    // ... implementation
}
```

---

## Phase 5: Verification

### Task 5.1: Build All Steps
```bash
# Build all 13 steps
for i in {1..13}; do
    go build -o bin/step$i ./cmd/step$i
done

echo "All binaries built successfully"
```

### Task 5.2: Test Each Step
```bash
# Quick smoke test
./bin/step1 &
curl http://localhost:7860
kill %1

# Test with API key
export DEEPSEEK_API_KEY=your_key
./bin/step7 &
curl -X POST http://localhost:7860/api/chat -d '{"message":"weather in tokyo"}'
kill %1
```

### Task 5.3: Final Checklist
- [ ] All 13 steps compile without errors
- [ ] Main branch contains cmd/step1 through cmd/step13
- [ ] STATUS.md on main shows all steps complete
- [ ] STATUS.md on each branch shows correct state
- [ ] Tool builder pattern available in internal/tools
- [ ] Steps 10-13 updated to use cleaner pattern (optional)

---

## Execution Order

1. **Phase 1** - Update STATUS.md on branches 10-13 (5 min)
2. **Phase 2** - Merge branches to main (5 min)
3. **Phase 3** - Create tool builder helper (15 min)
4. **Phase 4** - Update steps 10-13 with new pattern (optional, 20 min)
5. **Phase 5** - Build and verify (5 min)

**Total Time: ~30-50 minutes**

---

## Commands Summary

```bash
# === Phase 1: Fix STATUS.md ===
cd /home/dev/workspace/LLM/c6-api-2

# Checkout each branch and fix STATUS.md
# (Will be done via file edits)

# === Phase 2: Merge to main ===
git checkout main
git merge 10-mcp-server -m "Merge step 10: MCP Server"
git merge 11-mcp-client -m "Merge step 11: MCP Client"
git merge 12-mcp-multi-tool -m "Merge step 12: Multi-Tool MCP"
git merge 13-mcp-with-llm -m "Merge step 13: MCP + LLM"

# Update main STATUS.md
# Add final commit

# === Phase 3: Add tool builder ===
# Create internal/tools/builder.go

# === Phase 5: Verify ===
go build ./...
```

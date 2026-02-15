# AGENTS.md

This file guides agentic coding assistants working in this repository.

## Build/Lint/Test Commands

### Building
```bash
# Build specific step or all steps 1-13
go build -o bin/step1 ./cmd/step1
for i in {1..13}; do go build -o bin/step$i ./cmd/step$i; done

# Build step 14 (multi-server)
go build -o bin/step14-weather ./cmd/step14-weather
go build -o bin/step14-calc ./cmd/step14-calc
go build -o bin/step14-contacts ./cmd/step14-contacts
go build -o bin/step14 ./cmd/step14
```

### Running
```bash
go run ./cmd/step7           # Run directly
./bin/step7                  # Run built binary
./start-step14.sh            # Step 14 multi-server
```

### Testing
```bash
./scripts/smoke-test.sh                      # Fast compilation check
./scripts/test-all.sh                        # Full build tests
./scripts/test-all.sh step7                  # Test specific step
export DEEPSEEK_API_KEY=your_key && ./scripts/test-step14.sh  # Integration test
```

### Dependencies
```bash
go mod download && go mod tidy && go mod verify  # Requires Go 1.21+
```

## Code Style Guidelines

### Imports
Order: standard library → third-party → local packages. Use blank line between groups.
```go
import (
    "context"
    "fmt"

    "github.com/gin-gonic/gin"
    "github.com/openai/openai-go/v3"

    "c6-api-2/internal/ai"
    "c6-api-2/internal/tools"
)
```

### Formatting
- Use `gofmt` or `go fmt ./...`
- Tab indentation (4 spaces equivalent)
- Align struct tags for readability

### Types
- Exported: PascalCase (e.g., `Client`, `Config`)
- Unexported: camelCase (e.g., `client`, `config`)
- JSON tags: snake_case (e.g., `json:"deepseek_api_key"`)
- Env tags: UPPER_SNAKE_CASE (e.g., `env:"DEEPSEEK_API_KEY"`)

### Naming Conventions
- Functions: PascalCase (exported), camelCase (unexported)
- Variables: camelCase
- Constants: PascalCase or UPPER_SNAKE_CASE for config constants
- Interfaces: simple, often `-er` suffix (e.g., `Handler`)
- Packages: single lowercase word, no underscores
- Files: snake_case.go

### Error Handling
- Never panic in normal operation
- Use `fmt.Errorf("context: %w", err)` to wrap errors
- Return errors as last return value
- Validate inputs early and fail fast

```go
func (c *Client) Chat(ctx context.Context, message string) (string, error) {
    if message == "" {
        return "", fmt.Errorf("message cannot be empty")
    }
    resp, err := c.client.Send(ctx, message)
    if err != nil {
        return "", fmt.Errorf("failed to send message: %w", err)
    }
    return resp, nil
}
```

### Comments
- Package comments: `// Package pkgname provides...` at top of file
- Exported functions: full godoc with purpose, parameters, return values
- Unexported functions: comments only for complex logic
- No comments for obvious code

### Templates
Use embedded filesystems with `//go:embed` directive:
```go
//go:embed templates/*.html
var templatesFS embed.FS

tmpl := template.Must(template.ParseFS(templatesFS, "templates/*.html"))
r.SetHTMLTemplate(tmpl)
```

### Configuration
Use `caarlos0/env` for environment variables:
```go
type Config struct {
    APIKey string `env:"DEEPSEEK_API_KEY,required"`
    Port   int    `env:"PORT" envDefault:"7860"`
    Debug  bool   `env:"DEBUG" envDefault:"false"`
}
```

### Tool Registration Pattern
Register tools in registry with JSON Schema:
```go
registry := tools.NewRegistry()
registry.Register(tools.Tool{
    Name:        "get_weather",
    Description: "Get current weather for location",
    Parameters: map[string]any{
        "type": "object",
        "properties": map[string]any{
            "location": map[string]string{"type": "string", "description": "City and country"},
        },
        "required": []string{"location"},
    },
    Execute: func(args string) (string, error) { /* Implementation */ },
})
```

### Gin Web Server Pattern
```go
r := gin.Default()
tmpl := template.Must(template.ParseFS(templatesFS, "templates/*.html"))
r.SetHTMLTemplate(tmpl)
r.GET("/", func(c *gin.Context) {
    c.HTML(http.StatusOK, "index.html", nil)
})
r.POST("/api/chat", handleChat)
r.Run(fmt.Sprintf(":%d", port))
```

### AI Client Pattern
```go
client := ai.NewClient(cfg.DeepSeekAPIKey, cfg.DeepSeekBaseURL, cfg.Model)
response, err := client.Chat(ctx, systemPrompt, userMessage)
```

### Context Usage
Accept `context.Context` as first parameter in exported functions:
```go
func (r *Registry) Execute(ctx context.Context, name string, args string) (string, error)
```

## Project Structure
- `cmd/stepN/`: Independent programs for each tutorial step
- `internal/`: Shared packages (ai, config, tools, mcp, web)
- `bin/`: Compiled binaries (not tracked in git)
- `scripts/`: Test and automation scripts

## Key Patterns
- Each step is self-contained with embedded templates
- Tool calling uses JSON Schema definitions
- MCP protocol for server-client communication
- Agentic loop: call LLM → execute tools → repeat until done
- Multi-server architecture with tool namespacing

package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ToolDefinition provides a cleaner way to define MCP tools
// Similar to Python's @mcp.tool decorator pattern
type ToolDefinition struct {
	Name        string
	Description string
	Handler     interface{}
}

// RegisterMCPTool registers a tool with an MCP server using a decorator-like pattern
// Usage:
//
//	type WeatherArgs struct {
//	    City string `json:"city" description:"The city name"`
//	}
//
//	tools.RegisterMCPTool(server, "get_weather", "Get weather for a city",
//	    func(ctx context.Context, args WeatherArgs) (string, error) {
//	        return getWeather(args.City), nil
//	    })
func RegisterMCPTool[T any](server *mcp.Server, name, description string, handler func(ctx context.Context, args T) (string, error)) {
	var zero T
	schema := GenerateSchema(zero)

	mcp.AddTool(server, &mcp.Tool{
		Name:        name,
		Description: description,
	}, func(ctx context.Context, req *mcp.CallToolRequest, args T) (*mcp.CallToolResult, any, error) {
		result, err := handler(ctx, args)
		if err != nil {
			return &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Error: %v", err)}},
			}, nil, err
		}
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: result}},
		}, nil, nil
	})

	_ = schema
}

// GenerateSchema auto-generates JSON Schema from a struct
// Uses `json` and `description` struct tags
func GenerateSchema(v interface{}) map[string]interface{} {
	t := reflect.TypeOf(v)
	if t == nil {
		return map[string]interface{}{"type": "object"}
	}

	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	if t.Kind() != reflect.Struct {
		return map[string]interface{}{"type": getJSONType(t.Kind())}
	}

	properties := make(map[string]interface{})
	var required []string

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		jsonTag := field.Tag.Get("json")
		if jsonTag == "" || jsonTag == "-" {
			continue
		}

		desc := field.Tag.Get("description")
		if desc == "" {
			desc = field.Tag.Get("doc")
		}

		propSchema := map[string]interface{}{
			"type": getJSONType(field.Type.Kind()),
		}
		if desc != "" {
			propSchema["description"] = desc
		}

		if enum := field.Tag.Get("enum"); enum != "" {
			var enumValues []string
			json.Unmarshal([]byte("["+enum+"]"), &enumValues)
			if len(enumValues) > 0 {
				propSchema["enum"] = enumValues
			}
		}

		properties[jsonTag] = propSchema
		required = append(required, jsonTag)
	}

	return map[string]interface{}{
		"type":       "object",
		"properties": properties,
		"required":   required,
	}
}

func getJSONType(k reflect.Kind) string {
	switch k {
	case reflect.String:
		return "string"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return "integer"
	case reflect.Float32, reflect.Float64:
		return "number"
	case reflect.Bool:
		return "boolean"
	case reflect.Slice, reflect.Array:
		return "array"
	case reflect.Map, reflect.Struct:
		return "object"
	default:
		return "string"
	}
}

// SimpleTool creates a Tool with auto-generated schema from struct tags
// This provides a cleaner API for the internal/tools package
func SimpleTool[T any](name, description string, handler func(args T) (string, error)) Tool {
	var zero T
	schema := GenerateSchema(zero)

	return Tool{
		Name:        name,
		Description: description,
		Parameters:  schema,
		Execute: func(argsJSON string) (string, error) {
			args, err := ParseArgs[T](argsJSON)
			if err != nil {
				return "", err
			}
			return handler(args)
		},
	}
}

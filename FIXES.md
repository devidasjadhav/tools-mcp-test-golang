# Tool Calling Fixes - Summary

## Root Cause Analysis

### Step 7 (Raw HTTP API)
**Issue**: Missing `tool_call_id` field in tool response message
- `APIMessage` struct had no `tool_call_id` field
- Tool results sent without linking them to specific tool calls
- DeepSeek API couldn't match tool results to the original tool calls

**Fix**:
- Added `ToolCallID string` field to `APIMessage` struct
- Pass `tc.ID` when constructing tool role message

### Steps 8 & 9 (OpenAI SDK)
**Three compounding bugs**:

**Bug A**: Reading tool calls from `ExtraFields` instead of SDK-parsed field
- Code looked for `choice.Message.JSON.ExtraFields["tool_calls"]`
- But SDK already parses `tool_calls` into `choice.Message.ToolCalls`
- ExtraFields only contains **unknown** fields, so it was always empty
- **Result**: Tool calls were never detected

**Bug B**: Sending tool results as fake `UserMessage` instead of `ToolMessage`
- Step 8: `openai.UserMessage(fmt.Sprintf("Tool result: %s", result))`
- Step 9: `openai.UserMessage(fmt.Sprintf("Tool %s result: %s", toolName, result))`
- This breaks the conversation protocol
- **Result**: LLM received results in wrong format without tool_call_id

**Bug C**: Discarding assistant's tool_call message from history
- Neither step preserved the assistant's message containing tool_calls
- Second LLM call had incomplete conversation context
- **Result**: LLM couldn't see what tools it had called

## Fixes Applied

### Step 7 (cmd/step7/main.go)
```go
// Before
type APIMessage struct {
    Role      string     `json:"role"`
    Content   string     `json:"content,omitempty"`
    ToolCalls []ToolCall `json:"tool_calls,omitempty"`
}
{Role: "tool", Content: result}

// After
type APIMessage struct {
    Role       string     `json:"role"`
    Content    string     `json:"content,omitempty"`
    ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
    ToolCallID string     `json:"tool_call_id,omitempty"`  // ✅ Added
}
{Role: "tool", Content: result, ToolCallID: tc.ID}  // ✅ Added ID
```

### Step 8 (cmd/step8/main.go)
```go
// Before - BROKEN
var toolCalls []struct { ... }
if tcRaw, ok := choice.Message.JSON.ExtraFields["tool_calls"]; ok {
    json.Unmarshal([]byte(tcRaw.Raw()), &toolCalls)
}
if len(toolCalls) > 0 {
    // ...execute tool...
    openai.AssistantMessage(fmt.Sprintf("I used the %s tool.", toolName)),
    openai.UserMessage(fmt.Sprintf("Tool result: %s", result)),
}

// After - FIXED
if len(choice.Message.ToolCalls) > 0 {  // ✅ Use SDK field
    toolCall := choice.Message.ToolCalls[0]
    // ...execute tool...
    choice.Message.ToParam(),  // ✅ Preserve assistant message
    openai.ToolMessage(result, toolCall.ID),  // ✅ Proper tool message
}
```

### Step 9 (cmd/step9/main.go)
```go
// Before - BROKEN
var toolCalls []struct { ... }
if tcRaw, ok := choice.Message.JSON.ExtraFields["tool_calls"]; ok {
    json.Unmarshal([]byte(tcRaw.Raw()), &toolCalls)
}
for _, tc := range toolCalls {
    // ...execute tool...
    messages = append(messages, openai.UserMessage(fmt.Sprintf("Tool %s result: %s", toolName, result)))
}

// After - FIXED
if len(choice.Message.ToolCalls) == 0 {
    return finalAnswer  // No more tools needed
}
messages = append(messages, choice.Message.ToParam())  // ✅ Add assistant message first
for _, tc := range choice.Message.ToolCalls {  // ✅ Use SDK field
    // ...execute tool...
    messages = append(messages, openai.ToolMessage(result, tc.ID))  // ✅ Proper tool message
}
```

## Testing Recommendations

1. **Step 7**: Test with "What's the weather in Paris?"
   - Should get tool call with ID
   - Should send result with matching tool_call_id
   - Should receive natural language response

2. **Step 8**: Test with multiple tool types
   - "What's the weather in Tokyo?" (weather tool)
   - "Calculate 25 * 4 + 10" (calculator tool)
   - "Get Alice's contact" (contacts tool)
   - "Hello" (no tool needed)

3. **Step 9**: Test multi-step reasoning
   - "What's the weather in Tokyo and calculate 5 + 3?" (two tools in sequence)
   - Should show multiple iterations in trace
   - Should accumulate conversation history correctly

## Additional Fix: Tool Double-Encoding Bug (Steps 8 & 9)

### Problem
After fixing the SDK integration bugs above, Steps 8 & 9 still didn't call tools. The tools parameter was being **double-encoded**:

1. First: `json.Marshal(tools)` creates JSON string: `"[{\"type\":\"function\"...}]"`
2. Then: `json.RawMessage(toolsJSON)` wraps it as raw bytes
3. Finally: SDK's internal marshal creates: `{"tools": "[{\"type\":\"function\"...}]"}` (string!)

**Result**: API received tools as a **string** instead of an **array**, so the LLM never saw tool definitions and always responded directly.

### Why Step 7 Worked
Step 7 uses raw HTTP with custom structs - no SDK intermediation. Single marshal pass produces correct JSON.

### Fix Applied

**Step 8 (cmd/step8/main.go)** - Line 232-235:
```go
// Before - BROKEN (double encoding)
toolsJSON, _ := json.Marshal(tools)
params.SetExtraFields(map[string]interface{}{
    "tools": json.RawMessage(toolsJSON),  // ❌ String, not array!
})

// After - FIXED (single encoding)
params.SetExtraFields(map[string]interface{}{
    "tools": tools,  // ✅ SDK marshals it correctly as array
})
```

**Step 9 (cmd/step9/main.go)** - Line 145-146:
```go
// Before - BROKEN (double encoding)
toolsJSON, _ := json.Marshal(a.tools)
params.SetExtraFields(map[string]interface{}{"tools": json.RawMessage(toolsJSON)})

// After - FIXED (single encoding)
params.SetExtraFields(map[string]interface{}{"tools": a.tools})
```

### How This Works
- Pass Go slice directly to `SetExtraFields()`
- SDK's internal `json.Marshal(params)` encodes it correctly as JSON array
- API receives proper format: `{"tools": [{"type": "function", ...}]}`
- LLM can now see and use the tool definitions

## Commits

### Original Fixes
- **07-api-tool**: `a4ce8b3` - Fix step 7: Add tool_call_id field to APIMessage
- **08-multi-tool**: `b49d868` - Fix step 8: Use SDK's ToolCalls field and ToolMessage
- **09-agentic-loop**: `2645f99` - Fix step 9: Use SDK's ToolCalls field and ToolMessage

### Double-Encoding Fixes
- **08-multi-tool**: `fd94aad` - Fix step 8: Remove tool double-encoding bug
- **09-agentic-loop**: `1a7e922` - Fix step 9: Remove tool double-encoding bug

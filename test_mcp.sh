#!/bin/bash
# Test script to validate MCP server (step 12) responds correctly

echo "Testing MCP server with a simple call_tool request..."
echo ""

# Start the MCP server and send a test request
# MCP uses JSON-RPC 2.0 over stdio

# Initialize request
INIT_REQUEST='{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"test-client","version":"1.0.0"}}}'

# List tools request
LIST_TOOLS='{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}'

# Call weather tool
CALL_WEATHER='{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"get_weather","arguments":{"location":"Tokyo"}}}'

# Send requests to server
(
  echo "$INIT_REQUEST"
  sleep 0.1
  echo "$LIST_TOOLS"
  sleep 0.1
  echo "$CALL_WEATHER"
  sleep 0.5
) | ./bin/step12 2>&1

echo ""
echo "If you see weather data above, MCP server is working!"

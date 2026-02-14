# Project Status

## Current Stage
- Branch: `06-manual-tool`
- Step: 6 - Manual Tool Calling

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

## In Progress
- [ ] Step 7: API Tool Calling

## Notes
- **Step 6 Completed** - Manual tool calling approach
  - Force JSON output via system prompt
  - Parse JSON to extract function calls
  - Execute tools locally
  - Return grounded response
  
- **The Fragile Approach:**
  - JSON might be invalid
  - No schema validation
  - Parsing errors are common
  - Step 7 shows the proper API approach

## Running
```bash
export DEEPSEEK_API_KEY=your_key_here
go run ./cmd/step6
# Open http://localhost:7860
# Ask: "What's the weather in Tokyo?"
```

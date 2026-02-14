# Project Status

## Current Stage
- Branch: `05-hallucination`
- Step: 5 - Hallucination Demo

## Completed Stages
| Step | Branch | Description | Status |
|------|--------|-------------|--------|
| 0 | main | Project initialization | ✅ Complete |
| 1 | 01-hello-chat | Hello Chat (Echo server) | ✅ Complete |
| 2 | 02-deepseek-integration | DeepSeek Integration | ✅ Complete |
| 3 | 03-rest-api | REST API Backend | ✅ Complete |
| 4 | 04-frontend-backend | Frontend + Backend Architecture | ✅ Complete |
| 5 | 05-hallucination | Hallucination Demo | ✅ Complete |

## In Progress
- [ ] Step 6: Manual Tool Calling

## Notes
- **Phase 1 Complete (Steps 1-4)** - Chatbot basics
- **Phase 2 Started (Steps 5-9)** - Tool Calling fundamentals
- **Step 5 Completed** - Demonstrates why LLMs hallucinate about real-time info

## Running Step 5
```bash
export DEEPSEEK_API_KEY=your_key_here
go run ./cmd/step5
open http://localhost:7860
```

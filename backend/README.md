# interview-assistant-backend

Go backend for the Interview Assistant app. Proxies Claude API calls with SSE streaming.

## Requirements

- Go 1.22+
- `ANTHROPIC_API_KEY` environment variable

## Run

```bash
export ANTHROPIC_API_KEY=sk-ant-...
export FRONTEND_URL=http://localhost:3000
go mod tidy
go run ./cmd/server
```

## Docker

```bash
docker build -t interview-backend .
docker run -p 8080:8080 -e ANTHROPIC_API_KEY=sk-ant-... interview-backend
```

## API

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/health` | Health check |
| POST | `/api/session` | Create session ID |
| POST | `/api/chat` | Stream chat (SSE) |

### POST /api/chat

**Request:**
```json
{
  "messages": [
    {"role": "user", "content": "Hello"},
    {"role": "assistant", "content": "Hi there!"},
    {"role": "user", "content": "I want to interview for SRE"}
  ]
}
```

**Response:** `text/event-stream` SSE stream of JSON-encoded text deltas, terminated with `data: [DONE]`

## Architecture Notes

- Message history is maintained client-side (stateless backend)
- SSE streaming: each event is `data: "<escaped_text_delta>"\n\n`
- CORS configured via `FRONTEND_URL` env var

# interview-assistant-frontend

React + TypeScript frontend for the Interview Assistant app.

## Requirements

- Node 20+
- Backend running on `http://localhost:8080`

## Run

```bash
npm install
npm start
# → http://localhost:3000
```

The `"proxy": "http://localhost:8080"` in `package.json` forwards `/api/*` to the backend in dev.

## Docker

```bash
docker build --build-arg REACT_APP_API_URL=https://your-backend.com -t interview-frontend .
docker run -p 80:80 interview-frontend
```

## Docker Compose (both services)

```yaml
version: '3.8'
services:
  backend:
    build: ../interview-assistant-backend
    environment:
      - ANTHROPIC_API_KEY=${ANTHROPIC_API_KEY}
      - FRONTEND_URL=http://localhost
    ports:
      - "8080:8080"

  frontend:
    build: .
    ports:
      - "80:80"
    depends_on:
      - backend
```

## Architecture

- State management: React hooks only (no Redux/Zustand)
- Messages stored in component state; full history sent on each request (stateless backend)
- SSE streaming via `ReadableStream` API — no EventSource (POST-based)
- Markdown rendering: `react-markdown` + `remark-gfm` for tables, code blocks, etc.

## Env vars

| Variable | Default | Description |
|---|---|---|
| `REACT_APP_API_URL` | `` (empty, uses proxy) | Backend base URL for production builds |

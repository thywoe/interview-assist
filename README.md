# interview-assist

AI-powered technical interview assistant for DevOps, SRE, and Platform Engineering roles. Built with Go (backend) and React (frontend).

```
interview-assist/
├── backend/          # Go — Anthropic API proxy, SSE streaming
├── frontend/         # React + TypeScript — terminal UI
├── docker-compose.yml
├── Makefile
└── .github/workflows/ci.yml
```

## Quick Start

```bash
cp .env.example .env
# Add your ANTHROPIC_API_KEY to .env

# Docker (recommended)
make build
make up
# → http://localhost

# Local dev
make install   # install frontend deps
make tidy      # tidy backend deps
make dev       # starts both services
# backend → :8080  |  frontend → :3000
```

## Stack

| Layer | Tech |
|---|---|
| Backend | Go 1.22, chi router, SSE streaming |
| Frontend | React 18, TypeScript, IBM Plex Mono |
| AI | Anthropic Claude (claude-sonnet-4-6) |
| Infra | Docker, nginx, GitHub Actions |

## Interview Flow

1. **Phase 0** — Role selection: DevOps / SRE / Platform Engineer
2. **Stage 1** — Architectural problem-solving (IaC, cloud-native, observability)
3. **Stage 2** — Systems coding challenge (rate limiter, log processor, LB)
4. **Report** — Scored assessment with Hire/No-Hire recommendation

## Environment Variables

| Variable | Required | Description |
|---|---|---|
| `ANTHROPIC_API_KEY` | ✅ | Anthropic API key |
| `FRONTEND_URL` | backend only | CORS allowed origin |
| `REACT_APP_API_URL` | frontend only | Backend URL (prod builds) |
| `PORT` | backend only | Server port (default: 8080) |

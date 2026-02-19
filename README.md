# interview-assist

AI-powered technical interview assistant for DevOps, SRE, and Platform Engineering roles. Built with Go (backend) and React (frontend).

```
interview-assist/
├── backend/          # Go — Anthropic API proxy, SSE streaming
├── frontend/         # React + TypeScript — terminal UI
├── docker-compose.yml
├── Makefile
├── DOCKER_QUICK_START.md    # Quick Docker reference
├── DOCKER_SETUP.md          # Detailed Docker guide
└── .github/workflows/ci.yml
```

## Quick Start

### 🐳 Docker (Recommended)

Simply run the application with Docker Compose:

```bash
# 1. Configure your API key
cp .env.example .env
# Edit .env and add your ANTHROPIC_API_KEY

# 2. Start all services
docker-compose up -d

# 3. Access the app
# Frontend: http://localhost
# Backend API: http://localhost:8080
# Health Check: http://localhost:8080/api/health
```

**Verifying the setup:**
```bash
# Check service status
docker-compose ps

# View logs
docker-compose logs -f

# Stop services
docker-compose down
```

For detailed Docker instructions, see [DOCKER_QUICK_START.md](./DOCKER_QUICK_START.md) or [DOCKER_SETUP.md](./DOCKER_SETUP.md).

### 💻 Local Development

If you prefer to run services locally:

```bash
cp .env.example .env
# Add your ANTHROPIC_API_KEY to .env

make install   # install frontend deps
make tidy      # tidy backend deps
make dev       # starts both services
# backend → :8080  |  frontend → :3000
```

### 🔨 Using Make Commands

```bash
make build      # Build Docker images
make up         # Start Docker services (production)
make down       # Stop Docker services
make dev        # Start services locally for development
make lint       # Run linters (go vet + npm build)
make test       # Run tests (backend only)
make install    # Install frontend dependencies
make tidy       # Tidy backend dependencies
```


## Stack

| Layer | Tech |
|---|---|
| Backend | Go 1.22, chi router, SSE streaming |
| Frontend | React 18, TypeScript, IBM Plex Mono |
| AI | Anthropic Claude (claude-sonnet-4-6) |
| Infra | Docker, nginx, GitHub Actions |

## Services

### Backend Service
- **Language:** Go 1.22
- **Port:** 8080 (Docker) / 8080 (Local)
- **Router:** chi v5
- **Features:**
  - SSE streaming responses
  - CORS support
  - Health check endpoint
  - Anthropic API proxy

**API Endpoints:**
- `GET /api/health` - Health check
- `POST /api/chat` - Stream chat responses
- `POST /api/session` - Create interview session

### Frontend Service
- **Framework:** React 18 + TypeScript
- **Port:** 80 (Docker) / 3000 (Local)
- **Web Server:** Nginx (Docker) / React Dev Server (Local)
- **Features:**
  - Real-time streaming chat
  - Markdown rendering
  - Auto-scrolling message list
  - Responsive design

## Troubleshooting

### Docker Issues

**Container won't start / Can't connect:**
```bash
# Check container status
docker-compose ps

# View detailed logs
docker-compose logs backend
docker-compose logs frontend

# Verify backend is healthy
curl http://localhost:8080/api/health
```

**Port already in use:**
```bash
# Option 1: Stop conflicting services
lsof -i :80        # Find service using port 80
lsof -i :8080      # Find service using port 8080

# Option 2: Change ports in docker-compose.yml
# Edit ports section for frontend and backend
```

**Build fails:**
```bash
# Clean rebuild
docker-compose build --no-cache

# Check frontend dependencies
# The project uses --legacy-peer-deps due to react-scripts compatibility
```

### Local Development Issues

**Backend won't start:**
```bash
# Make sure ANTHROPIC_API_KEY is set
echo $ANTHROPIC_API_KEY

# And go.sum is present
ls -la backend/go.sum
```

**Frontend won't start:**
```bash
# Make sure dependencies are installed
cd frontend && npm install --legacy-peer-deps

# Check Node version (should be 18+)
node --version
```

## Interview Flow

1. **Phase 0** — Role selection: DevOps / SRE / Platform Engineer
2. **Stage 1** — Architectural problem-solving (IaC, cloud-native, observability)
3. **Stage 2** — Systems coding challenge (rate limiter, log processor, LB)
4. **Report** — Scored assessment with Hire/No-Hire recommendation

## Environment Variables

| Variable | Required | Description | Where Used |
|---|---|---|---|
| `ANTHROPIC_API_KEY` | ✅ | Anthropic API key | Backend API calls |
| `FRONTEND_URL` | ❌ | CORS allowed origin (default: `http://localhost`) | Backend CORS config |
| `REACT_APP_API_URL` | ❌ | Backend URL for frontend (default: relative) | Frontend production builds |
| `PORT` | ❌ | Server port (default: 8080) | Backend only |
| `CI` | ❌ | Set to `false` during Docker builds | Frontend ESLint config |

### Configuration

**`.env` file (for both Docker and local development):**
```bash
ANTHROPIC_API_KEY=sk-ant-your-api-key-here
FRONTEND_URL=http://localhost
```

**Building frontend with custom API URL:**
```bash
# Docker build with custom backend URL
docker-compose build --build-arg REACT_APP_API_URL=https://api.example.com frontend

# Local development with custom backend
REACT_APP_API_URL=https://api.example.com npm run build
```

## Project Structure

### Backend (`/backend`)
- Go 1.22 application
- Entry point: `cmd/server/main.go`
- Modules: `internal/api` - API handlers
- Dependencies: Go modules (see `go.mod`, `go.sum`)

### Frontend (`/frontend`)
- React + TypeScript application
- Entry point: `src/index.tsx`
- ESLint config: `.eslintrc.json`
- Build: Create React App (react-scripts)
- Dependencies: npm packages (see `package.json`, `package-lock.json`)

### Docker
- `backend/Dockerfile` - Multi-stage build for Go binary
- `frontend/Dockerfile` - Multi-stage build for React + Nginx
- `docker-compose.yml` - Orchestrator for both services
- `frontend/nginx.conf` - Nginx configuration for API proxying

## Development Workflow

### Making Changes

**Backend:**
```bash
# Edit Go code
vim backend/internal/api/handler.go

# Test locally
make dev              # Runs on :8080

# Or with Docker
docker-compose build backend
docker-compose up backend
```

**Frontend:**
```bash
# Edit React code
vim frontend/src/App.tsx

# Hot-reload locally
make dev              # Runs on :3000

# Or build for Docker
docker-compose build frontend
docker-compose up frontend
```

### Testing

```bash
# Backend tests
make test

# Frontend linting
make lint

# Manual testing
curl http://localhost:8080/api/health
open http://localhost:80  # or :3000 for dev
```

## Docker Architecture

```
┌─────────────────────────────────────┐
│   Browser                           │
│   http://localhost                  │
└──────────────────┬──────────────────┘
                   │
                   ↓
┌─────────────────────────────────────┐
│   Nginx (Port 80)                   │
│   - Serves React build              │
│   - Proxies /api/* → backend:8080   │
│   - Supports SSE for streaming      │
└──────────────────┬──────────────────┘
                   │ (Docker network)
                   ↓
┌─────────────────────────────────────┐
│   Go Server (Port 8080)             │
│   - HTTP API                        │
│   - CORS middleware                 │
│   - SSE streaming                   │
│   - Health checks                   │
└──────────────────┬──────────────────┘
                   │
                   ↓
         Anthropic Claude API
        (claude-sonnet-4-6 model)
```

## CI/CD

GitHub Actions workflow (`.github/workflows/ci.yml`) runs:
1. Backend: `go mod tidy` → `go vet` → `go test` → `go build`
2. Frontend: `npm ci` → `npm run build`
3. Docker: Full `docker-compose build` on main branch after tests pass


# Docker Setup for Interview-Assist

This document provides instructions for running the interview-assist application using Docker and Docker Compose.

## Quick Start

### Prerequisites
- Docker installed (version 20.10+)
- Docker Compose installed (version 1.29+)
- Valid Anthropic API key

### Setup Instructions

1. **Configure environment variables**
   ```bash
   # Copy the .env file to your root directory
   cp .env.example .env

   # Edit .env and add your actual Anthropic API key
   # Replace the placeholder with your real API key
   ANTHROPIC_API_KEY=sk-ant-YOUR_ACTUAL_API_KEY_HERE
   ```

2. **Build Docker images**
   ```bash
   docker-compose build
   ```

3. **Start services**
   ```bash
   docker-compose up -d
   ```

4. **Verify services are running**
   ```bash
   docker-compose ps
   ```

5. **Access the application**
   - Frontend: http://localhost
   - Backend API: http://localhost:8080

## Service Details

### Backend Service
- **Language**: Go 1.22
- **Port**: 8080
- **Image**: interview-assist-backend
- **Health Check**: `curl http://localhost:8080/api/health`

#### API Endpoints
- `GET /api/health` - Health check endpoint
- `POST /api/chat` - Stream chat responses (requires ANTHROPIC_API_KEY)
- `POST /api/session` - Create new interview session

#### Environment Variables
- `ANTHROPIC_API_KEY` - Required: Your Anthropic API key
- `FRONTEND_URL` - Optional: Frontend URL for CORS (default: http://localhost)
- `PORT` - Optional: Server port (default: 8080)

### Frontend Service
- **Framework**: React 18.3 + TypeScript
- **Port**: 80 (proxy: 8080 for /api requests)
- **Image**: interview-assist-frontend
- **Web Server**: Nginx (Alpine)

#### Features
- Real-time chat interface with streaming responses
- Markdown rendering support
- Server-Sent Events (SSE) for response streaming
- Responsive design for various screen sizes

## Docker Compose Configuration

### Services
- **backend**: Go API server with health checks
- **frontend**: React application served by Nginx

### Networking
- Services communicate via internal Docker network (`interview-assist_default`)
- Frontend depends on backend being healthy before starting
- Backend health check runs every 10 seconds with 5-second timeout

### Port Mapping
- Frontend: `0.0.0.0:80:80` (HTTP)
- Backend: `0.0.0.0:8080:8080` (HTTP API)

## Testing

### Test Backend Connectivity
```bash
# Health check
curl http://localhost:8080/api/health

# Response should be:
# {"status":"ok"}
```

### Test Frontend Connectivity
```bash
# Get frontend homepage
curl http://localhost:80/

# Should return the React HTML
```

### View Service Logs
```bash
# All services
docker-compose logs

# Backend only
docker-compose logs backend

# Frontend only
docker-compose logs frontend

# Follow logs in real-time
docker-compose logs -f
```

### Check Service Status
```bash
# Detailed status
docker-compose ps

# Output shows:
# - Container name
# - Image
# - Command
# - Status (Up, Healthy, etc.)
# - Port mappings
```

## Development

### Make Commands
The project includes a Makefile with convenience commands:

```bash
# Start services in development mode
make dev

# Build Docker images
make build

# Start Docker services (production)
make up

# Stop Docker services
make down

# Run linters and tests
make lint
make test

# Install dependencies
make install
make tidy
```

## Docker Image Details

### Backend Dockerfile
- **Multi-stage build**: Reduces final image size
- **Builder Stage**: Compiles Go binary
- **Final Stage**: Alpine Linux with curl for health checks
- **Optimizations**:
  - CGO_ENABLED=0 for static compilation
  - -ldflags="-s -w" for binary size reduction
  - Non-root process execution

### Frontend Dockerfile
- **Multi-stage build**: Optimizes production bundle
- **Builder Stage**: Node 20 Alpine for building React app
- **Final Stage**: Nginx Alpine serving static files
- **Environment Variables**: Supports dynamic API URL configuration via REACT_APP_API_URL
- **Nginx Configuration**:
  - SPA routing support (try_files)
  - API proxy to backend (/api/* → http://backend:8080)
  - Streaming response support (chunked_transfer_encoding)

## Troubleshooting

### Services won't start
1. Check if ports 80 and 8080 are already in use
2. Verify Docker daemon is running
3. Check logs: `docker-compose logs`

### Backend shows "unhealthy"
1. Ensure ANTHROPIC_API_KEY is set in .env
2. Check logs: `docker-compose logs backend`
3. Verify curl can reach the health endpoint: `curl http://localhost:8080/api/health`

### Frontend can't connect to backend
1. Check backend is healthy: `docker-compose ps`
2. Ensure backend port 8080 is accessible
3. Check nginx configuration in frontend/nginx.conf

### Dependency issues during build
- The frontend uses `--legacy-peer-deps` flag due to react-scripts peer dependency conflicts
- The build also uses `--force` flag for npm installation
- If you encounter build errors, try: `docker-compose build --no-cache`

## Environment Variables

### .env File Template
```
ANTHROPIC_API_KEY=sk-ant-YOUR_API_KEY_HERE
FRONTEND_URL=http://localhost
```

### Building with Different API URLs
```bash
# Build frontend with custom API URL
docker-compose build --build-arg REACT_APP_API_URL=https://api.example.com frontend
```

## Cleaning Up

### Stop and Remove Containers
```bash
docker-compose down
```

### Remove all containers and images
```bash
docker-compose down --rmi all
```

### Remove volumes (if any)
```bash
docker-compose down -v
```

## Production Deployment Considerations

1. **API Key Management**
   - Use environment-specific secret management
   - Never commit `.env` with real API keys
   - Use Docker secrets or external secret management in production

2. **Network Security**
   - Consider using a reverse proxy (nginx, Caddy)
   - Implement rate limiting
   - Add authentication if exposing publicly

3. **Performance**
   - Configure appropriate resource limits in docker-compose
   - Use health checks for automatic restart
   - Consider using a load balancer for multiple instances

4. **Logging**
   - Consider centralized logging (ELK, Splunk, CloudWatch)
   - Configure log rotation
   - Monitor API rate limits and errors

## Support

For issues or questions:
1. Check Docker logs: `docker-compose logs`
2. Verify container status: `docker-compose ps`
3. Test endpoints manually with curl
4. Review this documentation

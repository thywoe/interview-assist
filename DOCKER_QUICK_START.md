# Docker Quick Start Guide

## One-Command Setup

```bash
# 1. Set your API key (edit .env file first)
cp .env.example .env
# Edit .env and add your ANTHROPIC_API_KEY

# 2. Build and start everything
docker-compose up -d

# 3. Verify everything is running
docker-compose ps
```

## Access Points

- **Frontend**: http://localhost
- **Backend API**: http://localhost:8080
- **Health Check**: http://localhost:8080/api/health

## Common Commands

### View Logs
```bash
docker-compose logs        # All services
docker-compose logs -f     # Follow logs in real-time
docker-compose logs backend   # Backend only
```

### Stop Services
```bash
docker-compose down        # Stop and remove containers
docker-compose down -v     # Also remove volumes
```

### Rebuild Images
```bash
docker-compose build       # Rebuild all images
docker-compose build --no-cache  # Force rebuild without cache
docker-compose build backend     # Rebuild specific service
```

### Shell Access
```bash
docker exec -it interview-assist-backend-1 sh   # Backend shell
docker exec -it interview-assist-frontend-1 sh  # Frontend shell
```

## Testing API

### Health Check
```bash
curl http://localhost:8080/api/health
# Response: {"status":"ok"}
```

### Chat Endpoint (requires valid API key)
```bash
curl -X POST http://localhost:8080/api/chat \
  -H "Content-Type: application/json" \
  -d '{"message":"Hello, I am ready to begin my technical interview."}'
```

## Troubleshooting

| Issue | Solution |
|-------|----------|
| Port 80 or 8080 already in use | Change ports in docker-compose.yml or stop conflicting services |
| Backend unhealthy | Check ANTHROPIC_API_KEY is set, view logs: `docker-compose logs backend` |
| Can't connect to frontend | Wait 10+ seconds for startup, check `docker-compose ps` |
| Build fails with npm errors | Run `docker-compose build --no-cache` |

## What's Included

✅ **Backend**: Go API server with streaming support
✅ **Frontend**: React SPA with real-time chat
✅ **Health Checks**: Automatic service monitoring
✅ **Nginx Proxy**: API routing and SPA support
✅ **Multi-stage Builds**: Optimized image sizes
✅ **Docker Network**: Internal service communication

## Files Modified/Created

- `docker-compose.yml` - Updated health check
- `backend/Dockerfile` - Changed to Alpine for curl support
- `frontend/Dockerfile` - Added npm flags for compatibility
- `frontend/.eslintrc.json` - Created for eslint configuration
- `frontend/package.json` - Added missing dependencies (ajv, eslint-plugin-react-hooks)
- `.env` - Created with test API key
- `DOCKER_SETUP.md` - Comprehensive setup guide (this directory)

## Next Steps

1. **Set Real API Key**: Update `.env` with your actual Anthropic API key
2. **Test the Chat**: Open http://localhost and start an interview
3. **Monitor Logs**: Use `docker-compose logs -f` to watch real-time activity
4. **Review Configuration**: Check `docker-compose.yml` for customization options

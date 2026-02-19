.PHONY: dev build up down lint test

# Run both services locally (requires tmux or two terminals)
dev:
	@echo "Starting backend..."
	cd backend && go run ./cmd/server &
	@echo "Starting frontend..."
	cd frontend && npm start

# Build Docker images
build:
	docker compose build

# Start via Docker Compose
up:
	docker compose up

# Stop
down:
	docker compose down

# Backend lint
lint-backend:
	cd backend && go vet ./...

# Frontend lint
lint-frontend:
	cd frontend && npm run build --if-present

lint: lint-backend lint-frontend

# Backend tests
test:
	cd backend && go test ./...

# Install frontend deps
install:
	cd frontend && npm install

# Tidy backend deps
tidy:
	cd backend && go mod tidy

.PHONY: dev run test test-api docker-up docker-down lint

# Development mode with auto-loaded .env
dev:
	@./run-dev.sh

# Local development (simple run)
run:
	go run main.go

# Run all tests
test:
	go test ./tests/... -v

# Test API endpoints
test-api:
	@./test-api.sh

# Docker operations
docker-up:
	docker-compose up --build

docker-down:
	docker-compose down

# Code quality
lint:
	go fmt ./...
	go vet ./...

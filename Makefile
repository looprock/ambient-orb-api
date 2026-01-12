.PHONY: help build run test clean docker-build docker-up docker-down fmt lint deps

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

deps: ## Download dependencies
	go mod download
	go mod verify

build: ## Build the application
	go build -o ambient-orb-api ./cmd/server

run: ## Run the application locally
	go run ./cmd/server/main.go

test: ## Run tests
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

fmt: ## Format code
	go fmt ./...
	gofmt -s -w .

lint: ## Run linter
	golangci-lint run

clean: ## Clean build artifacts
	rm -f ambient-orb-api coverage.out coverage.html
	go clean

docker-build: ## Build Docker image
	docker build -t ambient-orb-api:latest .

docker-up: ## Start services with Docker Compose
	docker-compose up -d

docker-down: ## Stop services with Docker Compose
	docker-compose down

docker-logs: ## View Docker logs
	docker-compose logs -f

redis-cli: ## Connect to Redis CLI
	docker-compose exec redis redis-cli

generate-api-key: ## Generate a secure API key
	@openssl rand -hex 32

.PHONY: all build run test test-coverage clean docker-build docker-run help

APP_NAME := student-api
BIN_DIR := bin
MAIN_PKG := ./cmd/server

help: ## Display available commands
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "\033[36m%-18s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Compile production binary
	@echo "Building binary..."
	go build -ldflags="-s -w" -o $(BIN_DIR)/$(APP_NAME) $(MAIN_PKG)

run: ## Run application locally
	@echo "Running $(APP_NAME)..."
	go run $(MAIN_PKG)

test: ## Execute unit and integration tests
	@echo "Running tests..."
	go test -v -race ./...

test-coverage: ## Run tests with code coverage report
	@echo "Running coverage analysis..."
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage HTML written to coverage.html"

docker-build: ## Build Docker container image
	@echo "Building docker image..."
	docker build -t $(APP_NAME):latest .

docker-run: ## Run Docker container image
	@echo "Running docker container..."
	docker run -p 8080:8080 --rm --name $(APP_NAME)-instance $(APP_NAME):latest

clean: ## Remove build artifacts
	@echo "Cleaning up..."
	rm -rf $(BIN_DIR) coverage.out coverage.html

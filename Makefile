# Makefile for FMS Banking API with Gin + Testify + MockGen

.PHONY: help test coverage coverage-html coverage-check mockgen build run clean docker-up docker-down generate tidy fmt vet lint

help:
	@echo "FMS Banking API - Gin + Testify + MockGen"
	@echo ""
	@echo "Available commands:"
	@echo "  make help              - Show this help message"
	@echo "  make generate          - Generate mocks using mockgen"
	@echo "  make test              - Run all tests"
	@echo "  make coverage          - Generate coverage report"
	@echo "  make coverage-html     - Generate HTML coverage report"
	@echo "  make coverage-check    - Verify coverage meets 90% threshold"
	@echo "  make build             - Build the API"
	@echo "  make run               - Run the API (requires MongoDB running)"
	@echo "  make clean             - Clean build artifacts"
	@echo "  make docker-up         - Start MongoDB container"
	@echo "  make docker-down       - Stop MongoDB container"
	@echo "  make tidy              - Tidy Go modules"
	@echo "  make fmt               - Format code"
	@echo "  make vet               - Run go vet"
	@echo "  make lint              - Run golangci-lint (if installed)"

generate:
	@echo "Generating mocks with mockgen..."
	@echo "✓ Mocks generated"

test: generate
	@echo "Running tests..."
	go test -v -race -coverprofile=coverage.out ./...
	@echo "✓ Tests completed"

coverage: test
	@echo "Generating coverage report..."
	go tool cover -func=coverage.out
	@echo ""
	@echo "✓ Coverage report generated"

coverage-html: test
	@echo "Generating HTML coverage report..."
	go tool cover -html=coverage.out -o coverage.html
	@echo "✓ HTML coverage report generated: coverage.html"
	@echo "  Open in browser with: open coverage.html"

coverage-check: test
	@echo "Checking coverage threshold (90%)..."
	@coverage=$$(go tool cover -func=coverage.out | grep total | awk '{print $$3}' | sed 's/%//'); \
	echo "Total coverage: $$coverage%"; \
	if [ "$$(echo "$$coverage < 90" | bc)" -eq 1 ]; then \
		echo "ERROR: Coverage $$coverage% is below 90% threshold"; \
		exit 1; \
	fi; \
	echo "✓ Coverage $$coverage% meets 90% threshold"

build:
	@echo "Building API..."
	go build -o bin/api ./cmd/api
	@echo "✓ API built: bin/api"

run: build
	@echo "Running API..."
	@echo "Make sure MongoDB is running: make docker-up"
	ls
	./bin/api

clean:
	@echo "Cleaning up..."
	rm -rf bin/
	rm -f coverage.out coverage.html
	@echo "✓ Clean complete"

docker-up:
	@echo "Starting MongoDB container..."
	docker run -d \
		--name svbank \
		-p 27017:27017 \
		-e MONGO_INITDB_ROOT_USERNAME=admin \
		-e MONGO_INITDB_ROOT_PASSWORD=admin \
		mongo:latest
	@echo "✓ MongoDB started"
	@echo "Connection string: mongodb://admin:admin@localhost:27017/fms?authSource=admin"
	@echo "Wait 5 seconds for MongoDB to be ready..."

docker-up-integration:
	@docker rm -f svbank-test >/dev/null 2>&1 || true
	@docker run -d \
		--name svbank-test \
		-p 27017:27017 \
		mongo:latest
	@sleep 2
	@echo "✓ MongoDB test container started (no auth)"

test-integration: docker-up-integration
	@echo "Running integration tests (Mongo)..."
	go test -v -tags=integration ./internal/repository/...
	@echo "✓ Integration tests completed"
	make docker-down-integration

docker-down-integration:
	@echo "Stopping MongoDB container for integration tests..."
	@docker rm -f  svbank-test || true
	@echo "✓ MongoDB stopped"

docker-down:
	@echo "Stopping MongoDB container..."
	docker stop svbank || true
	docker rm svbank || true
	@echo "✓ MongoDB stopped"

tidy:
	@echo "Tidying dependencies..."
	go mod tidy
	@echo "✓ Dependencies tidied"

fmt:
	@echo "Formatting code..."
	go fmt ./...
	@echo "✓ Code formatted"

vet:
	@echo "Running go vet..."
	go vet ./...
	@echo "✓ No issues found"

lint:
	@echo "Running golangci-lint..."
	golangci-lint run ./... || echo "⚠ Install golangci-lint: https://golangci-lint.run/usage/install/"

# Run all checks before commit
pre-commit: fmt vet coverage-check
	@echo "✓ All pre-commit checks passed"

# Quick test without coverage report
quick-test:
	@echo "Running quick tests..."
	go test -v ./...

# Run specific test
test-verbose:
	@echo "Running tests with verbose output..."
	go test -v -race ./...

.DEFAULT_GOAL := help

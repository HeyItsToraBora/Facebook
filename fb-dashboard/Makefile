.PHONY: run build test migrate docker-up docker-down docker-logs clean

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
BINARY_NAME=fb-dashboard
MAIN_PATH=./cmd/server

# Run the application
run:
	$(GOCMD) run $(MAIN_PATH)

# Build the application
build:
	$(GOBUILD) -o $(BINARY_NAME) $(MAIN_PATH)

# Build for production
build-prod:
	CGO_ENABLED=1 GOOS=linux $(GOBUILD) -o $(BINARY_NAME) $(MAIN_PATH)

# Run tests
test:
	$(GOTEST) -v ./...

# Run tests with coverage
test-coverage:
	$(GOTEST) -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out

# Download dependencies
deps:
	$(GOMOD) download
	$(GOMOD) tidy

# Run database migrations
migrate:
	@echo "Running migrations..."
	@for file in migrations/*.sql; do \
		echo "Applying $$file..."; \
		psql -h localhost -U postgres -d fb_dashboard -f $$file; \
	done

# Create new migration
migrate-create:
	@read -p "Migration name: " name; \
	date=$$(date +%Y%m%d%H%M%S); \
	touch migrations/$${date}_$${name}.sql; \
	echo "Created migrations/$${date}_$${name}.sql"

# Docker commands
docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f

docker-build:
	docker-compose build

docker-restart:
	docker-compose restart

# Clean build artifacts
clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	rm -f coverage.out

# Lint
lint:
	golangci-lint run

# Format code
fmt:
	$(GOCMD) fmt ./...

# Generate mocks (requires mockgen)
generate:
	go generate ./...

# Help
help:
	@echo "Available commands:"
	@echo "  run           - Run the application"
	@echo "  build         - Build the application"
	@echo "  build-prod    - Build for production (Linux)"
	@echo "  test          - Run tests"
	@echo "  test-coverage - Run tests with coverage"
	@echo "  deps          - Download and tidy dependencies"
	@echo "  migrate       - Run database migrations"
	@echo "  migrate-create - Create new migration file"
	@echo "  docker-up     - Start Docker containers"
	@echo "  docker-down   - Stop Docker containers"
	@echo "  docker-logs   - View Docker logs"
	@echo "  docker-build  - Build Docker image"
	@echo "  clean         - Clean build artifacts"
	@echo "  lint          - Run linter"
	@echo "  fmt           - Format code"
	@echo "  help          - Show this help"
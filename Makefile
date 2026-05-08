.PHONY: all build run test clean docker-up docker-down docker-logs fmt lint migrate migrate-rollback swagger proto

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
BINARY_NAME=biz-finance-platform
BINARY_UNIX=$(BINARY_NAME)_unix
MAIN_PATH=./cmd/server

# Default target
all: build

# Build the application
build:
	$(GOBUILD) -o bin/$(BINARY_NAME) -v $(MAIN_PATH)

# Run the application
run:
	$(GOCMD) run $(MAIN_PATH)

# Run with hot reload (requires air)
dev:
	air -c .air.toml

# Run tests
test:
	$(GOTEST) -v ./...

# Run tests with coverage
test-coverage:
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html

# Clean build artifacts
clean:
	$(GOCLEAN)
	rm -rf bin/
	rm -f coverage.out coverage.html

# Tidy and download dependencies
deps:
	$(GOMOD) tidy
	$(GOMOD) download

# Format code
fmt:
	$(GOCMD) fmt ./...

# Run linter (requires golangci-lint)
lint:
	golangci-lint run ./...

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
	docker-compose down && docker-compose up -d

# Database migrations (requires golang-migrate)
migrate-up:
	migrate -path ./migrations -database "postgres://postgres:postgres123@localhost:5432/biz_finance?sslmode=disable" up

migrate-down:
	migrate -path ./migrations -database "postgres://postgres:postgres123@localhost:5432/biz_finance?sslmode=disable" down 1

migrate-create:
	@read -p "Enter migration name: " name; \
	migrate create -ext sql -dir ./migrations -seq $$name

# Generate Swagger docs (requires swag)
swagger:
	swag init -g $(MAIN_PATH)/main.go -o ./docs

# Generate protobuf files
proto:
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		api/proto/*.proto

# Security scan (requires gosec)
security:
	gosec ./...

# Build for Linux
build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -o bin/$(BINARY_UNIX) -v $(MAIN_PATH)

# Full CI pipeline
ci: fmt lint test build

.PHONY: build run client clean test help

# Default target
help:
	@echo "Available targets:"
	@echo "  build   - Build the PIR service"
	@echo "  run     - Run the PIR service"
	@echo "  client  - Run the example client"
	@echo "  clean   - Clean build artifacts"
	@echo "  test    - Run tests"
	@echo "  help    - Show this help message"

# Build the service
build:
	go build -o pir-service .

# Run the service
run: build
	./pir-service

# Run the example client
client: build
	./pir-service client

# Clean build artifacts
clean:
	rm -f pir-service

# Run tests
test:
	go test ./...

# Install dependencies
deps:
	go mod tidy
	go mod download

# Format code
fmt:
	go fmt ./...

# Lint code
lint:
	golangci-lint run

# Run with hot reload (requires air)
dev:
	air

# Build for different platforms
build-linux:
	GOOS=linux GOARCH=amd64 go build -o pir-service-linux .

build-windows:
	GOOS=windows GOARCH=amd64 go build -o pir-service.exe .

build-mac:
	GOOS=darwin GOARCH=amd64 go build -o pir-service-mac . 
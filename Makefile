.PHONY: build run test clean swagger help

# Build the application
build:
	@echo "Building binary..."
	go build -o bin/api ./cmd/api/main.go

# Run the application (locally)
run: build
	@echo "Starting server..."
	./bin/api

# Run tests
test:
	@echo "Running tests..."
	go test -v ./...

# Remove binaries and temporary files
clean:
	@echo "Cleaning up..."
	rm -rf bin/ tmp/

# Generate Swagger documentation
swagger:
	@echo "Generating Swagger docs..."
	swag init -g cmd/api/main.go

# Display help commands
help:
	@echo "Available commands:"
	@echo "  make build   - Build the Go binary"
	@echo "  make run     - Build and run the Go application"
	@echo "  make test    - Run all tests"
	@echo "  make clean   - Remove binaries and temp files"
	@echo "  make swagger - Regenerate Swagger documentation"

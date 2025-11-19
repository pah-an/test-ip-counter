.PHONY: build test bench clean run help fmt lint deps coverage verify

# Build the application
build:
	@echo "Building IP Counter..."
	go build -o test-ip-counter .
	@echo "Build complete: ./test-ip-counter"

# Run tests
test:
	@echo "Running tests..."
	go test -v -race -coverprofile=coverage.txt -covermode=atomic

# Run tests with coverage report
coverage: test
	@echo "Generating coverage report..."
	go tool cover -html=coverage.txt -o coverage.html
	@echo "Coverage report: coverage.html"

# Run benchmarks
bench:
	@echo "Running benchmarks..."
	go test -bench=. -benchmem -benchtime=3s

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -f test-ip-counter
	rm -f bitmap.bin
	rm -f coverage.txt coverage.html
	rm -f *.test
	@echo "Clean complete"

# Run the application (requires IP_FILE variable)
run: build
	@if [ -z "$(IP_FILE)" ]; then \
		echo "Usage: make run IP_FILE=path/to/ip_addresses"; \
		exit 1; \
	fi
	./test-ip-counter $(IP_FILE)

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Run linter
lint:
	@echo "Running linter..."
	golangci-lint run ./...

# Install dependencies
deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

# Show help
help:
	@echo "Available targets:"
	@echo "  build    - Build the application"
	@echo "  test     - Run tests with race detector"
	@echo "  coverage - Generate test coverage report"
	@echo "  bench    - Run performance benchmarks"
	@echo "  clean    - Remove build artifacts"
	@echo "  run      - Build and run (use: make run IP_FILE=file.txt)"
	@echo "  fmt      - Format code"
	@echo "  lint     - Run linter"
	@echo "  deps     - Install dependencies"
	@echo "  help     - Show this help message"

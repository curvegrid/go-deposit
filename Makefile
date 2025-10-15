BINARY_NAME=deposit
BUILD_ARGS = -ldflags "-X main.version=$$(git describe --tags --match "v[0-9]*.[0-9]*.[0-9]*" --dirty)"

.PHONY: build lint clean test run install

# Build binary
build:
	go build $(BUILD_ARGS) -o bin/$(BINARY_NAME) ./cmd/deposit

# Install binary
install:
	go install $(BUILD_ARGS) ./cmd/deposit

# Run linter
lint:
	go tool github.com/golangci/golangci-lint/v2/cmd/golangci-lint run

# Run tests
test:
	go test -v -race ./...

# Run tests with coverage
test-coverage:
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out
	rm coverage.out

.PHONY: clean
clean:
	rm -f $(BINARY_NAME)
	go clean -cache

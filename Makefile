.PHONY: build clean install run test help

BINARY_NAME=gfr
BUILD_DIR=build

help:
	@echo "Available commands:"
	@echo "  make build       - Build the application"
	@echo "  make run         - Run the application"
	@echo "  make clean       - Clean build files"
	@echo "  make install     - Install to system"
	@echo "  make test        - Run tests"
	@echo "  make build-all   - Build for all platforms"

build:
	@echo "Building..."
	go build -o $(BINARY_NAME) ./cmd/gofar
	@echo "Done: $(BINARY_NAME)"

build-all:
	@echo "Building for all platforms..."
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 ./cmd/gofar
	GOOS=linux GOARCH=arm64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-linux-arm64 ./cmd/gofar
	GOOS=darwin GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 ./cmd/gofar
	GOOS=darwin GOARCH=arm64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 ./cmd/gofar
	GOOS=windows GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe ./cmd/gofar
	@echo "Done! Check $(BUILD_DIR)/"

run:
	go run ./cmd/gofar

clean:
	@echo "Cleaning..."
	go clean
	rm -f $(BINARY_NAME)
	rm -rf $(BUILD_DIR)
	@echo "Done"

install:
	go install ./cmd/gofar

test:
	go test -v ./...

deps:
	go mod download
	go mod tidy

.DEFAULT_GOAL := help

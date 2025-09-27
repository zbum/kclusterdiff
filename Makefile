# kclusterdiff Makefile
# Builds binaries for multiple platforms and architectures

# Application name
APP_NAME := kclusterdiff

# Version (can be overridden with make VERSION=1.0.0)
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")

# Build directory
BUILD_DIR := build
DIST_DIR := dist

# Go parameters
GOCMD := go
GOBUILD := $(GOCMD) build
GOCLEAN := $(GOCMD) clean
GOTEST := $(GOCMD) test
GOGET := $(GOCMD) get
GOMOD := $(GOCMD) mod

# Build flags
LDFLAGS := -ldflags "-X main.version=$(VERSION) -s -w"
BUILD_FLAGS := -a -installsuffix cgo $(LDFLAGS)

# Supported platforms
PLATFORMS := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64

# Default target
.PHONY: all
all: clean deps build-all

# Clean build artifacts
.PHONY: clean
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf $(BUILD_DIR)
	@rm -rf $(DIST_DIR)
	@$(GOCLEAN)

# Download dependencies
.PHONY: deps
deps:
	@echo "Downloading dependencies..."
	@$(GOMOD) download
	@$(GOMOD) tidy

# Run tests
.PHONY: test
test:
	@echo "Running tests..."
	@$(GOTEST) -v ./...

# Run tests with coverage
.PHONY: test-coverage
test-coverage:
	@echo "Running tests with coverage..."
	@$(GOTEST) -v -coverprofile=coverage.out ./...
	@$(GOCMD) tool cover -html=coverage.out -o coverage.html

# Build for current platform
.PHONY: build
build:
	@echo "Building for current platform..."
	@mkdir -p $(BUILD_DIR)
	@$(GOBUILD) $(BUILD_FLAGS) -o $(BUILD_DIR)/$(APP_NAME) .

# Build for all platforms
.PHONY: build-all
build-all: deps
	@echo "Building for all platforms..."
	@mkdir -p $(DIST_DIR)
	@for platform in $(PLATFORMS); do \
		OS=$$(echo $$platform | cut -d'/' -f1); \
		ARCH=$$(echo $$platform | cut -d'/' -f2); \
		OUTPUT_NAME=$(APP_NAME)-$${OS}-$${ARCH}; \
		if [ "$$OS" = "windows" ]; then \
			OUTPUT_NAME=$${OUTPUT_NAME}.exe; \
		fi; \
		echo "Building $$OUTPUT_NAME..."; \
		GOOS=$$OS GOARCH=$$ARCH $(GOBUILD) $(BUILD_FLAGS) -o $(DIST_DIR)/$$OUTPUT_NAME .; \
	done
	@echo "Build completed! Binaries are in $(DIST_DIR)/"

# Build for specific platform
.PHONY: build-linux-amd64
build-linux-amd64:
	@echo "Building for linux/amd64..."
	@mkdir -p $(DIST_DIR)
	@GOOS=linux GOARCH=amd64 $(GOBUILD) $(BUILD_FLAGS) -o $(DIST_DIR)/$(APP_NAME)-linux-amd64 .

.PHONY: build-linux-arm64
build-linux-arm64:
	@echo "Building for linux/arm64..."
	@mkdir -p $(DIST_DIR)
	@GOOS=linux GOARCH=arm64 $(GOBUILD) $(BUILD_FLAGS) -o $(DIST_DIR)/$(APP_NAME)-linux-arm64 .

.PHONY: build-darwin-amd64
build-darwin-amd64:
	@echo "Building for darwin/amd64..."
	@mkdir -p $(DIST_DIR)
	@GOOS=darwin GOARCH=amd64 $(GOBUILD) $(BUILD_FLAGS) -o $(DIST_DIR)/$(APP_NAME)-darwin-amd64 .

.PHONY: build-darwin-arm64
build-darwin-arm64:
	@echo "Building for darwin/arm64..."
	@mkdir -p $(DIST_DIR)
	@GOOS=darwin GOARCH=arm64 $(GOBUILD) $(BUILD_FLAGS) -o $(DIST_DIR)/$(APP_NAME)-darwin-arm64 .

.PHONY: build-windows-amd64
build-windows-amd64:
	@echo "Building for windows/amd64..."
	@mkdir -p $(DIST_DIR)
	@GOOS=windows GOARCH=amd64 $(GOBUILD) $(BUILD_FLAGS) -o $(DIST_DIR)/$(APP_NAME)-windows-amd64.exe .

.PHONY: build-windows-arm64
build-windows-arm64:
	@echo "Building for windows/arm64..."
	@mkdir -p $(DIST_DIR)
	@GOOS=windows GOARCH=arm64 $(GOBUILD) $(BUILD_FLAGS) -o $(DIST_DIR)/$(APP_NAME)-windows-arm64.exe .

# Create checksums for all binaries
.PHONY: checksums
checksums:
	@echo "Creating checksums..."
	@cd $(DIST_DIR) && \
	for file in $(APP_NAME)-*; do \
		if [ -f "$$file" ]; then \
			echo "Creating checksum for $$file..."; \
			shasum -a 256 "$$file" > "$$file.sha256"; \
		fi; \
	done
	@echo "Checksums created!"

# Create release archives
.PHONY: release
release: build-all checksums
	@echo "Creating release archives..."
	@cd $(DIST_DIR) && \
	for file in $(APP_NAME)-*; do \
		if [ -f "$$file" ] && [ "$${file##*.}" != "sha256" ]; then \
			echo "Creating archive for $$file..."; \
			tar -czf "$$file.tar.gz" "$$file" "$$file.sha256"; \
		fi; \
	done
	@echo "Release archives created!"

# Install binary to GOPATH/bin
.PHONY: install
install: build
	@echo "Installing $(APP_NAME)..."
	@cp $(BUILD_DIR)/$(APP_NAME) $(GOPATH)/bin/$(APP_NAME)
	@echo "Installed to $(GOPATH)/bin/$(APP_NAME)"

# Uninstall binary from GOPATH/bin
.PHONY: uninstall
uninstall:
	@echo "Uninstalling $(APP_NAME)..."
	@rm -f $(GOPATH)/bin/$(APP_NAME)
	@echo "Uninstalled $(APP_NAME)"

# Show help
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  all              - Clean, download deps, and build for all platforms"
	@echo "  clean            - Clean build artifacts"
	@echo "  deps             - Download dependencies"
	@echo "  test             - Run tests"
	@echo "  test-coverage    - Run tests with coverage report"
	@echo "  build            - Build for current platform"
	@echo "  build-all        - Build for all platforms (linux, darwin, windows)"
	@echo "  build-linux-amd64    - Build for linux/amd64"
	@echo "  build-linux-arm64    - Build for linux/arm64"
	@echo "  build-darwin-amd64   - Build for darwin/amd64"
	@echo "  build-darwin-arm64   - Build for darwin/arm64"
	@echo "  build-windows-amd64  - Build for windows/amd64"
	@echo "  build-windows-arm64  - Build for windows/arm64"
	@echo "  checksums        - Create SHA256 checksums for all binaries"
	@echo "  release          - Build all platforms and create release archives"
	@echo "  install          - Install binary to GOPATH/bin"
	@echo "  uninstall        - Remove binary from GOPATH/bin"
	@echo "  help             - Show this help message"
	@echo ""
	@echo "Environment variables:"
	@echo "  VERSION          - Set version (default: git describe or 'dev')"
	@echo ""
	@echo "Examples:"
	@echo "  make build-all VERSION=1.0.0"
	@echo "  make build-linux-amd64"
	@echo "  make release"

# List all binaries that will be created
.PHONY: list-targets
list-targets:
	@echo "Target binaries:"
	@for platform in $(PLATFORMS); do \
		OS=$$(echo $$platform | cut -d'/' -f1); \
		ARCH=$$(echo $$platform | cut -d'/' -f2); \
		OUTPUT_NAME=$(APP_NAME)-$${OS}-$${ARCH}; \
		if [ "$$OS" = "windows" ]; then \
			OUTPUT_NAME=$${OUTPUT_NAME}.exe; \
		fi; \
		echo "  $(DIST_DIR)/$$OUTPUT_NAME"; \
	done

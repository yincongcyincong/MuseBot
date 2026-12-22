APP_NAME := MuseBot
VERSION := 0.0.14
BUILD_DIR := ./bin
SRC := $(shell find . -name '*.go' -not -path "./vendor/*")

BUILD := $(BUILD_DIR)/$(APP_NAME)

all: build

build:
	@echo "🔨 Building Golang project..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD) main.go
	@echo "✅ Build complete -> $(BUILD)"

run: build
	@echo "🚀 Running the project..."
	@$(BUILD)

test:
	@echo "🧪 Running tests..."
	@go test ./... -v

fmt:
	@echo "🛠️ Formatting the code..."
	@go fmt ./...

vet:
	@echo "🔍 Running go vet..."
	@go vet ./...

clean:
	@echo "🧹 Cleaning up..."
	@rm -rf $(BUILD_DIR)

lint:
	@echo "🔍 Running static analysis with golangci-lint..."
	@golangci-lint run ./...

help:
	@echo "🛠️ Golang Makefile Usage"
	@echo "make           -> Build the project"
	@echo "make run       -> Build and run the project"
	@echo "make test      -> Run tests"
	@echo "make fmt       -> Format the code"
	@echo "make vet       -> Run go vet (static analysis)"
	@echo "make lint      -> Run static analysis with golangci-lint"
	@echo "make clean     -> Clean generated files"
	@echo "make help      -> Display help information"

.PHONY: all build run test fmt vet clean lint help

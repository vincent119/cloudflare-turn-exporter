APP_NAME := cloudflare-turn-exporter
DOCKER_IMAGE := vincent119/$(APP_NAME)
VERSION := $(shell git describe --tags --always --dirty)
GO_FILES := $(shell find . -name '*.go' -not -path "./vendor/*")

.PHONY: all build run test lint clean docker-build

all: build

# Initialize project dependencies
init:
	go mod tidy

# Build the binary
build:
	go build -ldflags "-X main.Version=$(VERSION)" -o bin/$(APP_NAME) ./cmd/$(APP_NAME)

# Run locally
run: build
	./bin/$(APP_NAME)

# Run tests
test:
	go test -v -race -cover ./...

# Run lint
lint:
	golangci-lint run ./...

# Build Docker image
docker-build:
	docker build -t $(DOCKER_IMAGE):$(VERSION) .
	docker tag $(DOCKER_IMAGE):$(VERSION) $(DOCKER_IMAGE):latest

# Clean build artifacts
clean:
	rm -rf bin/ coverage.out

# Tooling
fmt:
	gofumpt -w .

vet:
	go vet ./...

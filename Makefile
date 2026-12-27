.PHONY: build run install test clean

BINARY  = progress
GOBIN   ?= $(shell go env GOPATH)/bin
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
BUILD_FLAGS = -trimpath -ldflags="-s -w -X main.version=$(VERSION)"

build:
	go build $(BUILD_FLAGS) -o $(BINARY) .

run:
	go run .

install:
	go build $(BUILD_FLAGS) -o $(GOBIN)/$(BINARY) .
	@echo "Installed to $(GOBIN)/$(BINARY)"
	@echo "Make sure $(GOBIN) is in your PATH"

test:
	go vet ./...
	go test ./...

clean:
	rm -f $(BINARY)

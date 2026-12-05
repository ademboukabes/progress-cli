.PHONY: build run install clean

BINARY  = progress
GOBIN   ?= $(shell go env GOPATH)/bin
BUILD_FLAGS = -ldflags="-s -w"

build:
	go build $(BUILD_FLAGS) -o $(BINARY) .

run:
	go run .

install:
	go build $(BUILD_FLAGS) -o $(GOBIN)/$(BINARY) .
	@echo "Installe dans $(GOBIN)/$(BINARY)"
	@echo "Assurez-vous que $(GOBIN) est dans votre PATH"

clean:
	rm -f $(BINARY)

BINARY ?= host-control-mcp
OUT ?= bin/$(BINARY)

.PHONY: all build test vet fmt check

all: check build

build:
	mkdir -p bin
	go build -trimpath -ldflags="-s -w" -o $(OUT) ./cmd/host-control-mcp

test:
	go test -race ./...

vet:
	go vet ./...

fmt:
	gofmt -w $$(find . -name '*.go' -type f)

check:
	test -z "$$(gofmt -l $$(find . -name '*.go' -type f))"
	go vet ./...
	go test ./...

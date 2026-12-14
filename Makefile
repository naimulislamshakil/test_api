SHELL := /bin/sh
GOFLAGS ?=
OUT_DIR := out
MODULE_DIR := backend

.PHONY: help fmt fmt-check vet test test-race build build-local build-cloud build-cli check clean

help:
	@echo "Available: help fmt fmt-check vet test test-race build build-local build-cloud build-cli check clean"

fmt:
	cd $(MODULE_DIR) && gofmt -w $$(find . -name '*.go' -type f)

fmt-check:
	@unformatted=$$(cd $(MODULE_DIR) && gofmt -l .); if [ -n "$$unformatted" ]; then echo "Unformatted Go files:"; echo "$$unformatted"; exit 1; fi

vet:
	cd $(MODULE_DIR) && go vet ./...

test:
	cd $(MODULE_DIR) && go test $(GOFLAGS) ./...

test-race:
	cd $(MODULE_DIR) && go test -race ./...

build: build-local build-cloud build-cli

build-local:
	cd $(MODULE_DIR) && go build -o ../$(OUT_DIR)/local ./cmd/local

build-cloud:
	cd $(MODULE_DIR) && go build -o ../$(OUT_DIR)/cloud ./cmd/cloud

build-cli:
	cd $(MODULE_DIR) && go build -o ../$(OUT_DIR)/cli ./cmd/cli

check: fmt-check vet test test-race build

clean:
	@rm -rf $(OUT_DIR)

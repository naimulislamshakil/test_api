SHELL := /bin/sh
GOFLAGS ?=
OUT_DIR := out
MODULE_DIR := backend
BIN_EXT := $(shell go env GOEXE)

.PHONY: help fmt fmt-check vet test test-shuffle test-race coverage coverage-gate test-integration test-sqlcipher build build-local build-local-sqlcipher build-cloud build-cli sqlc-generate db-up db-down security check clean

help:
	@echo "Available: help fmt fmt-check vet test test-shuffle test-race coverage coverage-gate test-integration test-sqlcipher build build-local build-local-sqlcipher build-cloud build-cli sqlc-generate db-up db-down security check clean"

fmt:
	go -C $(MODULE_DIR) fmt ./...

fmt-check:
	@unformatted=$$(gofmt -l $(MODULE_DIR)); if [ -n "$$unformatted" ]; then echo "Unformatted Go files:"; echo "$$unformatted"; exit 1; fi

vet:
	cd $(MODULE_DIR) && go vet ./...

test:
	cd $(MODULE_DIR) && go test $(GOFLAGS) ./...

test-shuffle:
	cd $(MODULE_DIR) && go test -shuffle=on -count=1 ./...

test-race:
	cd $(MODULE_DIR) && go test -race ./...

test-integration:
	@test -n "$$TEST_DATABASE_URL" && test -n "$$TEST_MIGRATION_DATABASE_URL" || (echo "TEST_DATABASE_URL and TEST_MIGRATION_DATABASE_URL are required"; exit 1)
	cd $(MODULE_DIR) && go test -tags integration -count=1 ./internal/cloud/database

test-sqlcipher:
	cd $(MODULE_DIR) && CGO_ENABLED=1 go test -tags sqlcipher -count=1 ./internal/local/database

coverage:
	cd $(MODULE_DIR) && go test -coverprofile coverage.out ./... && go tool cover -func coverage.out

coverage-gate:
	cd $(MODULE_DIR) && rm -f database-coverage.out database-inventory.out database-coverage.json && go test -run '^$$' -coverprofile database-inventory.out ./database/postgres ./internal/cloud/database ./internal/local/database ./internal/shared/database && go test -count=1 -coverprofile database-coverage.out ./database/postgres ./internal/cloud/database ./internal/local/database ./internal/shared/database
	./scripts/coverage-gate.sh database-coverage.out database-inventory.out database-coverage.json "" "" \
		example.invalid/api-testing-platform/backend/database/postgres=database/postgres \
		example.invalid/api-testing-platform/backend/internal/cloud/database=internal/cloud/database \
		example.invalid/api-testing-platform/backend/internal/local/database=internal/local/database \
		example.invalid/api-testing-platform/backend/internal/shared/database=internal/shared/database

sqlc-generate:
	cd $(MODULE_DIR) && go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1 generate

db-up:
	docker compose -f infrastructure/docker/compose.yaml up -d postgres

db-down:
	docker compose -f infrastructure/docker/compose.yaml down

security:
	cd $(MODULE_DIR) && go mod verify
	cd $(MODULE_DIR) && go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...

build: build-local build-cloud build-cli

build-local:
	cd $(MODULE_DIR) && go build -o ../$(OUT_DIR)/local$(BIN_EXT) ./cmd/local

build-local-sqlcipher:
	cd $(MODULE_DIR) && CGO_ENABLED=1 go build -tags sqlcipher -o ../$(OUT_DIR)/local-sqlcipher$(BIN_EXT) ./cmd/local

build-cloud:
	cd $(MODULE_DIR) && go build -o ../$(OUT_DIR)/cloud$(BIN_EXT) ./cmd/cloud

build-cli:
	cd $(MODULE_DIR) && go build -o ../$(OUT_DIR)/cli$(BIN_EXT) ./cmd/cli

check: fmt-check vet test test-race build

clean:
	@rm -rf $(OUT_DIR)

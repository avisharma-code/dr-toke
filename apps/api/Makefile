BINARY     := tmp/main
DB_URL     ?= postgres://drtoke:drtoke_dev@localhost:5432/drtoke?sslmode=disable
GOOSE_DIR  := internal/db/migrations
QUERY_DIR  := internal/db/queries
GEN_DIR    := internal/db/generated

.PHONY: dev build test lint migrate rollback generate seed scrape clean

## Start dev server with hot reload (requires air: go install github.com/air-verse/air@latest)
dev:
	DATABASE_URL=$(DB_URL) air

## Build production binary
build:
	go build -o $(BINARY) ./cmd/server

## Run all tests
test:
	go test ./... -race -timeout 60s

## Run linter (requires golangci-lint)
lint:
	golangci-lint run ./...

## Apply all pending migrations
migrate:
	GOOSE_DRIVER=postgres GOOSE_DBSTRING="$(DB_URL)" goose -dir $(GOOSE_DIR) up

## Roll back one migration
rollback:
	GOOSE_DRIVER=postgres GOOSE_DBSTRING="$(DB_URL)" goose -dir $(GOOSE_DIR) down

## Show migration status
migrate-status:
	GOOSE_DRIVER=postgres GOOSE_DBSTRING="$(DB_URL)" goose -dir $(GOOSE_DIR) status

## Generate sqlc types from SQL queries
generate:
	sqlc generate

## Seed the approved brands table from CSV
seed:
	go run ./cmd/seed

## Trigger a manual scrape run (hits the admin API)
scrape:
	curl -s -X POST http://localhost:8080/admin/scrape/trigger \
		-H "Authorization: Bearer $${ADMIN_KEY}" \
		-H "Content-Type: application/json" \
		-d '{"source":"itshemp","type":"full"}' | jq .

## Start the full local stack (postgres, valkey, minio)
stack-up:
	docker compose up -d

stack-down:
	docker compose down

## Clean build artifacts
clean:
	rm -rf tmp/ $(GEN_DIR)/*.go

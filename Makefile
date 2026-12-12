-include .env
export

# Wallet Database migrations.
WALLET_SERVICE ?= wallets

# Check if required environment variables are set
ifeq ($(POSTGRES_USER),)
$(error Set POSTGRES_USER in your environment or .env)
endif

ifeq ($(POSTGRES_PASSWORD),)
$(error Set POSTGRES_PASSWORD in your environment or .env)
endif

DB_URL ?= postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@localhost:5433/$(WALLET_SERVICE)?sslmode=disable
MIGRATE_WALLETS := migrate -path database/$(WALLET_SERVICE)/migrations -database "$(DB_URL)"

.PHONY: migrate-up migrate-down migrate-version migrate-new

migrate-wallets-up:
	@$(MIGRATE_WALLETS) up 

migrate-wallets-down:
	@$(MIGRATE_WALLETS) down 1

migrate-wallets-version:
	@$(MIGRATE_WALLETS) version

migrate-new:
	@test -n "$(name)" || (echo "usage: make migrate-new name=add_something" && exit 1)
	migrate create -ext sql -dir database/$(SERVICE)/migrations -seq $(name)



# Transfers Databases Migrations






# Formatting and Linting

.PHONY: fmt lint lint-fix check fmt-check test

# Apply formatting (gofmt, goimports, gofumpt as configured in .golangci.yml)
fmt:
	golangci-lint fmt ./...

# Run linters (go vet and staticcheck are included)
lint:
	golangci-lint run ./...

lint-fix:
	golangci-lint run --fix ./...

# One command: format first, then lint
check: fmt lint

# For CI: fail if anything is unformatted, without changing files
fmt-check:
	golangci-lint fmt --diff ./...

# Optional: add tests to the same flow
test:
	go test -race ./...

all: check test


# Database verification using docker for the pre built postgres image
database-check:
	docker compose exec postgres psql -U dpl_engineer -d postgres -c '\l'



.PHONY: generate test

generate:
	@sqlc generate

# Integration tests are going to use the local Docker Postgres.

test:
	@go test -count=1 $(TESTFLAGS) ./...










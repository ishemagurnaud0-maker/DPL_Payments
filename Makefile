# Database migrations.
POSTGRES_USER ?= ${POSTGRES_USER:?Set POSTGRES_USER in .env}
POSTGRES_PASSWORD ?= ${POSTGRES_PASSWORD:? SET POSTGRES_PASSWORD in .env}
SERVICE ?= wallet
DB_URL  ?= postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@localhost:5433/$(SERVICE)?sslmode=disable
MIGRATE := migrate -path database/$(SERVICE)/migrations -database "$(DB_URL)"


.PHONY : migrate-up migrate-down migrate-version migrate-new

migrate-up:
  	@$(MIGRATE) up 

migrate-down:
 	@$(MIGRATE) down 1

migrate-version:
  	@$(MIGRATE) version

migrate-new:
	@test -n "$(name)" || (echo "usage: make migrate-new name=add_something" && exit 1)
	migrate create -ext sql -dir database/$(SERVICE)/migrations -seq $(name) 
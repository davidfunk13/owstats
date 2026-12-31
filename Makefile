-include .env

.PHONY: database migrate rollback api web test

database:
	docker compose up -d --wait

migrate: export OWNER_DATABASE_URL := $(OWNER_DATABASE_URL)
migrate:
	cd server && go run ./cmd/migrate up

rollback: export OWNER_DATABASE_URL := $(OWNER_DATABASE_URL)
rollback:
	cd server && go run ./cmd/migrate down

api: export DATABASE_URL := $(DATABASE_URL)
api: database
	cd server && go run ./cmd/api

web:
	cd web && pnpm install && pnpm dev

test: export DATABASE_URL := $(DATABASE_URL)
test: export OWNER_DATABASE_URL := $(OWNER_DATABASE_URL)
test:
	cd server && go test -race -count=1 ./...

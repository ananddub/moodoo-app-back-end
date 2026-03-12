.PHONY: migrate-up migrate-down migrate-status migrate-create run dev

# Load environment variables
include .env
export PGPASSWORD=$(DB_PASSWORD)

# Database URL
DB_URL := postgres://$(DB_USER):$(DB_PASSWORD)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=$(DB_SSL_MODE)

# Migration commands
migrate-up:
	goose -dir sql/migrations postgres "$(DB_URL)" up

migrate-down:
	goose -dir sql/migrations postgres "$(DB_URL)" down

migrate-status:
	goose -dir sql/migrations postgres "$(DB_URL)" status

migrate-create:
	@read -p "Migration name: " name; \
	goose -dir sql/migrations create $$name sql

# Development commands
run: openapi3
	go run cmd/main.go

dev:
	go run cmd/main.go

# Generate sqlc
generate:
	sqlc generate

# Generate swagger docs
swagger:
	swag init -g cmd/main.go --output docs --parseInternal --parseDependency

# Convert Swagger 2.0 to OpenAPI 3.0
openapi3: swagger
	curl -X POST "https://converter.swagger.io/api/convert" -H "accept: application/json" -H "Content-Type: application/json" -d @docs/swagger.json > docs/openapi3.json

# Generate docs and run server
docs-dev: openapi3
	go run cmd/main.go

# Docker commands
docker-up:
	docker compose up -d

docker-down:
	docker-compose down

chrome:
	google-chrome --disable-web-security --user-data-dir=/tmp/chrome_dev http://localhost:3002/playground
fchrome:
	flatpak run com.google.Chrome --disable-web-security --user-data-dir=/tmp/chrome_dev http://localhost:3002/playground

build:
	go build -o moodo cmd/main.go

run-no:
	go run cmd/main.go

pgcli:
	pgcli -U $(DB_USER) -h $(DB_HOST) -p $(DB_PORT)  $(DB_NAME)

clean_cache_test:
	go clean -testcache

enable-podman:
	systemctl --user enable --now podman.socket

test: clean_cache_test
	go test ./... -v
